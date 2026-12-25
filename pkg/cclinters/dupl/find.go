package dupl

import (
	"cmp"
	"context"
	"math/bits"
	"slices"
	"sort"
)

// duplicate is a run of statements that is somewhere else too.
type duplicate struct {
	start, length int
	// other is the start of another copy: the first one, or the second one for the first.
	other int
	// copies counts all of them, this one included.
	copies int
}

// corpus has the statements of all files in a row. Behind each file stands one that is equal to
// no other, so that no duplicate goes past the end of a file.
type corpus struct {
	statements []statement
	fileStarts []int
	// ids are equal for equal statements.
	ids []uint32
	// weights[i] is the weight, and sums[i] a hash, of the statements before i.
	weights []int64
	sums    []uint64
	powers  []uint64
}

func newCorpus(files [][]statement) *corpus {
	n := len(files)
	for _, f := range files {
		n += len(f)
	}

	c := &corpus{
		statements: make([]statement, 0, n),
		fileStarts: make([]int, len(files)),
		ids:        make([]uint32, 0, n),
		weights:    make([]int64, n+1),
		sums:       make([]uint64, n+1),
		powers:     make([]uint64, n+1),
	}

	known := map[digest]uint32{}
	next := uint32(1)

	for i, f := range files {
		c.fileStarts[i] = len(c.statements)
		files[i] = nil // it is big

		for _, s := range f {
			id, ok := known[s.digest]
			if !ok {
				id = next
				next++
				known[s.digest] = id
			}

			if s.partner != none {
				s.partner += int32(c.fileStarts[i])
			}

			c.ids = append(c.ids, id)
			c.statements = append(c.statements, s)
		}

		c.ids = append(c.ids, next)
		c.statements = append(c.statements, statement{partner: none})
		next++
	}

	c.powers[0] = 1

	for i, id := range c.ids {
		c.weights[i+1] = c.weights[i] + int64(c.statements[i].weight)
		c.sums[i+1] = add(mul(c.sums[i], base), uint64(id))
		c.powers[i+1] = mul(c.powers[i], base)
	}

	return c
}

// Hashes are polynomials modulo the prime 2^61-1.
const (
	prime = 1<<61 - 1
	base  = 0x0b4f_6c1d_93e5_a827
)

func add(a, b uint64) uint64 {
	if a += b; a >= prime {
		a -= prime
	}

	return a
}

func mul(a, b uint64) uint64 {
	hi, lo := bits.Mul64(a, b)
	return add(lo&prime, hi<<3|lo>>61)
}

// hash returns the hash of the ids in [start, end).
func (c *corpus) hash(start, end int) uint64 {
	return add(c.sums[end], prime-mul(c.sums[start], c.powers[end-start]))
}

// common returns how many statements are equal from a and from b on.
func (c *corpus) common(a, b int) int {
	const direct = 16 // most pairs differ soon

	longest := len(c.ids) - max(a, b)

	for i := range min(direct, longest) {
		if c.ids[a+i] != c.ids[b+i] {
			return i
		}
	}

	if longest <= direct {
		return longest
	}

	return direct + sort.Search(longest-direct, func(n int) bool {
		n += direct + 1
		return c.hash(a, a+n) != c.hash(b, b+n)
	})
}

// window is the shortest run from a statement on that is heavy enough.
type window struct {
	hash   uint64
	start  int32
	length int32
}

func (w window) sameText(other window) bool { return w.hash == other.hash && w.length == other.length }

// windows returns the windows that occur more than once, equal ones together.
func (c *corpus) windows(threshold int) []window {
	var (
		all []window
		end int
	)

	for start := range c.ids {
		if c.statements[start].weight == 0 {
			continue
		}

		for end < len(c.ids) && c.weights[end]-c.weights[start] < int64(threshold) {
			end++
		}

		if c.weights[end]-c.weights[start] < int64(threshold) {
			break
		}

		all = append(all, window{hash: c.hash(start, end), start: int32(start), length: int32(end - start)})
	}

	slices.SortFunc(all, func(a, b window) int {
		return cmp.Or(cmp.Compare(a.hash, b.hash), cmp.Compare(a.length, b.length), cmp.Compare(a.start, b.start))
	})

	res := all[:0]

	eachGroup(all, func(group []window) {
		first := len(res)

		for i, w := range group {
			// A text that overlaps with itself is a small piece again and again, as in an unrolled
			// loop. Without this, every piece would be a duplicate of its neighbors.
			if i > 0 && w.start-group[i-1].start < w.length ||
				i+1 < len(group) && group[i+1].start-w.start < w.length {
				continue
			}

			res = append(res, w) // never ahead of what is read
		}

		if len(res)-first == 1 {
			res = res[:first]
		}
	})

	return res
}

// eachGroup calls fn for each run of equal windows. fn may write to the windows it was given
// and to the ones before.
func eachGroup(windows []window, fn func(group []window)) {
	for start := 0; start < len(windows); {
		end := start + 1
		for end < len(windows) && windows[end].sameText(windows[start]) {
			end++
		}

		fn(windows[start:end])
		start = end
	}
}

// finder looks for the longest duplicates.
type finder struct {
	*corpus
	threshold int
	// sorted has the starts of the windows in the order of the text after them (a suffix array),
	// so the best match of one is next to it. rank is the reverse, or none.
	sorted []int32
	rank   []int32
	groups map[groupKey]group
}

// groupKey is the text of a duplicate: hash and length.
type groupKey struct {
	hash   uint64
	length int
}

// group is about all copies of a text.
type group struct {
	copies        int
	first, second int
}

// duplicates returns the duplicates by their position. They do not overlap.
func (c *corpus) duplicates(ctx context.Context, threshold int) ([]duplicate, error) {
	f := &finder{corpus: c, threshold: threshold, rank: make([]int32, len(c.ids)), groups: map[groupKey]group{}}
	for i := range f.rank {
		f.rank[i] = none
	}

	eachGroup(c.windows(threshold), func(group []window) {
		if ctx.Err() != nil {
			return
		}

		slices.SortFunc(group, func(a, b window) int { return c.compare(int(a.start), int(b.start)) })

		for _, w := range group {
			f.rank[w.start] = int32(len(f.sorted))
			f.sorted = append(f.sorted, w.start)
		}
	})

	var (
		res     []duplicate
		scanned int // up to here, no part of a match was good enough
	)

	for start := 0; start < len(c.ids); start++ {
		if f.rank[start] == none {
			continue
		}

		if err := ctx.Err(); err != nil {
			return nil, err
		}

		match, length := f.longest(start)
		if start+length <= scanned {
			continue
		}

		from, to := f.trim(start, start+length)
		if from == to {
			scanned = start + length
			continue
		}

		res = append(res, f.duplicate(from, to-from, match+from-start))
		start = to - 1
	}

	return res, ctx.Err()
}

func (c *corpus) compare(a, b int) int {
	if a == b {
		return 0
	}

	n := c.common(a, b)

	return cmp.Compare(c.ids[a+n], c.ids[b+n]) // not past the end: the last id is unique
}

// longest returns the start and the length of the longest text that is equal to the one at start.
func (f *finder) longest(start int) (match, length int) {
	const most = 8 // more than one, because a match that overlaps with start is cut

	period := len(f.ids) // the text at start repeats itself so soon

	for _, step := range []int{-1, 1} {
		at := int(f.rank[start])

		for range most {
			at += step
			if at < 0 || at >= len(f.sorted) {
				break
			}

			other := int(f.sorted[at])

			n := f.common(start, other)
			if n <= length || !f.heavy(start, start+n) {
				break // it only gets shorter from here
			}

			if distance := max(other-start, start-other); distance < n {
				n = distance
				period = min(period, distance)
			}

			if n > length && f.heavy(start, start+n) {
				match, length = other, n
			}
		}
	}

	// Copies one after another are duplicates one by one, not in pairs.
	return match, min(length, period)
}

func (c *corpus) weight(start, end int) int { return int(c.weights[end] - c.weights[start]) }

func (f *finder) heavy(start, end int) bool { return f.weight(start, end) >= f.threshold }

// trim returns the first part of [start, end) that is heavy enough and has only whole blocks:
// not the end of a function with the start of the next one. If there is none, the part is empty.
func (f *finder) trim(start, end int) (from, to int) {
	from = start

	for i := start; i < end; i++ {
		s := &f.statements[i]

		if i == from && (s.continues || s.weight == 0) {
			if s.brace == opens && int(s.partner) > i && int(s.partner) < end {
				i = int(s.partner) // the block of an "else"
			}

			from = i + 1

			continue
		}

		switch {
		case s.brace == noBrace:
		case s.brace == opens && int(s.partner) > i && int(s.partner) < end:
			i = int(s.partner)
		default:
			if f.heavy(from, i) {
				return from, f.withoutTail(from, i)
			}

			from = i + 1
		}
	}

	if from < end && f.heavy(from, end) {
		return from, f.withoutTail(from, end)
	}

	return start, start
}

// withoutTail returns the end without the declarations after the last function.
func (f *finder) withoutTail(start, end int) int {
	for end > start+1 && f.statements[end-1].weight == 0 {
		end--
	}

	return end
}

// duplicate describes the text at start, which is also at match.
func (f *finder) duplicate(start, length, match int) duplicate {
	g := f.group(start, length)
	d := duplicate{start: start, length: length, other: match, copies: max(2, g.copies)}

	for _, other := range []int{g.first, g.second} {
		if g.copies > 1 && max(other-start, start-other) >= length {
			d.other = other
			break
		}
	}

	return d
}

// group finds all copies of a text, once for each text.
func (f *finder) group(start, length int) group {
	key := groupKey{hash: f.hash(start, start+length), length: length}
	if g, ok := f.groups[key]; ok {
		return g
	}

	var g group

	if at := int(f.rank[start]); at != none {
		low, high := at, at+1
		for low > 0 && f.equal(start, int(f.sorted[low-1]), length) {
			low--
		}

		for high < len(f.sorted) && f.equal(start, int(f.sorted[high]), length) {
			high++
		}

		end := none // of the last copy

		for _, copied := range slices.Sorted(slices.Values(f.sorted[low:high])) {
			if int(copied) < end {
				continue
			}

			switch g.copies {
			case 0:
				g.first = int(copied)
			case 1:
				g.second = int(copied)
			}

			g.copies++
			end = int(copied) + length
		}
	}

	f.groups[key] = g

	return g
}

func (c *corpus) equal(a, b, length int) bool {
	return max(a, b)+length <= len(c.ids) && c.hash(a, a+length) == c.hash(b, b+length)
}
