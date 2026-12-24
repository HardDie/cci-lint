package processors

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/result"
)

func issue(file string, line, col int, linter string) result.Issue {
	return result.Issue{FromLinter: linter, Text: "t", Pos: result.Position{Filename: file, Line: line, Column: col}}
}

func TestSortResults(t *testing.T) {
	in := []result.Issue{
		issue("b.c", 1, 1, "x"),
		issue("a.c", 2, 1, "x"),
		issue("a.c", 1, 5, "x"),
		issue("a.c", 1, 1, "z"),
		issue("a.c", 1, 1, "y"),
	}

	got, err := NewSortResults().Process(in)
	require.NoError(t, err)

	assert.Equal(t, []result.Issue{
		issue("a.c", 1, 1, "y"),
		issue("a.c", 1, 1, "z"),
		issue("a.c", 1, 5, "x"),
		issue("a.c", 2, 1, "x"),
		issue("b.c", 1, 1, "x"),
	}, got)
}

func TestPathPrettifier(t *testing.T) {
	base := t.TempDir()
	inside := filepath.Join(base, "src", "a.c")
	outside := filepath.Join(filepath.Dir(base), "other.c")

	got, err := NewPathPrettifier(base).Process([]result.Issue{
		issue(inside, 1, 1, "x"),
		issue(outside, 1, 1, "x"),
		issue("already/rel.c", 1, 1, "x"),
	})
	require.NoError(t, err)

	assert.Equal(t, filepath.Join("src", "a.c"), got[0].Pos.Filename)
	assert.Equal(t, outside, got[1].Pos.Filename)
	assert.Equal(t, "already/rel.c", got[2].Pos.Filename)
}

type failing struct{}

func (failing) Name() string { return "failing" }
func (failing) Process([]result.Issue) ([]result.Issue, error) {
	return nil, errors.New("boom")
}

func TestRun(t *testing.T) {
	got, err := Run([]result.Issue{issue("b.c", 1, 1, "x"), issue("a.c", 1, 1, "x")}, NewSortResults())
	require.NoError(t, err)
	assert.Equal(t, "a.c", got[0].Pos.Filename)

	_, err = Run(nil, NewSortResults(), failing{})
	require.EqualError(t, err, "boom")
}

func TestUniqTypecheck(t *testing.T) {
	got, err := NewUniqTypecheck("typecheck").Process([]result.Issue{
		issue("a.c", 1, 1, "typecheck"), issue("a.c", 1, 1, "typecheck"), issue("a.c", 1, 2, "typecheck"),
		issue("a.c", 3, 1, "x"), issue("a.c", 3, 1, "x"),
	})
	require.NoError(t, err)
	assert.Equal(t, []result.Issue{
		issue("a.c", 1, 1, "typecheck"), issue("a.c", 1, 2, "typecheck"),
		issue("a.c", 3, 1, "x"), issue("a.c", 3, 1, "x"),
	}, got)
}
