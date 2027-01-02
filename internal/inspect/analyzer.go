// Package inspect provides the CLI implementation.
package inspect

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/filefilter"
	"github.com/agore-dev/agore-skill/internal/git"
	"github.com/agore-dev/agore-skill/internal/skill"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// FileStat is part of the public package API.
type FileStat struct {
	RelPath    string `json:"rel_path"`
	Category   string `json:"category"`
	Tokens     int    `json:"tokens"`
	Lines      int    `json:"lines"`
	Bytes      int64  `json:"bytes"`
	Referenced bool   `json:"referenced"`
	Exists     bool   `json:"exists"`
	Executable bool   `json:"executable"`
	HasShebang bool   `json:"has_shebang"`
	Binary     bool   `json:"binary,omitempty"`
	Content    []byte `json:"-"`
}

// Report is part of the public package API.
type Report struct {
	SkillName         string     `json:"skill_name"`
	SkillDir          string     `json:"skill_dir"`
	L1Tokens          int        `json:"l1_tokens"`
	L2Tokens          int        `json:"l2_tokens"`
	L2Lines           int        `json:"l2_lines"`
	L3TotalTokens     int        `json:"l3_total_tokens"`
	LatestVersion     string     `json:"latest_version,omitempty"`
	UnreleasedCommits int        `json:"unreleased_commits,omitempty"`
	Files             []FileStat `json:"files"`
	BrokenRefs        []string   `json:"broken_refs"`
	OrphanFiles       []string   `json:"orphan_files"`
}

// Git provides the git queries needed for version reporting. Callers can
// inject an implementation instead of shelling out directly.
type Git interface {
	LatestTag(root, skill string, rootSkill bool) string
	ChangelogCommits(root, skillRelPath, previousTag, currentTag string) ([]string, error)
}

type defaultGit struct{}

func (defaultGit) LatestTag(root, skill string, rootSkill bool) string {
	return git.LatestTag(root, skill, rootSkill)
}
func (defaultGit) ChangelogCommits(root, skillRelPath, previousTag, currentTag string) ([]string, error) {
	return git.ChangelogCommits(root, skillRelPath, previousTag, currentTag)
}

// FileEntry describes a pre-collected regular file inside a skill directory.
type FileEntry struct {
	RelPath string
	AbsPath string
	Mode    fs.FileMode
	Size    int64
}

// Options is part of the public package API.
type Options struct {
	Root        string
	Exclude     []string
	SkipVersion bool
	Git         Git
	RulesCache  *filefilter.Cache
	Files       []FileEntry
}

// EstimateTokens is part of the public package API.
func EstimateTokens(text string) int {
	if text == "" {
		return 0
	}
	asciiBytes, nonASCII := 0, 0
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

// Analyze is part of the public package API.
func Analyze(s *skill.Skill) (*Report, error) {
	return AnalyzeWithOptions(s, Options{Root: safeRoot(s), Exclude: config.Default().Skill.Exclude})
}

func safeRoot(s *skill.Skill) string {
	if s == nil {
		return ""
	}
	return s.Root
}

// AnalyzeWithOptions is part of the public package API.
func AnalyzeWithOptions(s *skill.Skill, opts Options) (*Report, error) {
	if s == nil {
		return nil, fmt.Errorf("analyze: nil skill")
	}
	root := opts.Root
	if root == "" {
		root = s.Root
	}
	report := &Report{
		SkillName: strings.TrimSpace(s.Frontmatter.Name), SkillDir: s.RelPath,
		L1Tokens: EstimateTokens(strings.TrimSpace(s.Frontmatter.Name + " " + s.Frontmatter.Description)),
		L2Tokens: EstimateTokens(s.Body), L2Lines: s.BodyLines(),
		Files: []FileStat{}, BrokenRefs: []string{}, OrphanFiles: []string{},
	}
	if report.SkillName == "" {
		report.SkillName = filepath.Base(s.Dir)
	}
	if report.SkillDir == "" {
		report.SkillDir = filepath.Base(s.Dir)
	}
	filter := filefilter.NewWithRules(root, s.Dir, opts.Exclude, opts.RulesCache)
	existing, contents := map[string]struct{}{}, map[string][]byte{}
	var fileStats []FileStat
	var err error
	if len(opts.Files) > 0 {
		fileStats, err = walkSkillEntries(s.EntryFileName(), opts.Files, existing, contents)
	} else {
		fileStats, err = walkSkill(s.Dir, s.EntryFileName(), filter, existing, contents)
	}
	if err != nil {
		return nil, fmt.Errorf("scan skill directory %s: %w", s.Dir, err)
	}
	referenced := collectReferences(s, existing, contents)
	for i := range fileStats {
		_, fileStats[i].Referenced = referenced[fileStats[i].RelPath]
		report.L3TotalTokens += fileStats[i].Tokens
		if (fileStats[i].Category == "references" || fileStats[i].Category == "scripts") && !fileStats[i].Referenced {
			report.OrphanFiles = append(report.OrphanFiles, fileStats[i].RelPath)
		}
	}
	var broken []FileStat
	for ref := range referenced {
		if _, ok := existing[ref]; ok || filter.Skip(ref, false) {
			continue
		}
		if _, err := os.Lstat(filepath.Join(s.Dir, filepath.FromSlash(ref))); err == nil {
			continue
		}
		broken = append(broken, FileStat{RelPath: ref, Category: category(ref), Referenced: true})
		report.BrokenRefs = append(report.BrokenRefs, ref)
	}
	report.Files = append(fileStats, broken...)
	sort.Slice(report.Files, func(i, j int) bool { return report.Files[i].RelPath < report.Files[j].RelPath })
	sort.Strings(report.BrokenRefs)
	sort.Strings(report.OrphanFiles)
	if !opts.SkipVersion {
		gitOps := opts.Git
		if gitOps == nil {
			gitOps = defaultGit{}
		}
		populateVersion(report, s, root, gitOps)
	}
	return report, nil
}

// ErrSkillTooLarge reports a skill whose text files exceed the 64 MiB aggregate
// read budget.
var ErrSkillTooLarge = errors.New("skill exceeds aggregate read limit")

func walkSkill(dir, entryName string, filter *filefilter.Filter, existing map[string]struct{}, contents map[string][]byte) ([]FileStat, error) {
	var stats []FileStat
	var totalRead int64
	err := filepath.WalkDir(dir, func(entryPath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(dir, entryPath)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if entry.IsDir() {
			if entryPath != dir {
				filter.LoadNestedIgnore(rel)
				if filter.Skip(rel, true) {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if rel == entryName || filter.Skip(rel, false) {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		data, binary, shebang, readErr := readSkillFile(entryPath, &totalRead)
		if readErr != nil {
			return readErr
		}
		tokens, lineCount, content := 0, 0, []byte(nil)
		if !binary {
			text := string(data)
			tokens, lineCount, content = EstimateTokens(text), countLines(text), data
		}
		existing[rel], contents[rel] = struct{}{}, content
		stats = append(stats, FileStat{
			RelPath: rel, Category: category(rel), Tokens: tokens, Lines: lineCount, Bytes: info.Size(), Exists: true,
			Executable: executable(info.Mode(), shebang), HasShebang: shebang,
			Binary: binary, Content: content,
		})
		return nil
	})
	return stats, err
}

func walkSkillEntries(entryName string, entries []FileEntry, existing map[string]struct{}, contents map[string][]byte) ([]FileStat, error) {
	var stats []FileStat
	var totalRead int64
	for _, entry := range entries {
		if entry.RelPath == entryName {
			continue
		}
		data, binary, shebang, err := readSkillFile(entry.AbsPath, &totalRead)
		if err != nil {
			return nil, err
		}
		tokens, lineCount, content := 0, 0, []byte(nil)
		if !binary {
			text := string(data)
			tokens, lineCount, content = EstimateTokens(text), countLines(text), data
		}
		existing[entry.RelPath], contents[entry.RelPath] = struct{}{}, content
		stats = append(stats, FileStat{
			RelPath: entry.RelPath, Category: category(entry.RelPath), Tokens: tokens, Lines: lineCount, Bytes: entry.Size, Exists: true,
			Executable: executable(entry.Mode, shebang), HasShebang: shebang,
			Binary: binary, Content: content,
		})
	}
	return stats, nil
}

// readSkillFile reads at most the first 512 bytes to classify binary/shebang
// content, loading the remainder only for text files within the per-file and
// aggregate limits.
func readSkillFile(filePath string, totalRead *int64) ([]byte, bool, bool, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, false, false, err
	}
	defer func() { _ = f.Close() }()
	sample := make([]byte, 512)
	n, err := io.ReadFull(f, sample)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, false, false, err
	}
	sample = sample[:n]
	shebang := bytes.HasPrefix(sample, []byte("#!"))
	if bytes.IndexByte(sample, 0) >= 0 {
		return nil, true, shebang, nil
	}
	if *totalRead += int64(n); *totalRead > skill.MaxSkillTotalBytes {
		return nil, false, false, ErrSkillTooLarge
	}
	rest, err := io.ReadAll(io.LimitReader(f, skill.MaxTextFileBytes-int64(n)+1))
	if err != nil {
		return nil, false, false, err
	}
	if int64(n)+int64(len(rest)) > skill.MaxTextFileBytes {
		return nil, false, false, fmt.Errorf("file %s exceeds the %d-byte text limit", filepath.Base(filePath), skill.MaxTextFileBytes)
	}
	if *totalRead += int64(len(rest)); *totalRead > skill.MaxSkillTotalBytes {
		return nil, false, false, ErrSkillTooLarge
	}
	data := append(sample, rest...)
	return data, false, shebang, nil
}

func collectReferences(s *skill.Skill, existing map[string]struct{}, contents map[string][]byte) map[string]struct{} {
	refs := map[string]struct{}{}
	queue := append([]string(nil), s.References...)
	for len(queue) > 0 {
		raw := queue[0]
		queue = queue[1:]
		ref, ok := skill.NormalizeRef(raw)
		if !ok {
			continue
		}
		if _, seen := refs[ref]; seen {
			continue
		}
		refs[ref] = struct{}{}
		if !strings.HasPrefix(ref, "references/") || !strings.HasSuffix(strings.ToLower(ref), ".md") {
			continue
		}
		if _, ok := existing[ref]; !ok {
			continue
		}
		data := contents[ref]
		if data == nil {
			bounded, err := os.Open(filepath.Join(s.Dir, filepath.FromSlash(ref)))
			if err != nil {
				continue
			}
			data, _ = io.ReadAll(io.LimitReader(bounded, skill.MaxTextFileBytes+1))
			_ = bounded.Close()
			if len(data) > skill.MaxTextFileBytes {
				data = nil
			}
		}
		if data == nil {
			continue
		}
		for _, sub := range skill.ExtractReferences(string(data)) {
			if !strings.HasPrefix(sub, "references/") && !strings.HasPrefix(sub, "scripts/") && !strings.HasPrefix(sub, "assets/") {
				sub = path.Clean(path.Join(path.Dir(ref), sub))
			}
			queue = append(queue, sub)
		}
	}
	return refs
}

func populateVersion(report *Report, s *skill.Skill, root string, gitOps Git) {
	if root == "" {
		return
	}
	rel := filepath.ToSlash(filepath.Clean(s.RelPath))
	if s.RelPath == "" {
		rel = "."
	}
	latestTag := gitOps.LatestTag(root, report.SkillName, rel == ".")
	if latestTag == "" {
		return
	}
	report.LatestVersion = latestTag[strings.LastIndex(latestTag, "/")+1:]
	if commits, err := gitOps.ChangelogCommits(root, rel, latestTag, "HEAD"); err == nil {
		report.UnreleasedCommits = len(commits)
	}
}

func executable(mode fs.FileMode, shebang bool) bool {
	if runtime.GOOS == "windows" {
		return shebang
	}
	return mode.Perm()&0o111 != 0
}

func category(rel string) string {
	rel = filepath.ToSlash(rel)
	if idx := strings.IndexByte(rel, '/'); idx >= 0 {
		switch rel[:idx] {
		case "references", "scripts", "assets":
			return rel[:idx]
		}
	}
	return "other"
}

func countLines(text string) int {
	text = strings.TrimSuffix(text, "\n")
	if text == "" {
		return 0
	}
	return strings.Count(text, "\n") + 1
}
