package skill

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseContentLF(t *testing.T) {
	content := "---\nname: demo-skill\ndescription: Use when testing the parser.\nlicense: MIT\ncompatibility: claude\nallowed-tools: Read\nmetadata:\n  owner: agore\n---\n# Demo\n\nBody line.\n"
	s := ParseContent([]byte(content))
	if !s.HasFrontmatter || s.FrontmatterErr != nil {
		t.Fatalf("frontmatter = %v, err = %v", s.HasFrontmatter, s.FrontmatterErr)
	}
	if s.Frontmatter.Name != "demo-skill" || s.Frontmatter.Description != "Use when testing the parser." {
		t.Errorf("frontmatter = %#v", s.Frontmatter)
	}
	if s.Frontmatter.License != "MIT" || s.Frontmatter.Compatibility != "claude" || s.Frontmatter.AllowedTools != "Read" {
		t.Errorf("frontmatter extras = %#v", s.Frontmatter)
	}
	if s.Frontmatter.Metadata["owner"] != "agore" {
		t.Errorf("metadata = %#v", s.Frontmatter.Metadata)
	}
	if s.Body != "# Demo\n\nBody line.\n" {
		t.Errorf("Body = %q", s.Body)
	}
	if got := s.BodyLines(); got != 3 {
		t.Errorf("BodyLines = %d, want 3", got)
	}
}

func TestParseContentCRLF(t *testing.T) {
	content := "---\r\nname: demo\r\ndescription: Use when testing CRLF parsing.\r\n---\r\n# Title\r\n\r\nHello.\r\n"
	s := ParseContent([]byte(content))
	if !s.HasFrontmatter || s.FrontmatterErr != nil {
		t.Fatalf("frontmatter = %v, err = %v", s.HasFrontmatter, s.FrontmatterErr)
	}
	if s.Frontmatter.Name != "demo" {
		t.Errorf("Name = %q", s.Frontmatter.Name)
	}
	if strings.Contains(s.Body, "\r") {
		t.Errorf("Body still contains CR: %q", s.Body)
	}
	if !strings.Contains(s.Body, "# Title") {
		t.Errorf("Body = %q", s.Body)
	}
}

func TestParseContentFrontmatterErrors(t *testing.T) {
	t.Run("missing opening", func(t *testing.T) {
		s := ParseContent([]byte("# no frontmatter\n"))
		if s.HasFrontmatter {
			t.Error("HasFrontmatter = true")
		}
		if s.FrontmatterErr == nil {
			t.Error("expected error")
		}
		if s.Body != "# no frontmatter\n" {
			t.Errorf("Body = %q", s.Body)
		}
	})

	t.Run("missing closing", func(t *testing.T) {
		s := ParseContent([]byte("---\nname: demo\n# body\n"))
		if s.HasFrontmatter || s.FrontmatterErr == nil {
			t.Errorf("frontmatter = %v, err = %v", s.HasFrontmatter, s.FrontmatterErr)
		}
	})

	t.Run("invalid yaml", func(t *testing.T) {
		s := ParseContent([]byte("---\nname: [\n---\nbody\n"))
		if s.HasFrontmatter || s.FrontmatterErr == nil {
			t.Errorf("frontmatter = %v, err = %v", s.HasFrontmatter, s.FrontmatterErr)
		}
	})

	t.Run("bom", func(t *testing.T) {
		s := ParseContent([]byte("\ufeff---\nname: bom\n---\nbody\n"))
		if !s.HasFrontmatter || s.Frontmatter.Name != "bom" {
			t.Errorf("frontmatter = %#v, err = %v", s.Frontmatter, s.FrontmatterErr)
		}
	})

	t.Run("closing at eof", func(t *testing.T) {
		s := ParseContent([]byte("---\nname: eof\n---"))
		if !s.HasFrontmatter || s.Frontmatter.Name != "eof" {
			t.Errorf("frontmatter = %#v, err = %v", s.Frontmatter, s.FrontmatterErr)
		}
		if s.Body != "" {
			t.Errorf("Body = %q", s.Body)
		}
	})
}

func TestBodyLines(t *testing.T) {
	cases := []struct {
		body string
		want int
	}{
		{"", 0},
		{"\n", 0},
		{"one", 1},
		{"one\n", 1},
		{"one\ntwo\n", 2},
		{"one\ntwo\nthree", 3},
	}
	for _, tc := range cases {
		if got := (&Skill{Body: tc.body}).BodyLines(); got != tc.want {
			t.Errorf("BodyLines(%q) = %d, want %d", tc.body, got, tc.want)
		}
	}
}

func TestExtractReferences(t *testing.T) {
	body := strings.Join([]string{
		"See [guide](references/guide.md) and [script](scripts/run.sh).",
		"Also see [guide again](references/guide.md#section).",
		"External [site](https://example.com/x) and [mail](mailto:a@b.c).",
		"Anchor [jump](#local), absolute [abs](/etc/passwd), escape [up](../secret).",
		"Use `scripts/run.sh` and `assets/logo.png`.",
		"Query [q](references/guide.md?raw=1).",
		"Windows-ish [w](C:/tmp/x) and protocol [p](ftp://example.com/a).",
		"Explicit references/guide.md outside a code span and \"scripts/tool.sh\" quoted.",
		"Escapes [up2](../../outside.md).",
	}, "\n")
	refs := ExtractReferences(body)
	want := []string{"references/guide.md", "scripts/run.sh", "assets/logo.png", "scripts/tool.sh"}
	if !reflect.DeepEqual(refs, want) {
		t.Fatalf("refs = %#v, want %#v", refs, want)
	}
}

func TestExtractReferencesAbsolutePaths(t *testing.T) {
	for _, target := range []string{"/etc/passwd", "/", "//server/share/x"} {
		body := "See [abs](" + target + ")."
		if refs := ExtractReferences(body); len(refs) != 0 {
			t.Errorf("ExtractReferences(%q) = %#v, want none", target, refs)
		}
	}
}

func TestExtractReferencesDotPrefixAndPunctuation(t *testing.T) {
	body := strings.Join([]string{
		"See references/guide.md.",
		"Run `./scripts/run.sh`.",
		"Open [asset](./assets/logo.png), then read scripts/tool.sh;",
	}, "\n")
	refs := ExtractReferences(body)
	want := []string{"assets/logo.png", "references/guide.md", "scripts/run.sh", "scripts/tool.sh"}
	if !reflect.DeepEqual(refs, want) {
		t.Fatalf("refs = %#v, want %#v", refs, want)
	}
}

func TestUnknownFrontmatterFields(t *testing.T) {
	content := "---\nname: demo-skill\ndescription: Use when testing unknown fields.\nlicense: MIT\ncompatibility: claude\nallowed-tools: Read\nmetadata:\n  owner: agore\n---\nbody\n"
	s := ParseContent([]byte(content))
	if len(s.UnknownFields) != 0 {
		t.Fatalf("known fields flagged: %#v", s.UnknownFields)
	}

	content = "---\nname: demo-skill\ndescription: Use when testing unknown fields.\nallowed_tools: bash\nzeta: 1\n---\nbody\n"
	s = ParseContent([]byte(content))
	want := []string{"allowed_tools", "zeta"}
	if !reflect.DeepEqual(s.UnknownFields, want) {
		t.Fatalf("UnknownFields = %#v, want %#v", s.UnknownFields, want)
	}
}

func TestExtractReferencesDeduplicates(t *testing.T) {
	refs := ExtractReferences("[a](references/guide.md) [b](references/guide.md) references/guide.md")
	if !reflect.DeepEqual(refs, []string{"references/guide.md"}) {
		t.Fatalf("refs = %#v", refs)
	}
}

func TestLoad(t *testing.T) {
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
		t.Fatalf("Load: %v", err)
	}
	if !s.HasFrontmatter || s.Frontmatter.Name != "demo-skill" {
		t.Errorf("skill = %#v", s)
	}
	if s.Dir != skillDir || s.RelPath != "demo-skill" || s.Path != filepath.Join(skillDir, FileName) || s.FileName != FileName {
		t.Errorf("paths = %#v", s)
	}
	if !reflect.DeepEqual(s.References, []string{"references/guide.md"}) {
		t.Errorf("refs = %#v", s.References)
	}

	s.Root = dir
	if s.Root != dir {
		t.Error("Root assignment failed")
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
	skillPath := filepath.Join(t.TempDir(), "x", FileName)
	s := ParseFile(skillPath)
	if s.Dir != filepath.Dir(skillPath) || s.Path != skillPath {
		t.Errorf("skill = %#v", s)
	}
}

func TestTemplateMode(t *testing.T) {
	if got := templateMode("scripts/run.sh"); got != ScriptMode {
		t.Errorf("script mode = %o", got)
	}
	if got := templateMode("references/guide.md"); got != 0o644 {
		t.Errorf("guide mode = %o", got)
	}
}
