package fix

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func textEdit(file string, start, end int, expected, replacement string) Edit {
	return SpanEdit(file, start, end, expected, replacement)
}

func TestApplyText(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		edits   []Edit
		want    string
		wantErr error
	}{
		{
			name:  "replace middle",
			input: "name: MySkill",
			edits: []Edit{textEdit("SKILL.md", 6, 13, "MySkill", "myskill")},
			want:  "name: myskill",
		},
		{
			name:  "insert at zero",
			input: "body",
			edits: []Edit{textEdit("SKILL.md", 0, 0, "", "# ")},
			want:  "# body",
		},
		{
			name:  "delete range",
			input: "a-b",
			edits: []Edit{textEdit("SKILL.md", 1, 2, "-", "")},
			want:  "ab",
		},
		{
			name:  "unordered edits",
			input: "aXbYc",
			edits: []Edit{
				textEdit("SKILL.md", 3, 4, "Y", "2"),
				textEdit("SKILL.md", 1, 2, "X", "1"),
			},
			want: "a1b2c",
		},
		{
			name:  "unicode byte range",
			input: "名前: 値",
			edits: []Edit{textEdit("SKILL.md", len("名前: "), len("名前: 値"), "値", "新しい")},
			want:  "名前: 新しい",
		},
		{
			name:    "expected mismatch",
			input:   "name: MySkill",
			edits:   []Edit{textEdit("SKILL.md", 6, 13, "Other", "myskill")},
			wantErr: ErrExpectedMismatch,
		},
		{
			name:    "overlap",
			input:   "abcdef",
			edits:   []Edit{textEdit("SKILL.md", 0, 3, "abc", "x"), textEdit("SKILL.md", 2, 4, "cd", "y")},
			wantErr: ErrOverlappingEdits,
		},
		{
			name:    "past end",
			input:   "abc",
			edits:   []Edit{textEdit("SKILL.md", 1, 10, "bc", "x")},
			wantErr: ErrExpectedMismatch,
		},
		{
			name:    "non text op",
			input:   "abc",
			edits:   []Edit{ChmodEdit("SKILL.md", 0o111)},
			wantErr: errors.New("unexpected"),
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got, err := ApplyText([]byte(tc.input), tc.edits)
			if tc.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				if tc.name == "non text op" {
					return
				}
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("error = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ApplyText: %v", err)
			}
			if string(got) != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}

	if got, err := ApplyText([]byte("same"), nil); err != nil || string(got) != "same" {
		t.Fatalf("empty edits = %q, %v", got, err)
	}
}

func TestApplyToFile(t *testing.T) {
	original := []byte("name: MySkill\n")
	edits := []Edit{textEdit("SKILL.md", 6, 13, "MySkill", "myskill")}
	got, mode, changed, err := ApplyToFile(original, 0o640, edits)
	if err != nil || !changed || string(got) != "name: myskill\n" || mode != 0o640 {
		t.Fatalf("text apply = %q %o %v %v", got, mode, changed, err)
	}

	got, mode, changed, err = ApplyToFile(original, 0o644, []Edit{ChmodEdit("scripts/run.sh", 0o111)})
	if err != nil || !changed || mode != 0o755 || !bytes.Equal(got, original) {
		t.Fatalf("chmod apply = %q %o %v %v", got, mode, changed, err)
	}

	_, mode, changed, err = ApplyToFile(original, 0o755, []Edit{ChmodEdit("scripts/run.sh", 0o111)})
	if err != nil || changed || mode != 0o755 {
		t.Fatalf("already executable = %o %v %v", mode, changed, err)
	}

	_, _, changed, err = ApplyToFile(original, 0o644, []Edit{textEdit("SKILL.md", 6, 13, "MySkill", "MySkill")})
	if err != nil || changed {
		t.Fatalf("no-op replacement = %v %v", changed, err)
	}

	if _, _, _, err := ApplyToFile(original, 0o644, []Edit{textEdit("SKILL.md", 0, len(original), string(original), "")}); !errors.Is(err, ErrEmptyResult) {
		t.Fatalf("empty result error = %v", err)
	}

	if _, _, _, err := ApplyToFile(original, 0o644, []Edit{textEdit("SKILL.md", 6, 13, "Other", "x")}); !errors.Is(err, ErrExpectedMismatch) {
		t.Fatalf("mismatch error = %v", err)
	}

	if _, _, _, err := ApplyToFile(original, 0o644, []Edit{{Op: "rename", File: "SKILL.md"}}); err == nil {
		t.Fatal("unsupported op should fail")
	}
}

func TestEditValidation(t *testing.T) {
	start, end := 1, 2
	cases := []Edit{
		{Op: OpText, File: "SKILL.md", EndByte: &end, Expected: "x"},
		{Op: OpText, File: "SKILL.md", StartByte: &start, EndByte: &end, AddMode: "0111"},
		{Op: OpChmod, File: "scripts/run.sh", StartByte: &start, EndByte: &end},
		{Op: OpChmod, File: "scripts/run.sh"},
		{Op: OpChmod, File: "scripts/run.sh", AddMode: "not-octal"},
		{Op: OpChmod, File: "scripts/run.sh", AddMode: "99999"},
		{Op: "", File: "SKILL.md"},
		{Op: OpText, File: ""},
		{Op: OpText, File: "/etc/passwd"},
		{Op: OpText, File: `scripts\run.sh`},
		{Op: OpText, File: "../escape"},
		{Op: OpText, File: ".."},
	}
	for i, edit := range cases {
		if err := edit.Validate(); err == nil {
			t.Errorf("case %d %#v: expected error", i, edit)
		}
	}

	negative := -1
	invalid := Edit{Op: OpText, File: "SKILL.md", StartByte: &negative, EndByte: &end}
	if err := invalid.Validate(); err == nil {
		t.Error("negative start should fail")
	}
	reversed := Edit{Op: OpText, File: "SKILL.md", StartByte: &end, EndByte: &start}
	if err := reversed.Validate(); err == nil {
		t.Error("reversed range should fail")
	}
}

func TestParseMode(t *testing.T) {
	cases := map[string]fs.FileMode{"0111": 0o111, "0o755": 0o755, "644": 0o644}
	for input, want := range cases {
		got, err := ParseMode(input)
		if err != nil || got != want {
			t.Errorf("ParseMode(%q) = %o, %v", input, got, err)
		}
	}
	for _, input := range []string{"", "0o", "abc", "7778"} {
		if _, err := ParseMode(input); err == nil {
			t.Errorf("ParseMode(%q) succeeded", input)
		}
	}
}

func TestEditAndFixJSON(t *testing.T) {
	start, end := 10, 17
	edit := Edit{Op: OpText, File: "SKILL.md", StartByte: &start, EndByte: &end, Expected: "MySkill", Replacement: "myskill"}
	encoded, err := json.Marshal(edit)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"op":"text","file":"SKILL.md","start_byte":10,"end_byte":17,"expected":"MySkill","replacement":"myskill"}`
	if string(encoded) != want {
		t.Errorf("edit JSON = %s", encoded)
	}

	chmod, err := json.Marshal(ChmodEdit("scripts/run.sh", 0o111))
	if err != nil {
		t.Fatal(err)
	}
	if string(chmod) != `{"op":"chmod","file":"scripts/run.sh","add_mode":"0111"}` {
		t.Errorf("chmod JSON = %s", chmod)
	}

	fixJSON, err := json.Marshal(Fix{Description: "d", Edits: []Edit{edit}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(fixJSON), `"description":"d"`) {
		t.Errorf("fix JSON = %s", fixJSON)
	}
}

func TestFrontmatterSpans(t *testing.T) {
	raw := []byte("---\r\nname: \" demo \"\r\nallowed_tools: bash  # comment\r\n---\r\nbody\r\n")
	fm, err := ParseFrontmatter(raw)
	if err != nil {
		t.Fatal(err)
	}
	if fm.Flow() {
		t.Fatal("block mapping reported as flow")
	}
	key, _, ok := fm.MappingKey("allowed_tools")
	if !ok {
		t.Fatal("allowed_tools key not found")
	}
	start, end, ok := fm.KeySpan(key)
	if !ok || string(raw[start:end]) != "allowed_tools" {
		t.Fatalf("key span = %d,%d %v", start, end, ok)
	}
	line, column := fm.NodePosition(key)
	if line != 3 || column != 1 {
		t.Errorf("key position = %d:%d", line, column)
	}

	_, nameValue, ok := fm.MappingKey("name")
	if !ok {
		t.Fatal("name key not found")
	}
	valueStart, valueEnd, style, ok := fm.ScalarSpan(nameValue)
	if !ok || string(raw[valueStart:valueEnd]) != " demo " || style != yaml.DoubleQuotedStyle {
		t.Fatalf("quoted span = %q, %v, %v", raw[valueStart:valueEnd], style, ok)
	}
	if line, column := fm.NodePosition(nameValue); line != 2 || column != 7 {
		t.Errorf("value position = %d:%d", line, column)
	}

	plain := []byte("---\nname: demo\n---\n")
	fm, err = ParseFrontmatter(plain)
	if err != nil {
		t.Fatal(err)
	}
	_, value, ok := fm.MappingKey("name")
	if !ok {
		t.Fatal("name missing")
	}
	start, end, style, ok = fm.ScalarSpan(value)
	if !ok || string(plain[start:end]) != "demo" || style != 0 {
		t.Fatalf("plain span = %d,%d %v %v", start, end, style, ok)
	}
}

func TestFrontmatterBOMAndUnicode(t *testing.T) {
	raw := []byte("\xef\xbb\xbf---\n名前: 値\nallowed_tools: bash\n---\n")
	fm, err := ParseFrontmatter(raw)
	if err != nil {
		t.Fatal(err)
	}
	_, value, ok := fm.MappingKey("名前")
	if !ok {
		t.Fatal("unicode key missing")
	}
	start, end, _, ok := fm.ScalarSpan(value)
	if !ok || string(raw[start:end]) != "値" {
		t.Fatalf("unicode span = %q %v", raw[start:end], ok)
	}
	key, _, ok := fm.MappingKey("allowed_tools")
	if !ok {
		t.Fatal("allowed_tools missing after BOM")
	}
	start, end, ok = fm.KeySpan(key)
	if !ok || string(raw[start:end]) != "allowed_tools" {
		t.Fatalf("BOM key span = %q %v", raw[start:end], ok)
	}
	if line, _ := fm.NodePosition(key); line != 3 {
		t.Errorf("BOM line = %d", line)
	}
}

func TestFrontmatterEdgeCases(t *testing.T) {
	cases := map[string]string{
		"no block":      "name: demo\n",
		"no opener":     "# heading\n",
		"no closer":     "---\nname: demo\n",
		"not a mapping": "---\n- one\n- two\n---\n",
		"flow":          "---\n{name: demo}\n---\n",
		"quoted key":    "---\n'allowed_tools': bash\n---\n",
		"literal value": "---\nname: |\n  demo\n---\n",
		"empty header":  "---\n---\n",
		"duplicate key": "---\nname: a\nname: b\n---\n",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			fm, err := ParseFrontmatter([]byte(content))
			if err != nil {
				if name == "no block" || name == "no opener" || name == "no closer" ||
					name == "not a mapping" || name == "empty header" || name == "duplicate key" {
					return
				}
				t.Fatalf("ParseFrontmatter: %v", err)
			}
			switch name {
			case "flow":
				if !fm.Flow() {
					t.Error("flow not detected")
				}
			case "quoted key":
				key, _, ok := fm.MappingKey("allowed_tools")
				if !ok {
					t.Fatal("key not parsed")
				}
				if _, _, ok := fm.KeySpan(key); ok {
					t.Error("quoted key should not be editable")
				}
			case "literal value":
				_, value, ok := fm.MappingKey("name")
				if !ok {
					t.Fatal("name missing")
				}
				if _, _, _, ok := fm.ScalarSpan(value); ok {
					t.Error("literal scalar should not be editable")
				}
			}
		})
	}

	fm, err := ParseFrontmatter([]byte("---\nname: demo\n---\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, ok := fm.MappingKey("missing"); ok {
		t.Error("missing key reported")
	}
	if fm.HasKey("missing") {
		t.Error("HasKey(missing) = true")
	}
}

func TestQuoteReplacement(t *testing.T) {
	if got := QuoteReplacement("it's", yaml.SingleQuotedStyle); got != "it''s" {
		t.Errorf("single = %q", got)
	}
	if got := QuoteReplacement(`a"b\c`, yaml.DoubleQuotedStyle); got != `a\"b\\c` {
		t.Errorf("double = %q", got)
	}
	if got := QuoteReplacement("plain", 0); got != "plain" {
		t.Errorf("plain = %q", got)
	}
}

func TestResolveTargetSafety(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(root, "scripts", "run.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	target, err := ResolveTarget(root, "scripts/run.sh")
	expectedMode := fs.FileMode(0o644)
	if runtime.GOOS == "windows" {
		expectedMode = 0o666
	}
	if err != nil || target.Rel != "scripts/run.sh" || target.Mode.Perm() != expectedMode {
		t.Fatalf("target = %#v, %v", target, err)
	}
	if err := RequireWritable(target); err != nil {
		t.Errorf("writable: %v", err)
	}
	if err := os.Chmod(script, 0o444); err != nil {
		t.Fatal(err)
	}
	target, err = ResolveTarget(root, "scripts/run.sh")
	if err != nil {
		t.Fatal(err)
	}
	if err := RequireWritable(target); !errors.Is(err, ErrReadOnly) {
		t.Errorf("read-only error = %v", err)
	}

	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "outside.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "outside.txt"), filepath.Join(root, "link.sh")); err != nil {
		t.Skipf("symlinks are unavailable: %v", err)
	}
	if _, err := ResolveTarget(root, "link.sh"); !errors.Is(err, ErrSymlink) {
		t.Errorf("symlink file error = %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "linked-dir")); err != nil {
		t.Skipf("symlinks are unavailable: %v", err)
	}
	if _, err := ResolveTarget(root, "linked-dir/outside.txt"); !errors.Is(err, ErrSymlink) {
		t.Errorf("symlink directory error = %v", err)
	}
	if _, err := ResolveTarget(root, "../escape"); !errors.Is(err, ErrOutsideSkill) {
		t.Errorf("outside error = %v", err)
	}
	if _, err := ResolveTarget(root, "scripts"); !errors.Is(err, ErrNotRegular) {
		t.Errorf("directory error = %v", err)
	}
	if _, err := ResolveTarget(root, "missing.txt"); err == nil {
		t.Error("missing file should fail")
	}
	if _, err := ResolveTarget(filepath.Join(root, "missing-dir"), "file"); err == nil {
		t.Error("missing skill directory should fail")
	}

	symlinkRoot := t.TempDir()
	realRoot := filepath.Join(t.TempDir(), "real")
	if err := os.MkdirAll(realRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(realRoot, "SKILL.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realRoot, filepath.Join(symlinkRoot, "skill")); err != nil {
		t.Skipf("symlinks are unavailable: %v", err)
	}
	if _, err := ResolveTarget(filepath.Join(symlinkRoot, "skill"), "SKILL.md"); !errors.Is(err, ErrSymlink) {
		t.Errorf("symlinked skill directory error = %v", err)
	}
}

func TestWriteFileAndChmod(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "SKILL.md")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(path, []byte("new\ncontent\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "new\ncontent\n" {
		t.Errorf("content = %q", data)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	assertPerm(t, info, 0o600)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("temporary files left behind: %v", entries)
	}

	if err := ChmodFile(path, 0o755); err != nil {
		t.Fatal(err)
	}
	info, err = os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	assertPerm(t, info, 0o755)

	if err := WriteFile(filepath.Join(dir, "missing", "file"), []byte("x"), 0o644); err == nil {
		t.Error("write into a missing directory should fail")
	}
	if err := ChmodFile(filepath.Join(dir, "missing"), 0o644); err == nil {
		t.Error("chmod of a missing file should fail")
	}
}

func assertPerm(t *testing.T, info fs.FileInfo, want fs.FileMode) {
	t.Helper()
	expected := want.Perm()
	if runtime.GOOS == "windows" {
		// Windows exposes only the read-only attribute: writable is 0666 and
		// read-only is 0444.
		if want&0o200 != 0 {
			expected = 0o666
		} else {
			expected = 0o444
		}
	}
	if got := info.Mode().Perm(); got != expected {
		t.Errorf("mode = %o, want %o", got, expected)
	}
}

func TestWriteFilePreservesSpecialMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no POSIX setuid, setgid or sticky bits")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "SKILL.md")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, fs.ModeSetuid|0o755); err != nil {
		t.Skipf("setuid is unavailable: %v", err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if before.Mode()&fs.ModeSetuid == 0 {
		t.Skipf("filesystem does not keep the setuid bit: %v", before.Mode())
	}
	if err := WriteFile(path, []byte("new"), before.Mode()); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if after.Mode()&fs.ModeSetuid == 0 {
		t.Errorf("setuid bit lost: %v", after.Mode())
	}
	if after.Mode().Perm() != 0o755 {
		t.Errorf("permission bits = %o", after.Mode().Perm())
	}

	if err := ChmodFile(path, fs.ModeSetgid|0o755); err != nil {
		t.Skipf("setgid is unavailable: %v", err)
	}
	after, err = os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if after.Mode()&fs.ModeSetgid == 0 {
		t.Skipf("filesystem does not keep the setgid bit: %v", after.Mode())
	}

	if err := ChmodFile(path, fs.ModeSticky|0o755); err != nil {
		t.Skipf("sticky is unavailable: %v", err)
	}
	after, err = os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if after.Mode()&fs.ModeSticky == 0 {
		t.Skipf("filesystem does not keep the sticky bit: %v", after.Mode())
	}
}

func TestUnifiedDiff(t *testing.T) {
	diffs := []Diff{
		{
			Name: "skills/demo/SKILL.md",
			Old:  []byte("---\nname: \" demo \"\nallowed_tools: bash\n---\n"),
			New:  []byte("---\nname: demo\nallowed-tools: bash\n---\n"),
		},
	}
	want := `--- a/skills/demo/SKILL.md
+++ b/skills/demo/SKILL.md
@@ -1,4 +1,4 @@
 ---
-name: " demo "
-allowed_tools: bash
+name: demo
+allowed-tools: bash
 ---
`
	if got := UnifiedDiff(diffs); got != want {
		t.Errorf("diff = %q, want %q", got, want)
	}

	modeOnly := UnifiedDiff([]Diff{{Name: "scripts/run.sh", Old: []byte("x"), New: []byte("x"), OldMode: 0o644, NewMode: 0o755}})
	if modeOnly != "diff --git a/scripts/run.sh b/scripts/run.sh\nold mode 100644\nnew mode 100755\n" {
		t.Errorf("mode diff = %q", modeOnly)
	}

	both := UnifiedDiff([]Diff{{Name: "SKILL.md", Old: []byte("a\n"), New: []byte("b\n"), OldMode: 0o644, NewMode: 0o755}})
	if !strings.Contains(both, "old mode 100644\nnew mode 100755\n") || !strings.Contains(both, "-a\n+b\n") {
		t.Errorf("combined diff = %q", both)
	}

	if got := UnifiedDiff([]Diff{{Name: "same", Old: []byte("x"), New: []byte("x"), OldMode: 0o644, NewMode: 0o644}}); got != "" {
		t.Errorf("unchanged diff = %q", got)
	}
}

func TestUnifiedDiffNoTrailingNewline(t *testing.T) {
	got := UnifiedDiff([]Diff{{Name: "file", Old: []byte("a"), New: []byte("b")}})
	if !strings.Contains(got, "\\ No newline at end of file") {
		t.Errorf("missing marker: %q", got)
	}
	if !strings.Contains(got, "@@ -1,1 +1,1 @@") {
		t.Errorf("hunk header = %q", got)
	}
}

func TestUnifiedDiffMultipleHunks(t *testing.T) {
	var oldLines, newLines []string
	for i := 0; i < 30; i++ {
		oldLines = append(oldLines, "line")
		newLines = append(newLines, "line")
	}
	oldLines[2] = "old"
	newLines[2] = "new"
	oldLines[25] = "old"
	newLines[25] = "new"
	got := UnifiedDiff([]Diff{{Name: "file", Old: []byte(strings.Join(oldLines, "\n") + "\n"), New: []byte(strings.Join(newLines, "\n") + "\n")}})
	if strings.Count(got, "@@ ") != 2 {
		t.Errorf("expected two hunks:\n%s", got)
	}
}

func TestUnifiedDiffLargeFallback(t *testing.T) {
	oldLines := make([]string, 2001)
	newLines := make([]string, 2001)
	for i := range oldLines {
		oldLines[i] = "old"
		newLines[i] = "new"
	}
	got := UnifiedDiff([]Diff{{Name: "big", Old: []byte(strings.Join(oldLines, "\n")), New: []byte(strings.Join(newLines, "\n"))}})
	if !strings.Contains(got, "-old") || !strings.Contains(got, "+new") {
		t.Errorf("fallback diff missing content")
	}
}

func TestScalarSpanEdgeCases(t *testing.T) {
	single := []byte("---\nname: 'it''s'\n---\n")
	fm, err := ParseFrontmatter(single)
	if err != nil {
		t.Fatal(err)
	}
	_, value, ok := fm.MappingKey("name")
	if !ok {
		t.Fatal("name missing")
	}
	start, end, style, ok := fm.ScalarSpan(value)
	if !ok || style != yaml.SingleQuotedStyle || string(single[start:end]) != "it''s" {
		t.Fatalf("single quoted span = %q %v %v", single[start:end], style, ok)
	}
	if QuoteReplacement("it's", style) != "it''s" {
		t.Errorf("single quote replacement = %q", QuoteReplacement("it's", style))
	}

	if _, _, _, ok := fm.ScalarSpan(nil); ok {
		t.Error("nil node produced a span")
	}
	if _, _, _, ok := fm.ScalarSpan(&yaml.Node{Kind: yaml.MappingNode}); ok {
		t.Error("mapping node produced a span")
	}
	if _, _, _, ok := fm.ScalarSpan(&yaml.Node{Kind: yaml.ScalarNode, Line: 99, Column: 1, Value: "x"}); ok {
		t.Error("out-of-range line produced a span")
	}
	if _, _, _, ok := fm.ScalarSpan(&yaml.Node{Kind: yaml.ScalarNode, Line: 1, Column: 99, Value: "x"}); ok {
		t.Error("out-of-range column produced a span")
	}

	mismatch := []byte("---\nname: \"demo\"\n---\n")
	fm, err = ParseFrontmatter(mismatch)
	if err != nil {
		t.Fatal(err)
	}
	_, value, _ = fm.MappingKey("name")
	value.Value = "other"
	if _, _, _, ok := fm.ScalarSpan(value); ok {
		t.Error("decoded value mismatch produced a span")
	}

	plainMismatch := []byte("---\nname: demo\n---\n")
	fm, err = ParseFrontmatter(plainMismatch)
	if err != nil {
		t.Fatal(err)
	}
	_, value, _ = fm.MappingKey("name")
	value.Value = "other"
	if _, _, _, ok := fm.ScalarSpan(value); ok {
		t.Error("plain value mismatch produced a span")
	}
}

func TestKeySpanEdgeCases(t *testing.T) {
	raw := []byte("---\nname: demo\n---\n")
	fm, err := ParseFrontmatter(raw)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, ok := fm.KeySpan(nil); ok {
		t.Error("nil key produced a span")
	}
	if _, _, ok := fm.KeySpan(&yaml.Node{Kind: yaml.ScalarNode, Style: yaml.DoubleQuotedStyle, Value: "name"}); ok {
		t.Error("quoted key produced a span")
	}
	key, _, _ := fm.MappingKey("name")
	key.Value = "other"
	if _, _, ok := fm.KeySpan(key); ok {
		t.Error("key mismatch produced a span")
	}
	key.Value = ""
	if _, _, ok := fm.KeySpan(key); ok {
		t.Error("empty key produced a span")
	}
	key.Value = "a\nb"
	if _, _, ok := fm.KeySpan(key); ok {
		t.Error("multi-line key produced a span")
	}
	if line, column := fm.NodePosition(nil); line != 0 || column != 0 {
		t.Errorf("nil position = %d:%d", line, column)
	}
}

func TestWriteFileRenameFailure(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "inner"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(target, []byte("data"), 0o644); err == nil {
		t.Fatal("expected rename failure")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "target" {
		t.Errorf("temporary file left behind: %v", entries)
	}
	syncDirectory(filepath.Join(dir, "missing"))
}

func TestUnifiedDiffEmptySides(t *testing.T) {
	added := UnifiedDiff([]Diff{{Name: "a", Old: nil, New: []byte("one\ntwo\n")}})
	if !strings.Contains(added, "@@ -0,0 +1,2 @@") || !strings.Contains(added, "+one") {
		t.Errorf("addition diff = %q", added)
	}
	removed := UnifiedDiff([]Diff{{Name: "a", Old: []byte("one\ntwo\n"), New: nil}})
	if !strings.Contains(removed, "@@ -1,2 +0,0 @@") || !strings.Contains(removed, "-one") {
		t.Errorf("removal diff = %q", removed)
	}
	if got := UnifiedDiff(nil); got != "" {
		t.Errorf("nil diff = %q", got)
	}
}

func TestApplyTextSameStartInsertAndReplace(t *testing.T) {
	edits := []Edit{
		textEdit("SKILL.md", 0, 1, "a", "A"),
		textEdit("SKILL.md", 0, 0, "", "#"),
	}
	got, err := ApplyText([]byte("abc"), edits)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "#Abc" {
		t.Errorf("got %q", got)
	}
}
