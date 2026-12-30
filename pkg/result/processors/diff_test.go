package processors

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/gitdiff"
	"github.com/HardDie/cci-lint/pkg/result"
)

func TestDiff(t *testing.T) {
	dir := t.TempDir()
	file := func(name string) string {
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, []byte(name), 0o600))

		return path
	}
	edited, created, old := file("edited.c"), file("created.c"), file("old.c")

	changes := gitdiff.NewChanges(
		gitdiff.File{Path: edited, Lines: []gitdiff.Range{{First: 3, Last: 4}}},
		gitdiff.File{Path: created, Whole: true},
	)

	var (
		onLine    = issue(edited, 3, 1, "x")
		offLine   = issue(edited, 5, 1, "x")
		top       = issue(edited, 1, 1, "file-header")
		noLine    = issue(edited, 0, 0, "x")
		inNew     = issue(created, 1, 1, "file-header")
		newNoLine = issue(created, 0, 0, "x")
		inOld     = issue(old, 3, 1, "x")
		compile   = issue(old, 1, 0, "typecheck")
	)

	in := []result.Issue{onLine, offLine, top, noLine, inNew, newNoLine, inOld, compile}

	got, err := NewDiff(changes, false).Process(in)
	require.NoError(t, err)
	assert.Equal(t, []result.Issue{onLine, inNew, newNoLine, compile}, got)

	p := NewDiff(changes, true)
	assert.Equal(t, "diff", p.Name())

	got, err = p.Process(in)
	require.NoError(t, err)
	assert.Equal(t, []result.Issue{onLine, offLine, top, noLine, inNew, newNoLine, compile}, got)

	// An issue about several lines is on the first changed one.
	long := issue(edited, 1, 1, "layout")
	long.Fix = &result.Fix{}
	long.Lines = []result.LineRange{{First: 1, Last: 2}, {First: 4, Last: 9}}

	around := issue(edited, 1, 1, "layout")
	around.Lines = []result.LineRange{{First: 1, Last: 2}, {First: 5, Last: 9}}

	moved := long
	moved.Pos.Line, moved.Pos.Column, moved.Fix = 4, 0, nil

	got, err = NewDiff(changes, false).Process([]result.Issue{long, around})
	require.NoError(t, err)
	assert.Equal(t, []result.Issue{moved}, got)

	got, err = NewDiff(changes, true).Process([]result.Issue{long})
	require.NoError(t, err)
	assert.Equal(t, []result.Issue{long}, got)

	link := filepath.Join(dir, "link.c")
	if err := os.Symlink(edited, link); err != nil {
		t.Skip(err)
	}

	got, err = NewDiff(changes, false).Process([]result.Issue{issue(link, 4, 1, "x"), issue(link, 5, 1, "x")})
	require.NoError(t, err)
	assert.Equal(t, []result.Issue{issue(link, 4, 1, "x")}, got)
}
