package processors

import (
	"bytes"
	"cmp"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/HardDie/cci-lint/pkg/fsutils"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
)

// Fixer makes the changes that issues carry and drops the fixed issues.
//
// Of fixes that get in each other's way the first one in the list wins, so it must run after
// SortResults. The issues of the others stay, and the next run can fix them.
type Fixer struct {
	log     logutils.Log
	started time.Time
	changed []string
}

// NewFixer returns the processor. Create it before the linters read the files: it does not
// touch a file that was changed after that.
func NewFixer(log logutils.Log) *Fixer {
	return &Fixer{log: log, started: time.Now()}
}

func (*Fixer) Name() string { return "fixer" }

// Changed returns the files that Process has written.
func (f *Fixer) Changed() []string { return f.changed }

// Process never fails: a file that can't be changed keeps its issues.
func (f *Fixer) Process(issues []result.Issue) ([]result.Issue, error) {
	var (
		files  []string
		byFile = map[string][]int{}
		fixed  = make([]bool, len(issues))
	)

	for i := range issues {
		name := issues[i].Pos.Filename
		if byFile[name] == nil {
			files = append(files, name)
		}

		byFile[name] = append(byFile[name], i)
	}

	numIssues, numFiles, numSkipped := 0, 0, 0

	for _, name := range files {
		done, skipped, err := f.fixFile(name, issues, byFile[name])
		if err != nil {
			f.log.Warnf("can't fix %s: %v", name, err)
			continue
		}

		for _, i := range done {
			fixed[i] = true
		}

		numSkipped += skipped

		if len(done) > 0 {
			numIssues += len(done)
			numFiles++

			f.changed = append(f.changed, name)
		}
	}

	if numIssues > 0 {
		f.log.Infof("fixed %d issues in %d files", numIssues, numFiles)
	}

	if numSkipped > 0 {
		f.log.Infof("%d fixes were skipped because they overlap with others; run again to make them", numSkipped)
	}

	var res []result.Issue

	for i := range issues {
		if !fixed[i] {
			res = append(res, issues[i])
		}
	}

	return res, nil
}

// fixFile returns the indexes of the fixed issues and the number of fixes in the way of others.
func (f *Fixer) fixFile(name string, issues []result.Issue, indexes []int) (done []int, skipped int, err error) {
	fixable := slices.DeleteFunc(slices.Clone(indexes), func(i int) bool { return !hasOwnFix(&issues[i]) })
	if len(fixable) == 0 {
		return nil, 0, nil
	}

	src, err := f.read(name)
	if err != nil {
		return nil, 0, err
	}

	p := plan{src: src}

	for _, i := range fixable {
		edits := issues[i].Fix.Edits
		if slices.ContainsFunc(edits, func(e result.Edit) bool {
			return e.Start < 0 || e.End < e.Start || e.End > len(src)
		}) {
			return nil, 0, errors.New("a fix is outside of the file, it was changed in the meantime")
		}

		edits, ok := normalize(edits, src)
		if !ok {
			continue
		}

		if p.add(edits, issues[i].FromLinter) {
			done = append(done, i)
		} else {
			skipped++
		}
	}

	if len(done) == 0 {
		return nil, skipped, nil
	}

	text := p.apply()
	if err := fsutils.ReplaceFile(name, src, text); err != nil {
		return nil, 0, err
	}

	m := newMover(src, text, p.accepted)

	for _, i := range indexes {
		if _, ok := slices.BinarySearch(done, i); !ok {
			m.move(&issues[i].Pos)
			issues[i].Fix = nil // its offsets are of the old file
		}
	}

	return done, skipped, nil
}

// read returns the content if the file is still the one that was linted.
func (f *Fixer) read(name string) ([]byte, error) {
	fi, err := os.Stat(name)
	if err != nil {
		return nil, err
	}

	// The clocks of Go and of the file system may differ by a tick, up to 16 ms on Windows.
	const tick = 20 * time.Millisecond

	// A time in the future says nothing about this run.
	if t := fi.ModTime(); t.After(f.started.Add(tick)) && !t.After(time.Now()) {
		return nil, errors.New("the file was changed while it was linted")
	}

	return os.ReadFile(name)
}

// hasOwnFix reports whether the fix changes only the file of the issue. That one was linted.
// The rest of a fix over several files may be in files that no linter should touch.
func hasOwnFix(issue *result.Issue) bool {
	return issue.Fix != nil && len(issue.Fix.Edits) > 0 && filepath.IsAbs(issue.Pos.Filename) &&
		!slices.ContainsFunc(issue.Fix.Edits, func(e result.Edit) bool { return e.Filename != issue.Pos.Filename })
}

// normalize sorts the edits of one fix and joins insertions at the same place.
// It is false for edits that overlap or change nothing.
func normalize(edits []result.Edit, src []byte) ([]result.Edit, bool) {
	edits = slices.Clone(edits)
	slices.SortStableFunc(edits, compareEdits)

	var (
		res     []result.Edit
		changes bool
	)

	for _, e := range edits {
		changes = changes || string(src[e.Start:e.End]) != e.NewText

		if len(res) > 0 {
			last := &res[len(res)-1]

			if e.Start < last.End {
				return nil, false
			}

			if e.Start == e.End && last.Start == last.End && e.Start == last.Start {
				last.NewText += e.NewText
				continue
			}
		}

		res = append(res, e)
	}

	return res, changes
}

func compareEdits(a, b result.Edit) int {
	return cmp.Or(cmp.Compare(a.Start, b.Start), cmp.Compare(a.End, b.End))
}

// plannedEdit is an edit of an accepted fix.
type plannedEdit struct {
	result.Edit
	linter string
	fix    []result.Edit
	// newStart is the offset in the new file.
	newStart int
}

// plan collects the fixes of one file.
type plan struct {
	src []byte
	// accepted is sorted, and nothing in it overlaps.
	accepted []plannedEdit
}

// add takes a normalized fix as a whole, or returns false.
func (p *plan) add(edits []result.Edit, linter string) bool {
	var (
		free   []result.Edit
		inside int
	)

	for _, e := range edits {
		near := p.near(e)

		if i := slices.IndexFunc(near, func(a plannedEdit) bool { return a.Edit == e }); i >= 0 {
			if slices.Equal(near[i].fix, edits) {
				return true // two linters want the same
			}

			// Not for insertions: the closing braces of two nested blocks are both needed.
			if e.Start < e.End || isInclude(e.NewText) {
				continue
			}

			return false
		}

		if slices.ContainsFunc(near, func(a plannedEdit) bool { return isInside(e, a.Edit) }) {
			inside++
			continue
		}

		if slices.ContainsFunc(near, func(a plannedEdit) bool { return conflict(e, a.Edit, linter == a.linter) }) {
			return false
		}

		free = append(free, e)
	}

	if inside > 0 {
		// Nothing is left to do, or a half of the fix would be made.
		return inside == len(edits)
	}

	for _, e := range free {
		i, _ := slices.BinarySearchFunc(p.accepted, e, func(a plannedEdit, e result.Edit) int {
			return compareEdits(a.Edit, e)
		})
		p.accepted = slices.Insert(p.accepted, i, plannedEdit{Edit: e, linter: linter, fix: edits})
	}

	return true
}

// near returns the accepted edits that overlap with e or touch it.
func (p *plan) near(e result.Edit) []plannedEdit {
	lo := sort.Search(len(p.accepted), func(i int) bool { return p.accepted[i].End >= e.Start })
	hi := lo + sort.Search(len(p.accepted)-lo, func(i int) bool { return p.accepted[lo+i].Start > e.End })

	return p.accepted[lo:hi]
}

// isInside reports whether what e deletes is deleted by a.
func isInside(e, a result.Edit) bool {
	return e.NewText == "" && a.NewText == "" && e.Start < e.End && a.Start <= e.Start && e.End <= a.End
}

// conflict is for edits that at least touch. Touching ones are fine only for one linter that
// replaces neighbors, such as two lines: otherwise both may add or remove the same thing.
func conflict(e, a result.Edit, sameLinter bool) bool {
	overlap := e.Start < a.End && a.Start < e.End
	insertion := e.Start == e.End || a.Start == a.End

	return overlap || insertion || !sameLinter
}

// isInclude is for a line that several fixes need, but only once.
func isInclude(text string) bool {
	return strings.HasPrefix(strings.TrimSpace(text), "#include")
}

func (p *plan) apply() []byte {
	var (
		buf bytes.Buffer
		pos int
	)

	for i := range p.accepted {
		e := &p.accepted[i]
		buf.Write(p.src[pos:e.Start])
		e.newStart = buf.Len()
		buf.WriteString(e.NewText)
		pos = e.End
	}

	buf.Write(p.src[pos:])

	return buf.Bytes()
}

// mover turns positions in the old file into positions in the new one.
type mover struct {
	edits              []plannedEdit
	src                []byte
	oldLines, newLines []int // the offsets of the starts
}

func newMover(src, text []byte, edits []plannedEdit) *mover {
	return &mover{
		edits: edits, src: src, oldLines: lineStarts(src), newLines: lineStarts(text),
	}
}

func lineStarts(src []byte) []int {
	res := []int{0}

	for i, c := range src {
		// The end of the last line starts no new one.
		if c == '\n' && i+1 < len(src) {
			res = append(res, i+1)
		}
	}

	return res
}

func (m *mover) move(pos *result.Position) {
	if pos.Line <= 0 {
		return
	}

	if pos.Line > len(m.oldLines) {
		pos.Line = max(1, pos.Line+len(m.newLines)-len(m.oldLines))
		return
	}

	start, end := m.oldLines[pos.Line-1], len(m.src)
	if i := bytes.IndexByte(m.src[start:], '\n'); i >= 0 {
		end = start + i
	}

	old := min(start+max(pos.Column-1, 0), end)
	past := max(pos.Column-1, 0) - (old - start) // a column after the end of the line

	offset := m.offset(old)
	line := sort.SearchInts(m.newLines, offset+1) // the last one that starts at offset or before
	pos.Line = line

	if pos.Column > 0 {
		pos.Column = offset - m.newLines[line-1] + 1 + past
	}
}

func (m *mover) offset(old int) int {
	i := sort.Search(len(m.edits), func(i int) bool { return m.edits[i].Start > old }) - 1
	if i < 0 {
		return old
	}

	e := m.edits[i]
	if old < e.End {
		return e.newStart + min(old-e.Start, len(e.NewText))
	}

	return e.newStart + len(e.NewText) + old - e.End
}
