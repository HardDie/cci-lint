package commands

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccflags"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/gitdiff"
	"github.com/HardDie/cci-lint/pkg/logutils"
)

// diffTree writes files below a new directory and returns it with their sorted paths.
func diffTree(t testing.TB, files map[string]string) (dir string, paths []string) {
	t.Helper()

	dir = t.TempDir()

	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))

		paths = append(paths, path)
	}

	slices.Sort(paths)

	return dir, paths
}

func diffResolver(t testing.TB, dir string, db *compdb.Database, include ...string) *ccflags.Resolver {
	t.Helper()

	fallback, err := ccflags.NewFallback(config.Fallback{FallbackFlags: config.FallbackFlags{IncludeDirs: include}},
		dir, ccsyntax.Languages{Base: dir, Header: ccsyntax.C})
	require.NoError(t, err)

	return ccflags.NewResolver(db, fallback)
}

func diffChanges(dir string, names ...string) *gitdiff.Changes {
	var files []gitdiff.File
	for _, n := range names {
		files = append(files, gitdiff.File{Path: filepath.Join(dir, filepath.FromSlash(n)), Whole: true})
	}

	return gitdiff.NewChanges(files...)
}

func TestSelectChanged(t *testing.T) {
	dir, files := diffTree(t, map[string]string{
		"a.c":          "#include \"shared.h\"\n",
		"b.c":          "#include <deep.h>\n#include \"shared.h\"\n",
		"c.c":          "#include <deep.h>\n",
		"d.c":          "",
		"shared.h":     "",
		"alone.h":      "",
		"alone2.h":     "",
		"inc/deep.h":   "#include \"deeper.h\"\n",
		"inc/deeper.h": "",
		"README":       "",
	})
	files = slices.DeleteFunc(files, func(f string) bool { return filepath.Base(f) == "README" })

	tests := []struct {
		name        string
		changed     []string
		lint, mains []string
		log         string
	}{
		{name: "nothing"},
		{name: "not among the files", changed: []string{"README"}},
		{name: "source", changed: []string{"d.c"}, lint: []string{"d.c"}, mains: []string{"d.c"}},
		{name: "header: the first source", changed: []string{"shared.h"}, lint: []string{"shared.h"}, mains: []string{"a.c"}},
		{name: "header through another", changed: []string{"inc/deeper.h"}, lint: []string{"inc/deeper.h"}, mains: []string{"b.c"}},
		{
			name: "a changed source is preferred", changed: []string{"c.c", "inc/deeper.h", "shared.h"},
			lint: []string{"c.c", "inc/deeper.h", "shared.h"}, mains: []string{"a.c", "c.c"},
		},
		{
			name: "headers that nobody includes", changed: []string{"alone.h", "alone2.h"},
			lint: []string{"alone.h", "alone2.h"}, mains: []string{"alone.h", "alone2.h"},
		},
		{
			name: "such a header and a source", changed: []string{"alone.h", "d.c"},
			lint: []string{"alone.h", "d.c"}, mains: []string{"d.c"}, log: "alone.h: only native linters check it",
		},
	}

	rel := func(paths []string) []string {
		var res []string

		for _, p := range paths {
			r, err := filepath.Rel(dir, p)
			require.NoError(t, err)

			res = append(res, filepath.ToSlash(r))
		}

		return res
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var log bytes.Buffer

			changes, resolver := diffChanges(dir, tt.changed...), diffResolver(t, dir, nil, "inc")

			lint, mains := selectChanged(files, changes, resolver, true, logutils.NewStderrLog(&log, true))
			assert.Equal(t, tt.lint, rel(lint))
			assert.Equal(t, tt.mains, rel(mains))
			assert.Contains(t, log.String(), tt.log)

			lint, mains = selectChanged(files, changes, nil, false, nil)
			assert.Equal(t, tt.lint, rel(lint))
			assert.Nil(t, mains)
		})
	}
}

func TestSelectChanged_Database(t *testing.T) {
	dir, files := diffTree(t, map[string]string{
		"a.c": "#include <config.h>\n", "b.c": "#include <config.h>\n",
		"debug/config.h": "", "release/config.h": "",
	})

	data, err := json.Marshal([]compdb.Entry{
		{Directory: dir, File: "a.c", Arguments: []string{"cc", "-Idebug", "a.c"}},
		{Directory: dir, File: "b.c", Arguments: []string{"cc", "-Idebug", "b.c"}},
		{Directory: dir, File: "b.c", Arguments: []string{"cc", "-Irelease", "b.c"}}, // built twice
	})
	require.NoError(t, err)

	path := filepath.Join(dir, compdb.FileName)
	require.NoError(t, os.WriteFile(path, data, 0o600))

	db, err := compdb.Load(path)
	require.NoError(t, err)

	_, mains := selectChanged(files, diffChanges(dir, "release/config.h"), diffResolver(t, dir, db), true,
		logutils.NewStderrLog(&bytes.Buffer{}, false))
	assert.Equal(t, []string{filepath.Join(dir, "b.c")}, mains)
}

// The worst case: a header that nobody includes makes it read everything.
func BenchmarkSelectChanged(b *testing.B) {
	tree := map[string]string{"alone.h": ""}
	for i := range 1250 {
		tree[fmt.Sprintf("s%d.c", i)] = fmt.Sprintf("#include \"h%d.h\"\n#include \"h0.h\"\n", i)
		tree[fmt.Sprintf("h%d.h", i)] = fmt.Sprintf("#include \"h%d.h\"\n", (i+1)%1250)
	}

	dir, files := diffTree(b, tree)
	changes, resolver := diffChanges(dir, "alone.h"), diffResolver(b, dir, nil, "x", "y", "z")
	log := logutils.NewStderrLog(&bytes.Buffer{}, false)

	for b.Loop() {
		selectChanged(files, changes, resolver, true, log)
	}
}
