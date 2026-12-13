package fix

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// ErrNoFrontmatter reports that the document does not start with a complete
// YAML frontmatter block.
var ErrNoFrontmatter = errors.New("fix: no frontmatter block")

// Frontmatter is a byte-accurate view of a SKILL.md frontmatter block. HeaderStart
// is the byte offset where the YAML content begins, so every node position can
// be mapped back to the original raw bytes without normalizing line endings or
// removing a BOM.
type Frontmatter struct {
	Raw         []byte
	Header      []byte
	HeaderStart int
	lineStarts  []int
	mapping     *yaml.Node
}

// ParseFrontmatter locates and parses the YAML header of raw without modifying
// it. A leading UTF-8 BOM and CRLF line endings are preserved in the offsets.
func ParseFrontmatter(raw []byte) (*Frontmatter, error) {
	base := 0
	if bytes.HasPrefix(raw, []byte("\xef\xbb\xbf")) {
		base = 3
	}
	rest := raw[base:]
	openLen := 0
	switch {
	case bytes.HasPrefix(rest, []byte("---\r\n")):
		openLen = 5
	case bytes.HasPrefix(rest, []byte("---\n")):
		openLen = 4
	default:
		return nil, ErrNoFrontmatter
	}
	start := base + openLen
	end, ok := closingDelimiter(raw, start)
	if !ok {
		return nil, ErrNoFrontmatter
	}
	header := raw[start:end]
	var document yaml.Node
	if err := yaml.Unmarshal(header, &document); err != nil {
		return nil, fmt.Errorf("fix: parse frontmatter: %w", err)
	}
	if document.Kind != yaml.DocumentNode || len(document.Content) != 1 {
		return nil, ErrNoFrontmatter
	}
	mapping := document.Content[0]
	if mapping.Kind != yaml.MappingNode {
		return nil, ErrNoFrontmatter
	}
	fm := &Frontmatter{
		Raw:         raw,
		Header:      header,
		HeaderStart: start,
		mapping:     mapping,
	}
	fm.lineStarts = lineStarts(header)
	return fm, nil
}

// closingDelimiter returns the byte offset of the line that holds the closing
// "---" marker.
func closingDelimiter(raw []byte, start int) (int, bool) {
	offset := start
	for offset <= len(raw) {
		next := bytes.IndexByte(raw[offset:], '\n')
		lineEnd := len(raw)
		if next >= 0 {
			lineEnd = offset + next
		}
		line := bytes.TrimSuffix(raw[offset:lineEnd], []byte("\r"))
		if strings.TrimSpace(string(line)) == "---" {
			return offset, true
		}
		if next < 0 {
			return 0, false
		}
		offset = lineEnd + 1
	}
	return 0, false
}

func lineStarts(data []byte) []int {
	starts := []int{0}
	for i, b := range data {
		if b == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

// Flow reports whether the top-level mapping uses flow style, where key tokens
// cannot be edited line by line with confidence.
func (fm *Frontmatter) Flow() bool {
	return fm.mapping.Style&yaml.FlowStyle != 0
}

// MappingKey returns the key and value nodes of one top-level mapping entry.
// Duplicate keys are rejected because yaml.v3 keeps both and a rename would be
// ambiguous.
func (fm *Frontmatter) MappingKey(name string) (key, value *yaml.Node, ok bool) {
	var keyNode, valueNode *yaml.Node
	seen := 0
	for i := 0; i+1 < len(fm.mapping.Content); i += 2 {
		if fm.mapping.Content[i].Value != name {
			continue
		}
		seen++
		keyNode = fm.mapping.Content[i]
		valueNode = fm.mapping.Content[i+1]
	}
	if seen != 1 {
		return nil, nil, false
	}
	return keyNode, valueNode, true
}

// HasKey reports whether a top-level key exists.
func (fm *Frontmatter) HasKey(name string) bool {
	for i := 0; i+1 < len(fm.mapping.Content); i += 2 {
		if fm.mapping.Content[i].Value == name {
			return true
		}
	}
	return false
}

// NodePosition returns the 1-based file line and rune column for a node.
// yaml.Node lines start at 1 inside the header, and the opening delimiter is
// file line 1.
func (fm *Frontmatter) NodePosition(node *yaml.Node) (line, column int) {
	if node == nil || node.Line <= 0 || node.Column <= 0 {
		return 0, 0
	}
	return node.Line + 1, node.Column
}

// KeySpan returns the byte range of an unquoted top-level mapping key. Quoted,
// tagged, flow and multi-line keys return ok=false: their raw token cannot be
// replaced without guessing the author's quoting style.
func (fm *Frontmatter) KeySpan(node *yaml.Node) (start, end int, ok bool) {
	if node == nil || node.Kind != yaml.ScalarNode {
		return 0, 0, false
	}
	if node.Style != 0 || node.Value == "" || strings.ContainsAny(node.Value, "\r\n") {
		return 0, 0, false
	}
	abs, ok := fm.absoluteOffset(node.Line, node.Column)
	if !ok {
		return 0, 0, false
	}
	key := []byte(node.Value)
	if !bytes.HasPrefix(fm.Raw[abs:], key) {
		return 0, 0, false
	}
	return abs, abs + len(key), true
}

// ScalarSpan returns the byte range of a scalar value's editable content.
// For a quoted scalar the range excludes the quotes; for a plain scalar it is
// the token itself. Literal and folded block scalars, tagged values and values
// spanning multiple lines return ok=false.
func (fm *Frontmatter) ScalarSpan(node *yaml.Node) (start, end int, style yaml.Style, ok bool) {
	if node == nil || node.Kind != yaml.ScalarNode {
		return 0, 0, 0, false
	}
	abs, positioned := fm.absoluteOffset(node.Line, node.Column)
	if !positioned || abs > len(fm.Raw) {
		return 0, 0, 0, false
	}
	switch node.Style {
	case 0:
		if node.Value == "" || strings.ContainsAny(node.Value, "\r\n") {
			return 0, 0, 0, false
		}
		value := []byte(node.Value)
		if !bytes.HasPrefix(fm.Raw[abs:], value) {
			return 0, 0, 0, false
		}
		return abs, abs + len(value), node.Style, true
	case yaml.DoubleQuotedStyle:
		closing, found := closingQuote(fm.Raw, abs, '"')
		if !found {
			return 0, 0, 0, false
		}
		if !decodesTo(fm.Raw[abs:closing+1], node.Value) {
			return 0, 0, 0, false
		}
		return abs + 1, closing, node.Style, true
	case yaml.SingleQuotedStyle:
		closing, found := closingQuote(fm.Raw, abs, '\'')
		if !found {
			return 0, 0, 0, false
		}
		if !decodesTo(fm.Raw[abs:closing+1], node.Value) {
			return 0, 0, 0, false
		}
		return abs + 1, closing, node.Style, true
	default:
		return 0, 0, 0, false
	}
}

func closingQuote(raw []byte, open int, quote byte) (int, bool) {
	if open >= len(raw) || raw[open] != quote {
		return 0, false
	}
	for i := open + 1; i < len(raw); i++ {
		switch quote {
		case '"':
			if raw[i] == '\\' {
				i++
				continue
			}
			if raw[i] == '"' {
				return i, true
			}
		case '\'':
			if raw[i] == '\'' {
				if i+1 < len(raw) && raw[i+1] == '\'' {
					i++
					continue
				}
				return i, true
			}
		}
	}
	return 0, false
}

func decodesTo(raw []byte, want string) bool {
	var decoded string
	if err := yaml.Unmarshal(raw, &decoded); err != nil {
		return false
	}
	return decoded == want
}

// QuoteReplacement escapes replacement for the original scalar style so the
// author's quoting style survives the edit.
func QuoteReplacement(replacement string, style yaml.Style) string {
	switch style {
	case yaml.SingleQuotedStyle:
		return strings.ReplaceAll(replacement, "'", "''")
	case yaml.DoubleQuotedStyle:
		escaped := strings.ReplaceAll(replacement, `\`, `\\`)
		return strings.ReplaceAll(escaped, `"`, `\"`)
	default:
		return replacement
	}
}

// absoluteOffset maps a 1-based yaml line and rune column to an absolute byte
// offset in Raw. yaml.Node.Column counts runes, not bytes.
func (fm *Frontmatter) absoluteOffset(line, column int) (int, bool) {
	if line <= 0 || line > len(fm.lineStarts) {
		return 0, false
	}
	lineStart := fm.lineStarts[line-1]
	lineEnd := len(fm.Header)
	if line < len(fm.lineStarts) {
		lineEnd = fm.lineStarts[line]
	}
	lineBytes := fm.Header[lineStart:lineEnd]
	if column <= 0 {
		return 0, false
	}
	byteColumn, ok := runeColumnToByte(lineBytes, column-1)
	if !ok {
		return 0, false
	}
	return fm.HeaderStart + lineStart + byteColumn, true
}

func runeColumnToByte(line []byte, runes int) (int, bool) {
	if runes == 0 {
		return 0, true
	}
	offset := 0
	for i := 0; i < runes; i++ {
		if offset >= len(line) {
			return 0, false
		}
		_, size := utf8.DecodeRune(line[offset:])
		if size == 0 {
			return 0, false
		}
		offset += size
	}
	return offset, true
}
