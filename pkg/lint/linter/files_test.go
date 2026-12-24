package linter

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/result"
)

func TestContext_MainFiles(t *testing.T) {
	assert.Equal(t, []string{"a.c", "c.cpp"}, (&Context{Files: []string{"a.c", "b.h", "c.cpp"}}).MainFiles())
	assert.Equal(t, []string{"a.h", "b.hpp"}, (&Context{Files: []string{"a.h", "b.hpp"}}).MainFiles())
}

func TestContext_Reportable(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.h")
	require.NoError(t, os.WriteFile(file, nil, 0o600))

	issue := func(name string, line int) result.Issue {
		return result.Issue{Text: "x", Pos: result.Position{Filename: name, Line: line}}
	}

	lc := &Context{Files: []string{file}}
	in := []result.Issue{
		issue(file, 1), issue(dir+"/./a.h", 1), issue(file, 2),
		issue(filepath.Join(dir, "other.h"), 1), issue("", 0),
	}

	assert.Equal(t, []result.Issue{issue(file, 1), issue(file, 2)}, lc.Reportable(in))
}

func TestContext_ReportableLinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links need privileges")
	}

	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "real"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "real", "a.c"), nil, 0o600))
	require.NoError(t, os.Symlink("real", filepath.Join(dir, "link")))

	viaLink, viaReal := filepath.Join(dir, "link", "a.c"), filepath.Join(dir, "real", "a.c")

	for _, p := range [][2]string{{viaLink, viaReal}, {viaReal, viaLink}} {
		got := (&Context{Files: []string{p[0]}}).Reportable([]result.Issue{{Pos: result.Position{Filename: p[1]}}})
		require.Len(t, got, 1)
		assert.Equal(t, p[0], got[0].Pos.Filename)
	}
}

func TestContext_HiddenErrors(t *testing.T) {
	dir := t.TempDir()
	in := func(name string) string { return filepath.Join(dir, name) }
	issue := func(name string, line int) result.Issue {
		return result.Issue{FromLinter: Typecheck, Text: "boom", Pos: result.Position{Filename: name, Line: line, Column: 3}}
	}

	outside := filepath.Join(t.TempDir(), "sys.h")
	lc := &Context{Files: []string{in("a.c"), in("b.c"), in("c.c"), in("d.c")}, BaseDir: dir}

	assert.Empty(t, lc.HiddenErrors(nil))
	assert.Equal(t, []result.Issue{
		{FromLinter: Typecheck, Text: "error in lib/x.h:7: boom", Pos: result.Position{Filename: in("a.c"), Line: 1}},
		{FromLinter: Typecheck, Text: "error in " + filepath.ToSlash(outside) + ":1: boom", Pos: result.Position{Filename: in("d.c"), Line: 1}},
	}, lc.HiddenErrors(map[string][]result.Issue{
		in("a.c"): {issue(in("lib/x.h"), 7), issue(in("lib/x.h"), 9)},
		in("b.c"): {issue(in("lib/x.h"), 7), issue(in("b.c"), 2)},
		in("c.c"): nil,
		in("d.c"): {issue(outside, 1)},
	}))
}

func TestContext_Mains(t *testing.T) {
	dir := t.TempDir()
	header, source := filepath.Join(dir, "a.h"), filepath.Join(dir, "a.c")
	lc := &Context{Files: []string{header}, Mains: []string{source}, BaseDir: dir}

	assert.Equal(t, []string{source}, lc.MainFiles())

	at := func(linter, file string) result.Issue {
		return result.Issue{FromLinter: linter, Text: "x", Pos: result.Position{Filename: file, Line: 1}}
	}

	assert.Equal(t, []result.Issue{at("x", header), at(Typecheck, source)}, lc.Reportable([]result.Issue{
		at("x", header), at("x", source), at(Typecheck, source), at(Typecheck, filepath.Join(dir, "sys.h")),
	}))

	hidden := lc.HiddenErrors(map[string][]result.Issue{source: {at(Typecheck, filepath.Join(dir, "sys.h"))}})
	assert.Len(t, lc.Reportable(hidden), 1)
}
