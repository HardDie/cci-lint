package ccformatters

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/result"
)

const (
	// contextLines are the unchanged lines around a change in a diff.
	contextLines = 3
	// maxTable limits the table of the exact comparison. It fits two pieces of 1000 lines.
	maxTable = 1 << 20
)

// edit replaces the lines a[aLo:aHi] by b[bLo:bHi].
type edit struct{ aLo, aHi, bLo, bHi int }

// Hunk is a group of changed lines close to each other.
type Hunk struct {
	// Line is the first changed line, 1-based, in the old file.
	Line int
	// Lines are all changed lines of the old file. New text between two lines counts as the one after it.
	Lines []result.LineRange
	Fix   *result.Fix
}

// Hunks returns the change in parts that can be made one without the other.
//
// Text may move from one hunk to another, such as an include that is sorted, or the two braces
// around a long statement. Such hunks have the same fix, which changes all of them.
func (c *Change) Hunks() []Hunk {
	a, b := splitLines(c.Old), splitLines(c.New)

	offsets := make([]int, len(a)+1)
	for i, line := range a {
		offsets[i+1] = offsets[i] + len(line)
	}

	var (
		res []Hunk
		// linked is the fix of the hunks whose texts differ, until the differences add up to nothing.
		linked *result.Fix
		sum    textCount
	)

	for _, hunk := range hunks(diffLines(a, b)) {
		var count textCount

		fix := &result.Fix{}

		for _, e := range hunk {
			count.add(a[e.aLo:e.aHi], -1)
			count.add(b[e.bLo:e.bHi], 1)

			fix.Edits = append(fix.Edits, result.Edit{
				Filename: c.File, Start: offsets[e.aLo], End: offsets[e.aHi], NewText: strings.Join(b[e.bLo:e.bHi], ""),
			})
		}

		if count != (textCount{}) {
			if linked == nil {
				linked = &result.Fix{}
			}

			linked.Edits = append(linked.Edits, fix.Edits...)
			fix = linked

			for i := range sum {
				sum[i] += count[i]
			}

			if sum == (textCount{}) {
				linked = nil
			}
		}

		// Lines added at the end have no old line.
		var changed []result.LineRange

		for _, e := range hunk {
			first := max(1, min(e.aLo+1, len(a)))
			changed = append(changed, result.LineRange{First: first, Last: max(first, e.aHi)})
		}

		res = append(res, Hunk{Line: changed[0].First, Lines: changed, Fix: fix})
	}

	return res
}

// textCount has the number of each byte. Left out is what a formatter adds or removes without
// moving code: white space, the marks of comments, and brackets in pairs.
type textCount [256]int

func (t *textCount) add(lines []string, n int) {
	for _, line := range lines {
		for i := range len(line) {
			switch c := line[i]; c {
			case ' ', '\t', '\r', '\n', '\f', '\v', '/', '*':
			case '}':
				t['{'] -= n
			case ')':
				t['('] -= n
			default:
				t[c] += n
			}
		}
	}
}

// Unified returns the change as a unified diff that "patch -p1" and "git apply" accept.
// The name is a path with "/" separators.
func (c *Change) Unified(name string) []byte {
	a, b := splitLines(c.Old), splitLines(c.New)

	tab := ""
	if strings.ContainsAny(name, " \t") {
		tab = "\t" // the end of the name, as in git
	}

	var buf bytes.Buffer

	fmt.Fprintf(&buf, "--- a/%s%s\n+++ b/%s%s\n", name, tab, name, tab)

	for _, hunk := range hunks(diffLines(a, b)) {
		first, last := hunk[0], hunk[len(hunk)-1]
		before := min(contextLines, first.aLo)
		after := min(contextLines, len(a)-last.aHi)

		fmt.Fprintf(&buf, "@@ -%s +%s @@\n",
			hunkRange(first.aLo-before, last.aHi+after), hunkRange(first.bLo-before, last.bHi+after))

		pos := first.aLo - before

		for _, e := range hunk {
			writeLines(&buf, ' ', a[pos:e.aLo])
			writeLines(&buf, '-', a[e.aLo:e.aHi])
			writeLines(&buf, '+', b[e.bLo:e.bHi])
			pos = e.aHi
		}

		writeLines(&buf, ' ', a[pos:pos+after])
	}

	return buf.Bytes()
}

func hunkRange(lo, hi int) string {
	switch hi - lo {
	case 0:
		return fmt.Sprintf("%d,0", lo) // the line before
	case 1:
		return fmt.Sprintf("%d", lo+1)
	default:
		return fmt.Sprintf("%d,%d", lo+1, hi-lo)
	}
}

func writeLines(buf *bytes.Buffer, mark byte, lines []string) {
	for _, line := range lines {
		buf.WriteByte(mark)
		buf.WriteString(line)

		if !strings.HasSuffix(line, "\n") {
			buf.WriteString("\n\\ No newline at end of file\n")
		}
	}
}

// splitLines keeps the line ends, so that a change of them is a change of the line.
func splitLines(data []byte) []string {
	return slices.Collect(strings.Lines(string(data)))
}

// hunks groups the edits whose context lines touch.
func hunks(edits []edit) [][]edit {
	var res [][]edit

	for i, e := range edits {
		if i == 0 || e.aLo-edits[i-1].aHi > 2*contextLines {
			res = append(res, nil)
		}

		res[len(res)-1] = append(res[len(res)-1], e)
	}

	return res
}

// differ collects edits from the equal parts, which must come in order.
type differ struct {
	a, b  []string
	i, j  int // the end of the last equal part
	edits []edit
}

func (d *differ) equal(i, j, n int) {
	if i > d.i || j > d.j {
		d.edits = append(d.edits, edit{d.i, i, d.j, j})
	}

	d.i, d.j = i+n, j+n
}

// diffLines returns the edits that turn a into b, in order.
//
// Lines that are unique in both files split the files into small pieces, which are compared
// exactly. A piece that is too large for that counts as changed as a whole, so the time is
// bounded, and the result is right but may be longer than needed.
func diffLines(a, b []string) []edit {
	d := &differ{a: a, b: b}
	i, j := 0, 0

	for _, p := range anchors(a, b) {
		if p[0] < i || p[1] < j {
			continue // a part of the last equal run
		}

		d.piece(i, p[0], j, p[1])

		n := 0
		for p[0]+n < len(a) && p[1]+n < len(b) && a[p[0]+n] == b[p[1]+n] {
			n++
		}

		d.equal(p[0], p[1], n)
		i, j = p[0]+n, p[1]+n
	}

	d.piece(i, len(a), j, len(b))
	d.equal(len(a), len(b), 0)

	return d.edits
}

// piece compares a[i:iEnd] with b[j:jEnd].
func (d *differ) piece(i, iEnd, j, jEnd int) {
	for ; i < iEnd && j < jEnd && d.a[i] == d.b[j]; i, j = i+1, j+1 {
		d.equal(i, j, 1)
	}

	suffix := 0
	for ; i < iEnd && j < jEnd && d.a[iEnd-1] == d.b[jEnd-1]; iEnd, jEnd = iEnd-1, jEnd-1 {
		suffix++
	}

	if n, m := iEnd-i, jEnd-j; n > 0 && m > 0 && n <= maxTable/m {
		d.exact(i, iEnd, j, jEnd)
	}

	if suffix > 0 {
		d.equal(iEnd, jEnd, suffix)
	}
}

// exact finds the longest common subsequence.
func (d *differ) exact(i, iEnd, j, jEnd int) {
	n, m := iEnd-i, jEnd-j
	row := m + 1
	common := make([]int32, (n+1)*row) // [x*row+y]: the length for a[i+x:iEnd] and b[j+y:jEnd]

	for x := n - 1; x >= 0; x-- {
		for y := m - 1; y >= 0; y-- {
			if d.a[i+x] == d.b[j+y] {
				common[x*row+y] = common[(x+1)*row+y+1] + 1
			} else {
				common[x*row+y] = max(common[(x+1)*row+y], common[x*row+y+1])
			}
		}
	}

	for x, y := 0, 0; x < n && y < m; {
		switch {
		case d.a[i+x] == d.b[j+y]:
			d.equal(i+x, j+y, 1)
			x, y = x+1, y+1
		case common[(x+1)*row+y] >= common[x*row+y+1]:
			x++
		default:
			y++
		}
	}
}

// anchors returns the longest series of {index in a, index in b} of lines that are unique in
// both, rising in both (patience diff).
func anchors(a, b []string) [][2]int {
	type seen struct{ inA, inB, posB int }

	lines := make(map[string]*seen, len(a))

	for _, s := range a {
		if lines[s] == nil {
			lines[s] = &seen{}
		}

		lines[s].inA++
	}

	for j, s := range b {
		if l := lines[s]; l != nil {
			l.inB++
			l.posB = j
		}
	}

	var pairs [][2]int

	for i, s := range a {
		if l := lines[s]; l.inA == 1 && l.inB == 1 {
			pairs = append(pairs, [2]int{i, l.posB})
		}
	}

	// tails[k] is the pair with the smallest end of a series of k+1 pairs.
	var (
		tails []int
		prev  = make([]int, len(pairs))
	)

	for p, pair := range pairs {
		k, _ := slices.BinarySearchFunc(tails, pair[1], func(t, posB int) int { return pairs[t][1] - posB })

		prev[p] = -1
		if k > 0 {
			prev[p] = tails[k-1]
		}

		if k == len(tails) {
			tails = append(tails, p)
		} else {
			tails[k] = p
		}
	}

	res := make([][2]int, len(tails))
	if len(tails) == 0 {
		return res
	}

	for k, p := len(tails)-1, tails[len(tails)-1]; k >= 0; k, p = k-1, prev[p] {
		res[k] = pairs[p]
	}

	return res
}
