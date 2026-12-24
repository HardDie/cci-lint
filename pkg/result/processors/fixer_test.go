package processors

import (
	"bytes"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
)

func edit(start, end int, text string) result.Edit {
	return result.Edit{Start: start, End: end, NewText: text}
}

// fixable has the edits in the file of the issue.
func fixable(file, linter string, line, col int, edits ...result.Edit) result.Issue {
	i := issue(file, line, col, linter)
	i.Fix = &result.Fix{Edits: edits}

	for k := range edits {
		edits[k].Filename = file
	}

	return i
}

func fixerFile(t *testing.T, text string) string {
	t.Helper()

	file := filepath.Join(t.TempDir(), "ä b.c")
	require.NoError(t, os.WriteFile(file, []byte(text), 0o600))

	return file
}

func content(t *testing.T, file string) string {
	t.Helper()

	data, err := os.ReadFile(file)
	require.NoError(t, err)

	return string(data)
}

func fix(t *testing.T, issues ...result.Issue) (rest []result.Issue, log string) {
	t.Helper()

	var buf bytes.Buffer

	rest, err := NewFixer(logutils.NewStderrLog(&buf, true)).Process(issues)
	require.NoError(t, err)

	return rest, buf.String()
}

func TestFixer_Overlaps(t *testing.T) {
	const src = "0123456789"

	// Each fix is of its own issue; the linter is "b" for those in other.
	tests := []struct {
		name  string
		fixes [][]result.Edit
		other map[int]bool
		want  string
		left  int
	}{
		{name: "apart", fixes: [][]result.Edit{{edit(1, 2, "a")}, {edit(5, 5, "b")}, {edit(3, 4, "")}}, want: "0a24b56789"},
		{name: "first wins", fixes: [][]result.Edit{{edit(1, 4, "a")}, {edit(3, 5, "b")}}, want: "0a456789", left: 1},
		{name: "all or none", fixes: [][]result.Edit{{edit(1, 4, "a")}, {edit(3, 5, "b"), edit(8, 9, "c")}}, want: "0a456789", left: 1},
		{name: "identical", fixes: [][]result.Edit{{edit(1, 4, "a")}, {edit(1, 4, "a")}}, want: "0a456789"},
		{name: "identical insertions", fixes: [][]result.Edit{{edit(1, 1, "a")}, {edit(1, 1, "a")}}, want: "0a123456789"},
		{name: "different insertions", fixes: [][]result.Edit{{edit(1, 1, "a")}, {edit(1, 1, "b")}}, want: "0a123456789", left: 1},
		{
			name:  "nested braces need both ends",
			fixes: [][]result.Edit{{edit(1, 1, "{"), edit(8, 8, "}")}, {edit(4, 4, "{"), edit(8, 8, "}")}},
			want:  "0{1234567}89", left: 1,
		},
		{
			name:  "shared include",
			fixes: [][]result.Edit{{edit(0, 0, "#include <a>\n"), edit(3, 4, "x")}, {edit(0, 0, "#include <a>\n"), edit(6, 7, "y")}},
			want:  "#include <a>\n012x45y789",
		},
		{name: "partly shared", fixes: [][]result.Edit{{edit(1, 2, "a")}, {edit(1, 2, "a"), edit(5, 6, "b")}}, want: "0a234b6789"},
		{name: "deleted already", fixes: [][]result.Edit{{edit(1, 6, "")}, {edit(2, 3, ""), edit(4, 6, "")}}, want: "06789"},
		{name: "half deleted already", fixes: [][]result.Edit{{edit(1, 6, "")}, {edit(2, 3, ""), edit(8, 9, "")}}, want: "06789", left: 1},
		{name: "replaced inside of a deletion", fixes: [][]result.Edit{{edit(1, 6, "")}, {edit(2, 3, "x")}}, want: "06789", left: 1},
		{name: "neighbors", fixes: [][]result.Edit{{edit(1, 3, "")}, {edit(3, 5, "")}}, want: "056789"},
		{name: "neighbors of two linters", fixes: [][]result.Edit{{edit(1, 3, "")}, {edit(3, 5, "")}}, other: map[int]bool{1: true}, want: "03456789", left: 1},
		{name: "insertion at an edge", fixes: [][]result.Edit{{edit(1, 3, "x")}, {edit(3, 3, "y")}}, want: "0x3456789", left: 1},
		{name: "one fix, touching", fixes: [][]result.Edit{{edit(3, 3, "b"), edit(3, 5, "c"), edit(1, 3, "a"), edit(3, 3, "B")}}, want: "0abBc56789"},
		{name: "one fix, overlapping", fixes: [][]result.Edit{{edit(3, 5, "b"), edit(4, 6, "c")}}, want: src, left: 1},
		{name: "no change", fixes: [][]result.Edit{{edit(3, 5, "34")}, {}}, want: src, left: 2},
		{name: "whole file", fixes: [][]result.Edit{{edit(0, 10, "")}}, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := fixerFile(t, src)

			var issues []result.Issue

			for i, edits := range tt.fixes {
				linter := "a"
				if tt.other[i] {
					linter = "b"
				}

				issues = append(issues, fixable(file, linter, 1, 1, edits...))
			}

			rest, _ := fix(t, issues...)
			assert.Equal(t, tt.want, content(t, file))
			assert.Len(t, rest, tt.left)
		})
	}
}

func TestFixer_Log(t *testing.T) {
	one, two := fixerFile(t, "abc"), fixerFile(t, "abc")

	rest, log := fix(t,
		fixable(one, "a", 1, 1, edit(0, 1, "x")), fixable(one, "a", 1, 1, edit(0, 2, "y")),
		fixable(two, "a", 1, 3, edit(2, 3, "\xff\r\n")), issue(two, 1, 1, "a"))
	assert.Len(t, rest, 2)
	assert.Equal(t, "xbc", content(t, one))
	assert.Equal(t, "ab\xff\r\n", content(t, two))
	assert.Contains(t, log, "INFO fixed 2 issues in 2 files\n")
	assert.Contains(t, log, "INFO 1 fixes were skipped")

	for _, i := range rest {
		assert.Nil(t, i.Fix)
	}
}

func TestFixer_LeavesFilesAlone(t *testing.T) {
	file, other := fixerFile(t, "abc"), fixerFile(t, "abc")

	foreign := fixable(file, "a", 1, 1, edit(0, 1, "x"), edit(1, 2, "x"))
	foreign.Fix.Edits[1].Filename = other

	rest, log := fix(t, foreign, fixable("rel.c", "a", 1, 1, edit(0, 1, "x")))
	assert.Len(t, rest, 2)
	assert.Empty(t, log)

	missing := filepath.Join(t.TempDir(), "gone.c")
	rest, log = fix(t,
		fixable(file, "a", 1, 1, edit(0, 1, "x")), fixable(file, "a", 1, 1, edit(2, 4, "")),
		fixable(missing, "a", 1, 1, edit(0, 1, "x")), fixable(other, "a", 1, 1, edit(0, 1, "x")))
	assert.Len(t, rest, 3)
	assert.Contains(t, log, "WARN can't fix "+file+": a fix is outside of the file")
	assert.Contains(t, log, "WARN can't fix "+missing)
	assert.Equal(t, "abc", content(t, file))
	assert.Equal(t, "xbc", content(t, other), "a bad file does not stop the others")
}

func TestFixer_ChangedFile(t *testing.T) {
	file := fixerFile(t, "abc")

	var log bytes.Buffer

	f := NewFixer(logutils.NewStderrLog(&log, false))
	f.started = time.Now().Add(-time.Hour)

	rest, err := f.Process([]result.Issue{fixable(file, "a", 1, 1, edit(0, 1, "x"))})
	require.NoError(t, err)
	assert.Len(t, rest, 1)
	assert.Contains(t, log.String(), "was changed while it was linted")
	assert.Equal(t, "abc", content(t, file))

	future := time.Now().Add(time.Hour)
	require.NoError(t, os.Chtimes(file, future, future))

	rest, err = f.Process([]result.Issue{fixable(file, "a", 1, 1, edit(0, 1, "x"))})
	require.NoError(t, err)
	assert.Empty(t, rest)
}

func TestFixer_ReadOnly(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root may write everything")
	}

	file := fixerFile(t, "abc")
	require.NoError(t, os.Chmod(file, 0o400))

	rest, log := fix(t, fixable(file, "a", 1, 1, edit(0, 1, "x")))
	assert.Len(t, rest, 1)
	assert.Contains(t, log, "WARN can't fix")
	assert.Equal(t, "abc", content(t, file))

	require.NoError(t, os.Chmod(file, 0o600)) // Windows can't remove it otherwise
}

func TestFixer_MovesPositions(t *testing.T) {
	//             0    5    10   15   20
	const src = "aaaa\nbbbb\ncccc\ndddd\neeee\n"

	type pos struct{ line, col int }

	tests := []struct {
		name  string
		edits []result.Edit
		moved map[pos]pos
	}{
		{"line deleted", []result.Edit{edit(5, 10, "")}, map[pos]pos{
			{1, 2}: {1, 2}, {2, 0}: {2, 0}, {2, 3}: {2, 1}, {3, 0}: {2, 0}, {5, 4}: {4, 4}, {0, 0}: {0, 0}, {9, 1}: {8, 1},
		}},
		{"line inserted", []result.Edit{edit(5, 5, "x\n")}, map[pos]pos{{1, 9}: {1, 9}, {2, 0}: {3, 0}, {2, 1}: {3, 1}}},
		{"same line", []result.Edit{edit(6, 7, "xyz")}, map[pos]pos{{2, 1}: {2, 1}, {2, 2}: {2, 2}, {2, 3}: {2, 5}, {3, 3}: {3, 3}}},
		{"line split", []result.Edit{edit(7, 7, "\n")}, map[pos]pos{{2, 2}: {2, 2}, {2, 4}: {3, 2}, {3, 1}: {4, 1}}},
		{"several", []result.Edit{edit(0, 5, ""), edit(12, 12, "z"), edit(20, 25, "")}, map[pos]pos{
			{1, 0}: {1, 0}, {3, 4}: {2, 5}, {4, 1}: {3, 1}, {5, 0}: {3, 0},
		}},
		{"all", []result.Edit{edit(0, 25, "")}, map[pos]pos{{3, 0}: {1, 0}, {3, 3}: {1, 1}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for from, to := range tt.moved {
				file := fixerFile(t, src)
				rest, _ := fix(t, fixable(file, "a", 1, 1, tt.edits...), issue(file, from.line, from.col, "b"))
				assert.Equal(t, []result.Issue{issue(file, to.line, to.col, "b")}, rest, "%v", from)
			}
		})
	}
}

// Issues at bytes that no edit touches must still be at these bytes.
func TestFixer_Random(t *testing.T) {
	rnd := rand.New(rand.NewPCG(1, 2))
	log := logutils.NewStderrLog(&bytes.Buffer{}, false)

	for range 300 {
		var (
			src    strings.Builder
			issues []result.Issue
			marks  = "ABCDEFGH"
		)

		file := filepath.Join(t.TempDir(), "a.c")
		line, col := 1, 1

		for range 60 {
			c := ".;\n\r"[rnd.IntN(4)]
			if rnd.IntN(8) == 0 && marks != "" {
				c, marks = marks[0], marks[1:]
				i := issue(file, line, col, "mark")
				i.Text = string(c)
				issues = append(issues, i)
			} else if rnd.IntN(4) == 0 {
				end := src.Len() + rnd.IntN(2)
				issues = append(issues, fixable(file, "a", line, col, edit(src.Len(), end, []string{"", "+", "+\n", "\n+\n"}[rnd.IntN(4)])))
			}

			src.WriteByte(c)

			if col++; c == '\n' {
				line, col = line+1, 1
			}
		}

		require.NoError(t, os.WriteFile(file, []byte(src.String()), 0o600))

		rest, err := NewFixer(log).Process(issues)
		require.NoError(t, err)

		lines := strings.SplitAfter(content(t, file), "\n")

		for _, i := range rest {
			if i.FromLinter == "mark" {
				require.Equal(t, i.Text, lines[i.Pos.Line-1][i.Pos.Column-1:i.Pos.Column], "%q", src.String())
			}
		}
	}
}

func TestFixer_Many(t *testing.T) {
	const count = 50000

	file := fixerFile(t, strings.Repeat("a \n", count))

	var issues []result.Issue
	for i := range count {
		issues = append(issues, fixable(file, "a", i+1, 2, edit(3*i+1, 3*i+2, "")), issue(file, i+1, 1, "b"))
	}

	start := time.Now()
	rest, _ := fix(t, issues...)

	assert.Len(t, rest, count)
	assert.Equal(t, strings.Repeat("a\n", count), content(t, file))
	assert.Less(t, time.Since(start), 10*time.Second)
}
