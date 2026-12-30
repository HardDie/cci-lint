package ccformatters

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/result"
)

var hunkHeader = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@\n$`)

func number(t *testing.T, s string) int {
	t.Helper()

	if s == "" {
		return 1
	}

	n, err := strconv.Atoi(s)
	require.NoError(t, err)

	return n
}

// patch applies a unified diff and checks all that it says about the old file.
func patch(t *testing.T, old, diff string) string {
	t.Helper()

	const noEOL = "\\ No newline at end of file\n"

	var (
		src  = splitLines([]byte(old))
		in   = splitLines([]byte(diff))
		out  []string
		pos  int
		text = func(k int) string {
			if k+1 < len(in) && in[k+1] == noEOL {
				return strings.TrimSuffix(in[k][1:], "\n")
			}

			return in[k][1:]
		}
	)

	require.True(t, strings.HasPrefix(in[0], "--- ") && strings.HasPrefix(in[1], "+++ "))

	for k := 2; k < len(in); {
		m := hunkHeader.FindStringSubmatch(in[k])
		require.NotNil(t, m, in[k])

		aLo, aLen, bLo, bLen := number(t, m[1]), number(t, m[2]), number(t, m[3]), number(t, m[4])
		if aLen > 0 {
			aLo--
		}

		if bLen > 0 {
			bLo--
		}

		require.GreaterOrEqual(t, aLo, pos)
		out = append(out, src[pos:aLo]...)
		pos = aLo
		require.Len(t, out, bLo)

		for k++; k < len(in) && in[k][0] != '@'; k++ {
			switch in[k][0] {
			case ' ', '-':
				require.Equal(t, src[pos], text(k))

				if in[k][0] == ' ' {
					out = append(out, src[pos])
				}

				pos++
			case '+':
				out = append(out, text(k))
			default:
				require.Equal(t, noEOL, in[k])
			}
		}

		require.Equal(t, aLo+aLen, pos)
		require.Len(t, out, bLo+bLen)
	}

	return strings.Join(append(out, src[pos:]...), "")
}

func lines(c *Change) []int {
	var res []int
	for _, h := range c.Hunks() {
		res = append(res, h.Line)
	}

	return res
}

// checkFixes makes all fixes, each once.
func checkFixes(t *testing.T, c *Change) {
	t.Helper()

	var (
		out  strings.Builder
		pos  int
		done = map[*result.Fix]bool{}
	)

	for _, h := range c.Hunks() {
		done[h.Fix] = true
	}

	var edits []result.Edit
	for fix := range done {
		edits = append(edits, fix.Edits...)
	}

	slices.SortFunc(edits, func(a, b result.Edit) int { return a.Start - b.Start })

	for _, e := range edits {
		require.Equal(t, c.File, e.Filename)
		require.GreaterOrEqual(t, e.Start, pos)
		out.Write(c.Old[pos:e.Start])
		out.WriteString(e.NewText)
		pos = e.End
	}

	out.Write(c.Old[pos:])
	require.Equal(t, string(c.New), out.String())
}

func TestHunks_Linked(t *testing.T) {
	const same = "1\n2\n3\n4\n5\n6\n7\n8\n"

	tests := []struct {
		name, a, b string
		want       []int // the hunks with the same number have the same fix
	}{
		{"white space", "a  b\n" + same + "c  d\n", "a b\n" + same + "c\nd\n", []int{0, 1}},
		{"moved include", same + "#include <a.h>\n", "#include <a.h>\n" + same, []int{0, 0}},
		{"order in one hunk", "b\na\n" + same + "x  y\n", "a\nb\n" + same + "x y\n", []int{0, 1}},
		{"braces around others", "if (x)\n" + same + "y\n" + same + "z  z\n" + same + "if (a) b;\n",
			"if (x) {\n" + same + "}\ny\n" + same + "z z\n" + same + "if (a) { b; }\n", []int{0, 0, 2, 3}},
		{"comment", "// a b\n" + same + "x  y\n", "// a\n// b\n" + same + "x y\n", []int{0, 1}},
		{"never even", "a\n" + same + "b\n" + same, "a;\n" + same + "b;\n" + same, []int{0, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Change{File: "a.c", Old: []byte(tt.a), New: []byte(tt.b)}
			checkFixes(t, &c)

			hunks := c.Hunks()

			var got []int
			for _, h := range hunks {
				got = append(got, slices.IndexFunc(hunks, func(o Hunk) bool { return o.Fix == h.Fix }))
			}

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestUnified(t *testing.T) {
	c := Change{Old: []byte("1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12"), New: []byte("0\n1\n2\n3\n4\n5\n6\n7\n8\n9\n10\nx\n12\n")}
	assert.Equal(t, `--- a/dir/a b.c	
+++ b/dir/a b.c	
@@ -1,3 +1,4 @@
+0
 1
 2
 3
@@ -8,5 +9,5 @@
 8
 9
 10
-11
-12
\ No newline at end of file
+x
+12
`, string(c.Unified("dir/a b.c")))
	assert.Equal(t, []int{1, 11}, lines(&c))
}

func TestLines(t *testing.T) {
	tests := []struct {
		name, a, b string
		want       []int
	}{
		{"replaced", "a\nb\nc\n", "a\nx\nc\n", []int{2}},
		{"deleted", "a\nb\nc\n", "a\nc\n", []int{2}},
		{"added", "a\nc\n", "a\nb\nc\n", []int{2}},
		{"added at the end", "a\n", "a\nb\n", []int{1}},
		{"line end", "a\nb", "a\nb\n", []int{2}},
		{"CRLF", "a\r\nb\n", "a\r\nb\r\n", []int{2}},
		{"into empty", "", "a\n", []int{1}},
		{"touching contexts", "a\n1\n2\n3\n4\n5\n6\nb\n", "x\n1\n2\n3\n4\n5\n6\ny\n", []int{1}},
		{"separate contexts", "a\n1\n2\n3\n4\n5\n6\n7\nb\n", "x\n1\n2\n3\n4\n5\n6\n7\ny\n", []int{1, 9}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Change{Old: []byte(tt.a), New: []byte(tt.b)}
			assert.Equal(t, tt.want, lines(&c))
			assert.Equal(t, tt.b, patch(t, tt.a, string(c.Unified("a.c"))))
			checkFixes(t, &c)
		})
	}
}

// Few different lines give many repeated ones; many give anchors.
func TestUnified_Random(t *testing.T) {
	rnd := rand.New(rand.NewPCG(1, 2))

	for i := range 3000 {
		words := []int{2, 5, 40, 1000}[i%4]
		random := func() string { return strconv.Itoa(rnd.IntN(words)) + "\n" }

		var a, b strings.Builder

		for range rnd.IntN(60) {
			line := random()

			switch rnd.IntN(8) {
			case 0:
				a.WriteString(line)
			case 1:
				b.WriteString(line)
			case 2:
				a.WriteString(line)
				b.WriteString(random())
			default:
				a.WriteString(line)
				b.WriteString(line)
			}
		}

		c := Change{Old: []byte(a.String()), New: []byte(b.String())}
		if i%3 == 0 {
			c.New = []byte(strings.TrimSuffix(b.String(), "\n"))
		}

		if i%5 == 0 {
			c.Old = []byte(strings.TrimSuffix(a.String(), "\n"))
		}

		require.Equal(t, string(c.New), patch(t, string(c.Old), string(c.Unified("a.c"))))
		checkFixes(t, &c)
	}
}

// Without anchors the comparison is exact: no more lines change than needed.
func TestDiffLines_Minimal(t *testing.T) {
	a := strings.Split("abcabba", "")
	b := strings.Split("cbabac", "")

	changed := 0
	for _, e := range diffLines(a, b) {
		changed += e.aHi - e.aLo + e.bHi - e.bLo
	}

	assert.Equal(t, 5, changed)
	assert.Empty(t, diffLines(a, a))
	assert.Empty(t, diffLines(nil, nil))
}

func TestUnified_Large(t *testing.T) {
	const count = 20000

	var a, few, all, repeated strings.Builder

	for i := range count {
		fmt.Fprintf(&a, "  int v%d;\n", i)
		fmt.Fprintf(&all, "\tint v%d;\n", i)
		repeated.WriteString("}\n")

		if i%1000 == 7 {
			fmt.Fprintf(&few, "int v%d;\n", i)
		} else {
			fmt.Fprintf(&few, "  int v%d;\n", i)
		}
	}

	start := time.Now()

	c := Change{Old: []byte(a.String()), New: []byte(few.String())}
	assert.Len(t, lines(&c), count/1000)
	assert.Equal(t, few.String(), patch(t, a.String(), string(c.Unified("a.c"))))

	c.New = []byte(all.String())
	assert.Equal(t, []int{1}, lines(&c))
	assert.Equal(t, all.String(), patch(t, a.String(), string(c.Unified("a.c"))))

	c.New = []byte(repeated.String())
	assert.Equal(t, repeated.String(), patch(t, a.String(), string(c.Unified("a.c"))))

	assert.Less(t, time.Since(start), 10*time.Second)
}

func TestHunks_Lines(t *testing.T) {
	c := Change{Old: []byte("a\nb\n1\n2\n3\nc\n4\n"), New: []byte("x\ny\n1\n2\nnew\n3\nz\n4\nend\n")}

	hunks := c.Hunks()
	require.Len(t, hunks, 1)
	assert.Equal(t, []result.LineRange{{First: 1, Last: 2}, {First: 5, Last: 5}, {First: 6, Last: 6}, {First: 7, Last: 7}},
		hunks[0].Lines)
}
