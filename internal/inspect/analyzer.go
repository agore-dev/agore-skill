// Package inspect analyses a parsed skill's context footprint.
package inspect

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/agore-dev/agore-skill/internal/skill"
)

// FileStat describes one file attached to a skill.
type FileStat struct {
	RelPath    string `json:"rel_path"`
	Category   string `json:"category"` // "references" | "scripts" | "assets" | "other"
	Tokens     int    `json:"tokens"`
	Lines      int    `json:"lines"`
	Bytes      int64  `json:"bytes"`
	Referenced bool   `json:"referenced"`
	Exists     bool   `json:"exists"`
	Executable bool   `json:"executable"`
	HasShebang bool   `json:"has_shebang"`
}

// Report is the complete inspect analysis for one skill.
type Report struct {
	SkillName     string     `json:"skill_name"`
	SkillDir      string     `json:"skill_dir"`
	L1Tokens      int        `json:"l1_tokens"`
	L2Tokens      int        `json:"l2_tokens"`
	L2Lines       int        `json:"l2_lines"`
	L3TotalTokens int        `json:"l3_total_tokens"`
	Files         []FileStat `json:"files"`
	BrokenRefs    []string   `json:"broken_refs"`
	OrphanFiles   []string   `json:"orphan_files"`
}

// EstimateTokens deterministically approximates a token count: ASCII text is
// measured at four bytes per token, non-ASCII runes at 1.5 tokens each.
func EstimateTokens(text string) int {
	if text == "" {
		return 0
	}
	asciiBytes := 0
	nonASCII := 0
	for _, r := range text {
		if r <= 127 {
			asciiBytes++
		} else {
			nonASCII++
		}
	}
	tokens := (asciiBytes+3)/4 + int(float64(nonASCII)*1.5)
	if tokens == 0 {
		return 1
	}
	return tokens
}

// Analyze scans the skill directory and returns its context report.
func Analyze(s *skill.Skill) (*Report, error) {
	if s == nil {
		return nil, fmt.Errorf("analyze: nil skill")
	}
	report := &Report{
		SkillName:   strings.TrimSpace(s.Frontmatter.Name),
		SkillDir:    s.RelPath,
		L1Tokens:    EstimateTokens(strings.TrimSpace(s.Frontmatter.Name + " " + s.Frontmatter.Description)),
		L2Tokens:    EstimateTokens(s.Body),
		L2Lines:     s.BodyLines(),
		Files:       []FileStat{},
		BrokenRefs:  []string{},
		OrphanFiles: []string{},
	}
	if report.SkillName == "" {
		report.SkillName = filepath.Base(s.Dir)
	}
	if report.SkillDir == "" {
		report.SkillDir = filepath.Base(s.Dir)
	}

	refs := make(map[string]struct{}, len(s.References))
	for _, ref := range s.References {
		refs[ref] = struct{}{}
	}

	existing := make(map[string]struct{})
	err := filepath.WalkDir(s.Dir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if entry.Name() == ".git" && path != s.Dir {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(s.Dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == skill.FileName {
			return nil
		}
		stat, err := os.Stat(path)
		if err != nil {
			return err
		}
		if !stat.Mode().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		_, referenced := refs[rel]
		existing[rel] = struct{}{}
		fileStat := FileStat{
			RelPath:    rel,
			Category:   category(rel),
			Tokens:     EstimateTokens(string(data)),
			Lines:      countLines(string(data)),
			Bytes:      stat.Size(),
			Referenced: referenced,
			Exists:     true,
			Executable: executable(stat.Mode(), data),
			HasShebang: strings.HasPrefix(string(data), "#!"),
		}
		report.Files = append(report.Files, fileStat)
		if fileStat.Category == "references" || fileStat.Category == "scripts" {
			if !referenced {
				report.OrphanFiles = append(report.OrphanFiles, rel)
			}
		}
		report.L3TotalTokens += fileStat.Tokens
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan skill directory %s: %w", s.Dir, err)
	}

	var broken []FileStat
	for _, ref := range s.References {
		if _, ok := existing[ref]; ok {
			continue
		}
		broken = append(broken, FileStat{
			RelPath:    ref,
			Category:   category(ref),
			Referenced: true,
			Exists:     false,
		})
		report.BrokenRefs = append(report.BrokenRefs, ref)
	}

	sort.Slice(report.Files, func(i, j int) bool { return report.Files[i].RelPath < report.Files[j].RelPath })
	sort.Slice(broken, func(i, j int) bool { return broken[i].RelPath < broken[j].RelPath })
	report.Files = append(report.Files, broken...)
	sort.Strings(report.BrokenRefs)
	sort.Strings(report.OrphanFiles)
	return report, nil
}

// executable reports whether a file can be run. Unix uses the POSIX execute
// bits; Windows has no such bits, so a shebang is the best signal a skill script
// carries there.
func executable(mode fs.FileMode, data []byte) bool {
	if runtime.GOOS == "windows" {
		return strings.HasPrefix(string(data), "#!")
	}
	return mode.Perm()&0o111 != 0
}

func category(rel string) string {
	rel = filepath.ToSlash(rel)
	idx := strings.IndexByte(rel, '/')
	if idx < 0 {
		return "other"
	}
	switch rel[:idx] {
	case "references", "scripts", "assets":
		return rel[:idx]
	default:
		return "other"
	}
}

func countLines(text string) int {
	text = strings.TrimSuffix(text, "\n")
	if text == "" {
		return 0
	}
	return strings.Count(text, "\n") + 1
}
