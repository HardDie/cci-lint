package gitdiff

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode"

	"github.com/HardDie/cci-lint/pkg/fsutils"
)

// OldEdit is a place in the working tree where old code was changed or removed.
type OldEdit struct {
	// Path is absolute. The file does not exist if Deleted is set.
	Path    string
	Deleted bool
	// Line is about where the code was, 1-based, in the file as it is now.
	Line int
	// RevName is the name of the file in the revision, relative to the repository, with slashes.
	RevName string
	// Lines are the old lines in the revision.
	Lines []Range
}

// OldCode returns the changes between the revision rev and the working tree that touch old code:
// lines of rev that were there already in the base of o. The mode of o must be FromRev or
// FromMergeBase. Rev has the finished work, and what came later should only have cleaned it up.
//
// Added lines are fine, and so are old lines that moved. Their indentation may change with the
// move, but not if they stay in place.
func OldCode(ctx context.Context, o Options, rev string) ([]OldEdit, error) {
	r := &repo{dir: o.Dir}
	if err := r.findRoot(ctx); err != nil {
		return nil, err
	}

	var (
		base string
		err  error
	)

	switch {
	case o.FromRev != "":
		base, err = r.commit(ctx, o.FromRev)
	case o.FromMergeBase != "":
		base, err = r.mergeBase(ctx, o.FromMergeBase)
	default:
		err = errors.New("old code needs a base revision")
	}

	if err != nil {
		return nil, err
	}

	if rev, err = r.commit(ctx, rev); err != nil {
		return nil, err
	}

	work, err := r.diff(ctx, "--find-renames", base, rev, "--")
	if err != nil {
		return nil, err
	}

	// The lines of the work, by the name of the file in rev.
	fresh := map[string]*File{}
	for _, d := range work {
		fresh[d.names()[0]] = &File{Whole: d.created || d.binary, Lines: d.lines()}
	}

	later, err := r.diff(ctx, "--find-renames", rev, "--")
	if err != nil {
		return nil, err
	}

	// Old code may also have moved to a file that git does not know yet.
	created, err := r.untrackedLines(ctx)
	if err != nil {
		return nil, err
	}

	var res []OldEdit

	changed := newMoves(later, created).changed()

	for i, d := range later {
		revName := strings.TrimPrefix(d.oldName, "a/")
		name := d.names()[0]

		if d.deleted {
			name = revName
		}

		for j, e := range d.edits {
			var lines []Range

			for k, bad := range changed[i][j] {
				line := e.old + k
				if f := fresh[revName]; !bad || f != nil && f.Has(line) {
					continue
				}

				if n := len(lines); n > 0 && lines[n-1].Last == line-1 {
					lines[n-1].Last = line
				} else {
					lines = append(lines, Range{line, line})
				}
			}

			if len(lines) == 0 {
				continue
			}

			at := e.new
			if e.newN == 0 {
				at-- // the line before: there may be none after
			}

			res = append(res, OldEdit{
				Path: r.path(name), Deleted: d.deleted, Line: max(1, at), RevName: revName, Lines: lines,
			})
		}
	}

	return res, nil
}

// untrackedLines returns the lines of each untracked source file.
func (r *repo) untrackedLines(ctx context.Context) ([][]string, error) {
	paths, err := r.untracked(ctx)
	if err != nil {
		return nil, err
	}

	var res [][]string

	for _, path := range paths {
		if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() || !fsutils.IsSource(path) {
			continue
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("can't read an untracked file: %w", err)
		}

		res = append(res, strings.Split(string(bytes.TrimSuffix(data, []byte("\n"))), "\n"))
	}

	return res, nil
}

// moves tells which removed lines are gone, and which are only at another place now.
type moves struct {
	diffs []*fileDiff
	// left counts the added lines, without white space around them, that no removed line has taken.
	left map[string]int
}

func newMoves(diffs []*fileDiff, created [][]string) *moves {
	m := &moves{diffs: diffs, left: map[string]int{}}

	for _, d := range diffs {
		for _, t := range d.texts {
			created = append(created, t.added)
		}
	}

	for _, lines := range created {
		for _, line := range lines {
			m.left[strings.TrimSpace(line)]++
		}
	}

	return m
}

type lineState int

const (
	lineGone lineState = iota
	lineReformatted
	lineMoved
)

// changed tells for each file, edit and removed line whether the line did not just move.
func (m *moves) changed() [][][]bool {
	states := make([][][]lineState, len(m.diffs))

	// What stays in its edit comes first: it must not look like a line from elsewhere.
	for i, d := range m.diffs {
		for _, t := range d.texts {
			states[i] = append(states[i], m.inPlace(t))
		}
	}

	res := make([][][]bool, len(m.diffs))

	for i, d := range m.diffs {
		for j, t := range d.texts {
			res[i] = append(res[i], m.elsewhere(t.removed, states[i][j]))
		}
	}

	return res
}

// inPlace finds the removed lines that the same edit adds again.
func (m *moves) inPlace(t editText) []lineState {
	states := make([]lineState, len(t.removed))
	exact, trimmed := map[string]int{}, map[string]int{}

	for _, line := range t.added {
		exact[line]++
		trimmed[strings.TrimSpace(line)]++
	}

	take := func(i int, state lineState) {
		key := strings.TrimSpace(t.removed[i])
		states[i] = state
		trimmed[key]--
		m.left[key]--
	}

	for i, line := range t.removed {
		if exact[line] > 0 {
			exact[line]--
			take(i, lineMoved)
		}
	}

	for i, line := range t.removed {
		if states[i] == lineGone && trimmed[strings.TrimSpace(line)] > 0 {
			take(i, lineReformatted)
		}
	}

	return states
}

// elsewhere finds the removed lines that other edits add, and returns which ones changed.
//
// Lines such as "}" are everywhere, so they prove nothing: they moved if code around them did.
func (m *moves) elsewhere(removed []string, states []lineState) []bool {
	moved := false

	for i, line := range removed {
		if key := strings.TrimSpace(line); states[i] == lineGone && hasCode(key) && m.left[key] > 0 {
			m.left[key]--
			states[i] = lineMoved
			moved = true
		}
	}

	res := make([]bool, len(removed))
	for i, line := range removed {
		res[i] = states[i] == lineReformatted || states[i] == lineGone && (hasCode(line) || !moved)
	}

	return res
}

func hasCode(line string) bool {
	return strings.ContainsFunc(line, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) })
}
