// Package inspect analyses a parsed skill's context footprint.
package inspect

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"

	"github.com/agore-dev/agore-skill/internal/config"
	"github.com/agore-dev/agore-skill/internal/filefilter"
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
	Binary     bool   `json:"binary,omitempty"`
}

// Report is the complete inspect analysis for one skill.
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

// Options controls the root used for .gitignore and version lookups plus the
// domain exclusion globs applied while scanning.
type Options struct {
	Root    string
	Exclude []string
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

// Analyze scans the skill directory and returns its context report using the
// built-in defaults for root and exclusions.
func Analyze(s *skill.Skill) (*Report, error) {
	if s == nil {
		return nil, fmt.Errorf("analyze: nil skill")
	}
	return AnalyzeWithOptions(s, Options{Root: s.Root, Exclude: config.Default().Skill.Exclude})
}

// AnalyzeWithOptions scans the skill directory with an explicit workspace root
// and exclusion list.
func AnalyzeWithOptions(s *skill.Skill, opts Options) (*Report, error) {
	if s == nil {
		return nil, fmt.Errorf("analyze: nil skill")
	}
	root := opts.Root
	if root == "" {
		root = s.Root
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

	filter := filefilter.New(root, s.Dir, opts.Exclude)
	existing := make(map[string]struct{})
	var fileStats []FileStat
	err := filepath.WalkDir(s.Dir, func(entryPath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(s.Dir, entryPath)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if entry.IsDir() {
			if entryPath == s.Dir {
				return nil
			}
			if filter.Skip(rel, true) {
				return filepath.SkipDir
			}
			return nil
		}
		if rel == s.EntryFileName() {
			return nil
		}
		if filter.Skip(rel, false) {
			return nil
		}
		stat, err := os.Stat(entryPath)
		if err != nil {
			return err
		}
		if !stat.Mode().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(entryPath)
		if err != nil {
			return err
		}
		binary := isBinaryData(data)
		tokens := EstimateTokens(string(data))
		lines := countLines(string(data))
		if binary {
			tokens = 0
			lines = 0
		}
		fileStat := FileStat{
			RelPath:    rel,
			Category:   category(rel),
			Tokens:     tokens,
			Lines:      lines,
			Bytes:      stat.Size(),
			Exists:     true,
			Executable: executable(stat.Mode(), data),
			HasShebang: strings.HasPrefix(string(data), "#!"),
			Binary:     binary,
		}
		existing[rel] = struct{}{}
		fileStats = append(fileStats, fileStat)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan skill directory %s: %w", s.Dir, err)
	}

	referenced := collectReferences(s, existing)

	for i := range fileStats {
		if _, ok := referenced[fileStats[i].RelPath]; ok {
			fileStats[i].Referenced = true
		}
		report.L3TotalTokens += fileStats[i].Tokens
		if fileStats[i].Category == "references" || fileStats[i].Category == "scripts" {
			if !fileStats[i].Referenced {
				report.OrphanFiles = append(report.OrphanFiles, fileStats[i].RelPath)
			}
		}
	}

	var broken []FileStat
	for ref := range referenced {
		if _, ok := existing[ref]; ok {
			continue
		}
		if filter.Skip(ref, false) {
			continue
		}
		if _, err := os.Stat(filepath.Join(s.Dir, filepath.FromSlash(ref))); err == nil {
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

	report.Files = fileStats
	sort.Slice(report.Files, func(i, j int) bool { return report.Files[i].RelPath < report.Files[j].RelPath })
	sort.Slice(broken, func(i, j int) bool { return broken[i].RelPath < broken[j].RelPath })
	report.Files = append(report.Files, broken...)
	sort.Strings(report.BrokenRefs)
	sort.Strings(report.OrphanFiles)

	populateVersion(report, s, root)
	return report, nil
}

// collectReferences walks the references/ Markdown graph breadth first and
// returns every reachable path. Direct references seed the queue; relative
// links discovered in one reference file are resolved against its directory.
// A visited set makes cycles harmless.
func collectReferences(s *skill.Skill, existing map[string]struct{}) map[string]struct{} {
	referenced := make(map[string]struct{})
	visited := make(map[string]struct{})
	var queue []string

	add := func(ref string) {
		ref = normalizeReference(ref)
		if ref == "" {
			return
		}
		referenced[ref] = struct{}{}
		if _, ok := visited[ref]; ok {
			return
		}
		visited[ref] = struct{}{}
		queue = append(queue, ref)
	}
	for _, ref := range s.References {
		add(ref)
	}

	for len(queue) > 0 {
		ref := queue[0]
		queue = queue[1:]
		if !strings.HasPrefix(ref, "references/") || !strings.HasSuffix(strings.ToLower(ref), ".md") {
			continue
		}
		if _, ok := existing[ref]; !ok {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.Dir, filepath.FromSlash(ref)))
		if err != nil {
			continue
		}
		for _, sub := range subReferences(ref, string(data)) {
			add(sub)
		}
	}
	return referenced
}

var markdownLinkRe = regexp.MustCompile(`\[[^\]]*\]\(([^)#\s]+)`)
var schemeRe = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)

// subReferences returns the references declared by one reference Markdown file.
func subReferences(current, content string) []string {
	seen := make(map[string]struct{})
	var refs []string
	insert := func(candidate string) {
		if candidate == "" {
			return
		}
		if _, ok := seen[candidate]; ok {
			return
		}
		seen[candidate] = struct{}{}
		refs = append(refs, candidate)
	}
	for _, ref := range skill.ExtractReferences(content) {
		ref = normalizeReference(ref)
		if ref != "" {
			insert(resolveReference(current, ref))
		}
	}
	for _, match := range markdownLinkRe.FindAllStringSubmatch(content, -1) {
		insert(resolveLink(current, match[1]))
	}
	return refs
}

// resolveLink resolves a raw Markdown link target discovered in a reference
// file. Targets already rooted at references/, scripts/ or assets/ stay
// skill-relative; everything else is joined to the referencing file's
// directory and rejected if it escapes the skill root.
func resolveLink(current, target string) string {
	target = strings.TrimSpace(target)
	target = strings.TrimRight(target, ".,;:!?")
	target = strings.Trim(target, "<>\"'`")
	if target == "" {
		return ""
	}
	lower := strings.ToLower(target)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(lower, "#") ||
		strings.HasPrefix(lower, "data:") || schemeRe.MatchString(target) {
		return ""
	}
	if idx := strings.IndexAny(target, "?#"); idx >= 0 {
		target = target[:idx]
	}
	if target == "" || strings.HasPrefix(target, "/") || filepath.IsAbs(target) {
		return ""
	}
	cleaned := strings.TrimPrefix(filepath.ToSlash(filepath.Clean(target)), "./")
	if strings.HasPrefix(cleaned, "references/") || strings.HasPrefix(cleaned, "scripts/") || strings.HasPrefix(cleaned, "assets/") {
		return cleaned
	}
	resolved := path.Clean(path.Join(path.Dir(current), cleaned))
	if resolved == "." || resolved == ".." || strings.HasPrefix(resolved, "../") || strings.HasPrefix(resolved, "/") {
		return ""
	}
	return resolved
}

func normalizeReference(ref string) string {
	ref = strings.TrimSpace(ref)
	ref = strings.TrimRight(ref, ".,;:!?")
	ref = strings.Trim(ref, "<>\"'`")
	if ref == "" {
		return ""
	}
	lower := strings.ToLower(ref)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(lower, "#") ||
		strings.HasPrefix(lower, "data:") || schemeRe.MatchString(ref) {
		return ""
	}
	if idx := strings.IndexAny(ref, "?#"); idx >= 0 {
		ref = ref[:idx]
	}
	if ref == "" || strings.HasPrefix(ref, "/") || filepath.IsAbs(ref) {
		return ""
	}
	ref = filepath.ToSlash(filepath.Clean(ref))
	ref = strings.TrimPrefix(ref, "./")
	if ref == "." || ref == ".." || strings.HasPrefix(ref, "../") {
		return ""
	}
	return ref
}

func resolveReference(current, ref string) string {
	if strings.HasPrefix(ref, "references/") || strings.HasPrefix(ref, "scripts/") || strings.HasPrefix(ref, "assets/") {
		return ref
	}
	resolved := path.Clean(path.Join(path.Dir(current), ref))
	if resolved == "." || resolved == ".." || strings.HasPrefix(resolved, "../") {
		return ""
	}
	return resolved
}

func isBinaryData(data []byte) bool {
	sample := data
	if len(sample) > 512 {
		sample = sample[:512]
	}
	return bytes.IndexByte(sample, 0) >= 0
}

var semverRe = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)

func populateVersion(report *Report, s *skill.Skill, root string) {
	if root == "" {
		return
	}
	skillName := report.SkillName
	latestTag := firstSemverTag(root, skillName+"/v*", skillName+"/")
	if latestTag == "" && filepath.ToSlash(filepath.Clean(orDefault(s.RelPath, "."))) == "." {
		latestTag = firstSemverTag(root, "v*", "")
	}
	if latestTag == "" {
		return
	}
	version := latestTag
	if idx := strings.LastIndex(latestTag, "/"); idx >= 0 {
		version = latestTag[idx+1:]
	}
	report.LatestVersion = version

	rel := filepath.ToSlash(filepath.Clean(orDefault(s.RelPath, ".")))
	out, err := gitOutput(root, "log", latestTag+"..HEAD", "--oneline", "--", rel)
	if err != nil {
		return
	}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if strings.TrimSpace(line) != "" {
			report.UnreleasedCommits++
		}
	}
}

func firstSemverTag(root, pattern, prefix string) string {
	out, err := gitOutput(root, "tag", "--list", pattern, "--sort=-v:refname")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(out, "\n") {
		tag := strings.TrimSpace(line)
		if tag == "" {
			continue
		}
		version := tag
		if prefix != "" {
			if !strings.HasPrefix(tag, prefix) {
				continue
			}
			version = strings.TrimPrefix(tag, prefix)
		} else if strings.Contains(tag, "/") {
			continue
		}
		if semverRe.MatchString(version) {
			return tag
		}
	}
	return ""
}

func gitOutput(root string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func orDefault(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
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
