package fix

import (
	"bytes"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

// Diff is one file's pending change, named relative to the workspace root.
type Diff struct {
	Name    string
	Old     []byte
	New     []byte
	OldMode fs.FileMode
	NewMode fs.FileMode
}

const (
	diffContext  = 3
	diffFallback = 4_000_000
)

// UnifiedDiff renders deterministic unified diffs with a/ and b/ prefixes and
// no timestamps. Mode-only changes use git-style old mode/new mode lines.
func UnifiedDiff(diffs []Diff) string {
	ordered := append([]Diff(nil), diffs...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Name < ordered[j].Name })

	var out strings.Builder
	for _, diff := range ordered {
		textChanged := !bytes.Equal(diff.Old, diff.New)
		modeChanged := diff.OldMode.Perm() != diff.NewMode.Perm()
		if !textChanged && !modeChanged {
			continue
		}
		if modeChanged {
			fmt.Fprintf(&out, "diff --git a/%s b/%s\n", diff.Name, diff.Name)
			fmt.Fprintf(&out, "old mode 100%o\n", diff.OldMode.Perm())
			fmt.Fprintf(&out, "new mode 100%o\n", diff.NewMode.Perm())
		}
		if !textChanged {
			continue
		}
		fmt.Fprintf(&out, "--- a/%s\n", diff.Name)
		fmt.Fprintf(&out, "+++ b/%s\n", diff.Name)
		writeHunks(&out, splitDiffLines(diff.Old), splitDiffLines(diff.New))
	}
	return out.String()
}

type diffLine struct {
	text    string
	newline bool
}

func splitDiffLines(data []byte) []diffLine {
	if len(data) == 0 {
		return nil
	}
	var lines []diffLine
	start := 0
	for i, b := range data {
		if b != '\n' {
			continue
		}
		lines = append(lines, diffLine{text: string(data[start:i]), newline: true})
		start = i + 1
	}
	if start < len(data) {
		lines = append(lines, diffLine{text: string(data[start:])})
	}
	return lines
}

type opKind int

const (
	opEqual opKind = iota
	opRemove
	opAdd
)

type diffOp struct {
	kind opKind
	line diffLine
}

func writeHunks(out *strings.Builder, oldLines, newLines []diffLine) {
	ops := diffOps(oldLines, newLines)
	if len(ops) == 0 {
		return
	}
	oldBefore := make([]int, len(ops)+1)
	newBefore := make([]int, len(ops)+1)
	for i, op := range ops {
		oldBefore[i+1] = oldBefore[i]
		newBefore[i+1] = newBefore[i]
		switch op.kind {
		case opEqual:
			oldBefore[i+1]++
			newBefore[i+1]++
		case opRemove:
			oldBefore[i+1]++
		case opAdd:
			newBefore[i+1]++
		}
	}

	type hunk struct{ start, end int }
	var hunks []hunk
	for i := 0; i < len(ops); {
		if ops[i].kind == opEqual {
			i++
			continue
		}
		start := maxInt(0, i-diffContext)
		end := i
		for end < len(ops) {
			if ops[end].kind != opEqual {
				end++
				continue
			}
			next := end
			for next < len(ops) && ops[next].kind == opEqual {
				next++
			}
			if next == len(ops) || next-end > diffContext*2 {
				break
			}
			end = next
		}
		end = minInt(len(ops), end+diffContext)
		if len(hunks) > 0 && start <= hunks[len(hunks)-1].end {
			hunks[len(hunks)-1].end = end
		} else {
			hunks = append(hunks, hunk{start: start, end: end})
		}
		i = end
	}

	for _, h := range hunks {
		oldStart, newStart := oldBefore[h.start], newBefore[h.start]
		oldCount, newCount := oldBefore[h.end]-oldStart, newBefore[h.end]-newStart
		if oldCount == 0 {
			oldStart--
		}
		if newCount == 0 {
			newStart--
		}
		fmt.Fprintf(out, "@@ -%d,%d +%d,%d @@\n", oldStart+1, oldCount, newStart+1, newCount)
		for _, op := range ops[h.start:h.end] {
			switch op.kind {
			case opEqual:
				out.WriteString(" ")
			case opRemove:
				out.WriteString("-")
			case opAdd:
				out.WriteString("+")
			}
			out.WriteString(op.line.text)
			out.WriteString("\n")
			if !op.line.newline {
				out.WriteString("\\ No newline at end of file\n")
			}
		}
	}
}

// diffOps computes a line-level edit script with a longest-common-subsequence
// table. Large files fall back to one remove-all/add-all pair so memory and
// time stay bounded.
func diffOps(a, b []diffLine) []diffOp {
	if len(a) == 0 {
		return additions(b)
	}
	if len(b) == 0 {
		return removals(a)
	}
	if len(a)*len(b) > diffFallback {
		return append(removals(a), additions(b)...)
	}
	table := make([][]int, len(a)+1)
	for i := range table {
		table[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				table[i][j] = table[i+1][j+1] + 1
			} else if table[i+1][j] >= table[i][j+1] {
				table[i][j] = table[i+1][j]
			} else {
				table[i][j] = table[i][j+1]
			}
		}
	}
	var ops []diffOp
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			ops = append(ops, diffOp{kind: opEqual, line: a[i]})
			i++
			j++
		case table[i+1][j] >= table[i][j+1]:
			ops = append(ops, diffOp{kind: opRemove, line: a[i]})
			i++
		default:
			ops = append(ops, diffOp{kind: opAdd, line: b[j]})
			j++
		}
	}
	for ; i < len(a); i++ {
		ops = append(ops, diffOp{kind: opRemove, line: a[i]})
	}
	for ; j < len(b); j++ {
		ops = append(ops, diffOp{kind: opAdd, line: b[j]})
	}
	return ops
}

func additions(lines []diffLine) []diffOp {
	ops := make([]diffOp, 0, len(lines))
	for _, line := range lines {
		ops = append(ops, diffOp{kind: opAdd, line: line})
	}
	return ops
}

func removals(lines []diffLine) []diffOp {
	ops := make([]diffOp, 0, len(lines))
	for _, line := range lines {
		ops = append(ops, diffOp{kind: opRemove, line: line})
	}
	return ops
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
