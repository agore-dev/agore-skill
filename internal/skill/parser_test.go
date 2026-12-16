package skill

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseContent(t *testing.T) {
	content := "---\nname: demo-skill\ndescription: Use when testing the parser.\nlicense: MIT\ncompatibility: claude\nallowed-tools: Read\nmetadata:\n  owner: agore\n---\n# Demo\n\nBody line.\n"
	s := ParseContent([]byte(content))
	if !s.HasFrontmatter || s.FrontmatterErr != nil {
		t.Fatalf("frontmatter = %v, err = %v", s.HasFrontmatter, s.FrontmatterErr)
	}
	if s.Frontmatter.Name != "demo-skill" || s.Frontmatter.Description != "Use when testing the parser." {
		t.Errorf("frontmatter = %#v", s.Frontmatter)
	}
	if s.Frontmatter.License != "MIT" || s.Frontmatter.Compatibility != "claude" || s.Frontmatter.AllowedTools != "Read" || s.Frontmatter.Metadata["owner"] != "agore" {
		t.Errorf("extras = %#v", s.Frontmatter)
	}
	if s.Body != "# Demo\n\nBody line.\n" || s.BodyLines() != 3 {
		t.Errorf("body = %q lines=%d", s.Body, s.BodyLines())
	}
	if len(s.UnknownFields) != 0 {
		t.Errorf("unknown = %#v", s.UnknownFields)
	}
}

func TestParseContentCRLFAndBOM(t *testing.T) {
	s := ParseContent([]byte("---\r\nname: demo\r\ndescription: Use when testing CRLF parsing.\r\n---\r\n# Title\r\n\r\nHello.\r\n"))
	if !s.HasFrontmatter || s.Frontmatter.Name != "demo" {
		t.Fatalf("frontmatter = %#v err=%v", s.Frontmatter, s.FrontmatterErr)
	}
	if strings.Contains(s.Body, "\r") || !strings.Contains(s.Body, "# Title") {
		t.Errorf("body = %q", s.Body)
	}
	s = ParseContent([]byte("\ufeff---\nname: bom\n---\nbody\n"))
	if !s.HasFrontmatter || s.Frontmatter.Name != "bom" {
		t.Errorf("BOM parse = %#v err=%v", s.Frontmatter, s.FrontmatterErr)
	}
	s = ParseContent([]byte("---\nname: eof\n---"))
	if !s.HasFrontmatter || s.Body != "" {
		t.Errorf("closing EOF = %#v body=%q", s.Frontmatter, s.Body)
	}
}

func TestParseContentErrors(t *testing.T) {
	cases := []struct{ content, want string }{
		{"# no frontmatter\n", "missing frontmatter opening"},
		{"---\nname: demo\n# body\n", "missing frontmatter closing"},
		{"---\nname: [\n---\nbody\n", "parse frontmatter"},
		{"---\nname: [1]\n---\n", "parse frontmatter"},
	}
	for _, tc := range cases {
		s := ParseContent([]byte(tc.content))
		if s.HasFrontmatter || s.FrontmatterErr == nil || !strings.Contains(s.FrontmatterErr.Error(), tc.want) {
			t.Errorf("ParseContent(%q) = %v, %v", tc.content, s.HasFrontmatter, s.FrontmatterErr)
		}
	}
}

func TestBodyLines(t *testing.T) {
	cases := map[string]int{"": 0, "\n": 0, "one": 1, "one\n": 1, "one\ntwo\n": 2, "one\ntwo\nthree": 3}
	for body, want := range cases {
		if got := (&Skill{Body: body}).BodyLines(); got != want {
			t.Errorf("BodyLines(%q) = %d, want %d", body, got, want)
		}
	}
}

func TestUnknownFieldsFromSingleParse(t *testing.T) {
	s := ParseContent([]byte("---\nname: demo-skill\ndescription: x\nallowed_tools: bash\nzeta: 1\n---\nbody\n"))
	if !reflect.DeepEqual(s.UnknownFields, []string{"allowed_tools", "zeta"}) {
		t.Fatalf("unknown = %#v", s.UnknownFields)
	}
	known := ParseContent([]byte("---\nname: demo\nlicense: MIT\nmetadata:\n  a: b\n---\n"))
	if len(known.UnknownFields) != 0 {
		t.Errorf("known fields flagged: %#v", known.UnknownFields)
	}
}

func TestExtractReferences(t *testing.T) {
	body := strings.Join([]string{
		"See [guide](references/guide.md) and [script](scripts/run.sh).",
		"Also [guide again](references/guide.md#section) and [q](references/guide.md?raw=1).",
		"External [site](https://example.com/x), [mail](mailto:a@b.c), [abs](/etc/passwd), [up](../secret).",
		"Use `scripts/run.sh` and `./assets/logo.png` and [local](./references/guide.md).",
		"Windows [w](C:/tmp/x) and protocol [p](ftp://example.com/a).",
	}, "\n")
	want := []string{"references/guide.md", "scripts/run.sh", "assets/logo.png"}
	if got := ExtractReferences(body); !reflect.DeepEqual(got, want) {
		t.Fatalf("refs = %#v, want %#v", got, want)
	}
	for _, target := range []string{"/etc/passwd", "/", "//server/share/x"} {
		if refs := ExtractReferences("See [abs](" + target + ")."); len(refs) != 0 {
			t.Errorf("absolute target %q yielded %#v", target, refs)
		}
	}
}

func TestNormalizeRef(t *testing.T) {
	cases := map[string]struct {
		want string
		ok   bool
	}{
		"references/guide.md.": {"references/guide.md", true},
		"./scripts/run.sh":     {"scripts/run.sh", true},
		"`assets/logo.png`":    {"assets/logo.png", true},
		"https://example.com":  {"", false},
		"mailto:a@b.c":         {"", false},
		"#anchor":              {"", false},
		"/etc/passwd":          {"", false},
		"../secret":            {"", false},
		"":                     {"", false},
	}
	for input, tc := range cases {
		got, ok := NormalizeRef(input)
		if got != tc.want || ok != tc.ok {
			t.Errorf("NormalizeRef(%q) = %q,%v want %q,%v", input, got, ok, tc.want, tc.ok)
		}
	}
}

func TestLoadAndParseFile(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "demo-skill")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: demo-skill\ndescription: Use when loading a skill from disk for tests.\n---\n\nRead [guide](references/guide.md).\n"
	if err := os.WriteFile(filepath.Join(skillDir, FileName), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Load(skillDir)
	if err != nil {
		t.Fatal(err)
	}
	if s.Dir != skillDir || s.RelPath != "demo-skill" || s.Path != filepath.Join(skillDir, FileName) || s.FileName != FileName || !reflect.DeepEqual(s.References, []string{"references/guide.md"}) {
		t.Errorf("skill = %#v", s)
	}
	if s.EntryFileName() != FileName {
		t.Errorf("EntryFileName = %q", s.EntryFileName())
	}
}

func TestLoadMissing(t *testing.T) {
	s, err := Load(filepath.Join(t.TempDir(), "missing"))
	if !errors.Is(err, ErrEntryFileNotFound) {
		t.Fatalf("error = %v", err)
	}
	if s == nil || !s.EntryMissing || s.FileName != "" {
		t.Fatalf("shell = %#v", s)
	}
}

func TestFindEntryFile(t *testing.T) {
	if _, err := FindEntryFile(t.TempDir()); !errors.Is(err, ErrEntryFileNotFound) {
		t.Fatalf("error = %v", err)
	}
	if !IsEntryFileName(FileName) || !IsEntryFileName(LowercaseFileName) || IsEntryFileName("README.md") {
		t.Fatal("IsEntryFileName mismatch")
	}
}

func TestParseFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x", FileName)
	shell := ParseFile(path)
	if shell.Dir != filepath.Dir(path) || shell.Path != path || shell.FileName != FileName {
		t.Errorf("ParseFile = %#v", shell)
	}
	if (*Skill)(nil).EntryFileName() != FileName || (&Skill{}).EntryFileName() != FileName {
		t.Error("EntryFileName fallback mismatch")
	}
}

func TestTemplateMode(t *testing.T) {
	if templateMode("scripts/run.sh") != ScriptMode || templateMode("references/guide.md") != 0o644 {
		t.Error("templateMode mismatch")
	}
}
