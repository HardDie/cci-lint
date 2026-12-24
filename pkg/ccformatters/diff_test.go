package ccformatters

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	assert.Equal(t, []int{1, 11}, c.Lines())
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
			assert.Equal(t, tt.want, c.Lines())
			assert.Equal(t, tt.b, patch(t, tt.a, string(c.Unified("a.c"))))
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
	const lines = 20000

	var a, few, all, repeated strings.Builder

	for i := range lines {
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
	assert.Len(t, c.Lines(), lines/1000)
	assert.Equal(t, few.String(), patch(t, a.String(), string(c.Unified("a.c"))))

	c.New = []byte(all.String())
	assert.Equal(t, []int{1}, c.Lines())
	assert.Equal(t, all.String(), patch(t, a.String(), string(c.Unified("a.c"))))

	c.New = []byte(repeated.String())
	assert.Equal(t, repeated.String(), patch(t, a.String(), string(c.Unified("a.c"))))

	assert.Less(t, time.Since(start), 10*time.Second)
}
