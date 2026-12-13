// Package fix models and applies deterministic lint fixes.
//
// A fix is computed by a rule and applied in memory first. Writing is a
// separate, explicit step: callers validate every edit against the original
// bytes, check the result, and only then replace the file atomically. The
// package never creates backups and never crosses a skill directory.
package fix

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
)

// Edit operation names.
const (
	// OpText replaces a byte range of a file.
	OpText = "text"
	// OpChmod adds permission bits to a file.
	OpChmod = "chmod"
)

// ErrExpectedMismatch reports that the bytes at an edit span no longer match
// the expected original text. The file changed after lint ran.
var ErrExpectedMismatch = errors.New("fix: expected bytes do not match")

// ErrOverlappingEdits reports two text edits that cover the same bytes.
var ErrOverlappingEdits = errors.New("fix: overlapping edits")

// ErrEmptyResult reports a fix that would leave a zero-byte file.
var ErrEmptyResult = errors.New("fix: replacement would produce an empty file")

// Edit is one operation in a fix. File paths are slash separated and relative
// to the skill directory. Text edits use the byte range [start_byte,
// end_byte); chmod edits use add_mode.
type Edit struct {
	Op          string `json:"op"`
	File        string `json:"file"`
	StartByte   *int   `json:"start_byte,omitempty"`
	EndByte     *int   `json:"end_byte,omitempty"`
	Expected    string `json:"expected,omitempty"`
	Replacement string `json:"replacement,omitempty"`
	AddMode     string `json:"add_mode,omitempty"`
}

// Fix describes one candidate repair. Edits within one file are ordered by
// start byte. A fix is only attached when it is safe to apply by default; a
// diagnostic that cannot be repaired safely carries no fix.
type Fix struct {
	Description string `json:"description"`
	Edits       []Edit `json:"edits"`
}

// SpanEdit builds a text edit for the byte range [start, end).
func SpanEdit(file string, start, end int, expected, replacement string) Edit {
	return Edit{
		Op:          OpText,
		File:        file,
		StartByte:   &start,
		EndByte:     &end,
		Expected:    expected,
		Replacement: replacement,
	}
}

// ChmodEdit builds a chmod edit that adds the given permission bits.
func ChmodEdit(file string, addMode fs.FileMode) Edit {
	return Edit{
		Op:      OpChmod,
		File:    file,
		AddMode: fmt.Sprintf("0%o", addMode.Perm()),
	}
}

// Validate checks the structural invariants of one edit.
func (e Edit) Validate() error {
	if err := validateRelativeFile(e.File); err != nil {
		return err
	}
	switch e.Op {
	case OpText:
		if e.StartByte == nil || e.EndByte == nil {
			return fmt.Errorf("fix: text edit %s is missing a byte range", e.File)
		}
		if *e.StartByte < 0 || *e.EndByte < *e.StartByte {
			return fmt.Errorf("fix: text edit %s has invalid byte range [%d,%d)", e.File, *e.StartByte, *e.EndByte)
		}
		if e.AddMode != "" {
			return fmt.Errorf("fix: text edit %s carries add_mode", e.File)
		}
	case OpChmod:
		if e.StartByte != nil || e.EndByte != nil || e.Expected != "" || e.Replacement != "" {
			return fmt.Errorf("fix: chmod edit %s carries a text range", e.File)
		}
		if e.AddMode == "" {
			return fmt.Errorf("fix: chmod edit %s is missing add_mode", e.File)
		}
		if _, err := ParseMode(e.AddMode); err != nil {
			return err
		}
	default:
		return fmt.Errorf("fix: unsupported edit op %q", e.Op)
	}
	return nil
}

func validateRelativeFile(file string) error {
	if file == "" {
		return errors.New("fix: edit file is required")
	}
	if strings.HasPrefix(file, "/") || strings.Contains(file, `\`) {
		return fmt.Errorf("fix: edit file %q must be a slash path relative to the skill directory", file)
	}
	cleaned := strings.TrimPrefix(file, "./")
	if cleaned == "" || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return fmt.Errorf("%w: edit file %q escapes the skill directory", ErrOutsideSkill, file)
	}
	return nil
}

// ParseMode parses an octal permission string such as "0111".
func ParseMode(value string) (fs.FileMode, error) {
	trimmed := strings.TrimPrefix(strings.TrimSpace(value), "0o")
	if trimmed == "" {
		return 0, fmt.Errorf("fix: empty file mode")
	}
	parsed, err := strconv.ParseUint(trimmed, 8, 32)
	if err != nil {
		return 0, fmt.Errorf("fix: invalid file mode %q: %w", value, err)
	}
	if parsed > 0o7777 {
		return 0, fmt.Errorf("fix: file mode %q is out of range", value)
	}
	return fs.FileMode(parsed), nil
}

// ApplyToFile applies edits to one file in memory. It validates every expected
// byte range, rejects overlapping edits and empty output, and reports whether
// the content and mode actually change. When changed is false the original
// bytes and mode are returned unchanged.
func ApplyToFile(data []byte, mode fs.FileMode, edits []Edit) (out []byte, outMode fs.FileMode, changed bool, err error) {
	var textEdits []Edit
	newMode := mode
	modeChanged := false
	for _, edit := range edits {
		if err := edit.Validate(); err != nil {
			return nil, mode, false, err
		}
		switch edit.Op {
		case OpText:
			textEdits = append(textEdits, edit)
		case OpChmod:
			add, parseErr := ParseMode(edit.AddMode)
			if parseErr != nil {
				return nil, mode, false, parseErr
			}
			updated := newMode | add
			if updated != newMode {
				modeChanged = true
				newMode = updated
			}
		}
	}

	out, err = ApplyText(data, textEdits)
	if err != nil {
		return nil, mode, false, err
	}
	if len(textEdits) > 0 && len(out) == 0 {
		return nil, mode, false, ErrEmptyResult
	}
	textChanged := !bytes.Equal(out, data)
	if !textChanged && !modeChanged {
		return data, mode, false, nil
	}
	if !textChanged {
		out = data
	}
	return out, newMode, true, nil
}

// ApplyText applies text edits to data. Edits may arrive in any order; they are
// sorted by start byte. Overlapping ranges and mismatched expected bytes are
// errors, so a partially stale plan never produces a mixed file.
func ApplyText(data []byte, edits []Edit) ([]byte, error) {
	if len(edits) == 0 {
		return data, nil
	}
	ordered := make([]Edit, 0, len(edits))
	for _, edit := range edits {
		if edit.Op != OpText {
			return nil, fmt.Errorf("fix: ApplyText received op %q", edit.Op)
		}
		if err := edit.Validate(); err != nil {
			return nil, err
		}
		ordered = append(ordered, edit)
	}
	sortEdits(ordered)

	var out bytes.Buffer
	cursor := 0
	for _, edit := range ordered {
		start, end := *edit.StartByte, *edit.EndByte
		if start < cursor {
			return nil, fmt.Errorf("%w: %s [%d,%d)", ErrOverlappingEdits, edit.File, start, end)
		}
		if end > len(data) {
			return nil, fmt.Errorf("%w: %s [%d,%d) is past the end of %s", ErrExpectedMismatch, edit.File, start, end, edit.File)
		}
		if string(data[start:end]) != edit.Expected {
			return nil, fmt.Errorf("%w: %s [%d,%d)", ErrExpectedMismatch, edit.File, start, end)
		}
		out.Write(data[cursor:start])
		out.WriteString(edit.Replacement)
		cursor = end
	}
	out.Write(data[cursor:])
	return out.Bytes(), nil
}

func sortEdits(edits []Edit) {
	sort.SliceStable(edits, func(i, j int) bool {
		left, right := edits[i], edits[j]
		if *left.StartByte != *right.StartByte {
			return *left.StartByte < *right.StartByte
		}
		return *left.EndByte < *right.EndByte
	})
}
