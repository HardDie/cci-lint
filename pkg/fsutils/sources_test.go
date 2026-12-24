package fsutils

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func touch(t *testing.T, root string, names ...string) {
	t.Helper()

	for _, n := range names {
		p := filepath.Join(root, filepath.FromSlash(n))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o750))
		require.NoError(t, os.WriteFile(p, nil, 0o600))
	}
}

func rel(t *testing.T, root string, files []string) []string {
	t.Helper()

	var out []string

	for _, f := range files {
		r, err := filepath.Rel(root, f)
		require.NoError(t, err)

		out = append(out, filepath.ToSlash(r))
	}

	return out
}

func TestFindSources(t *testing.T) {
	root := t.TempDir()
	touch(t, root,
		"main.c", "lib/util.h", "lib/util.CPP", "lib/x.hpp",
		"README.md", ".git/hook.c", "lib/.cache/gen.c", "script.py",
	)

	tests := []struct {
		name string
		args []string
		want []string
	}{
		{name: "default dir", args: nil, want: []string{"lib/util.CPP", "lib/util.h", "lib/x.hpp", "main.c"}},
		{name: "golangci style", args: []string{"./..."}, want: []string{"lib/util.CPP", "lib/util.h", "lib/x.hpp", "main.c"}},
		{name: "subdir", args: []string{"lib"}, want: []string{"lib/util.CPP", "lib/util.h", "lib/x.hpp"}},
		{name: "explicit non-source file", args: []string{"script.py"}, want: []string{"script.py"}},
		{name: "dedup", args: []string{"main.c", ".", "main.c"}, want: []string{"lib/util.CPP", "lib/util.h", "lib/x.hpp", "main.c"}},
		{name: "explicit hidden dir", args: []string{".git"}, want: []string{".git/hook.c"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, err := FindSources(root, tt.args, Options{})
			require.NoError(t, err)

			files := src.Files
			assert.Equal(t, tt.want, rel(t, root, files))

			for _, f := range files {
				assert.True(t, filepath.IsAbs(f), f)
			}
		})
	}
}

func TestFindSources_Missing(t *testing.T) {
	_, err := FindSources(t.TempDir(), []string{"nope"}, Options{})
	require.ErrorContains(t, err, "can't read nope")
}

func TestFindSources_Empty(t *testing.T) {
	src, err := FindSources(t.TempDir(), nil, Options{})
	require.NoError(t, err)
	assert.Empty(t, src.Files)
}

func TestIsSource(t *testing.T) {
	for _, p := range []string{"a.c", "a.H", "a.cc", "a.c++", "a.hxx", "a.inl"} {
		assert.True(t, IsSource(p), p)
	}

	for _, p := range []string{"a.go", "a", "Makefile", "a.c.orig"} {
		assert.False(t, IsSource(p), p)
	}
}

func TestFindSources_SkipDirs(t *testing.T) {
	root := t.TempDir()
	touch(t, root, "main.c", "src/a.c", "third_party/x/b.c", "third_party/x/zlib/c.c", "zlib_glue/d.c")

	opts := Options{Base: root, SkipDirs: []*regexp.Regexp{
		regexp.MustCompile(`^third_party/`),
		regexp.MustCompile(`(^|/)zlib$`),
	}}

	tests := []struct {
		name    string
		wd      string
		args    []string
		want    []string
		skipped []string
	}{
		{
			name: "walk", want: []string{"main.c", "src/a.c", "zlib_glue/d.c"},
			skipped: []string{"third_party"},
		},
		{
			name: "paths are relative to base, not to the working directory", wd: "third_party", args: []string{"../src", "x"},
			want: []string{"src/a.c", "third_party/x/b.c"}, skipped: []string{"third_party/x/zlib"},
		},
		{
			name: "named directory is walked", args: []string{"third_party/x"},
			want: []string{"third_party/x/b.c"}, skipped: []string{"third_party/x/zlib"},
		},
		{name: "named file is kept", args: []string{"third_party/x/zlib/c.c"}, want: []string{"third_party/x/zlib/c.c"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, err := FindSources(filepath.Join(root, tt.wd), tt.args, opts)
			require.NoError(t, err)
			assert.Equal(t, tt.want, rel(t, root, src.Files))
			assert.Equal(t, tt.skipped, rel(t, root, src.SkippedDirs))
		})
	}
}

func TestFindSources_SkipFile(t *testing.T) {
	root := t.TempDir()
	touch(t, root, "a.c", "gen.c")

	opts := Options{SkipFile: func(path string) (bool, error) {
		return strings.HasSuffix(path, "gen.c"), nil
	}}

	src, err := FindSources(root, nil, opts)
	require.NoError(t, err)
	assert.Equal(t, []string{"a.c"}, rel(t, root, src.Files))
	assert.Equal(t, []string{"gen.c"}, rel(t, root, src.SkippedFiles))

	for _, args := range [][]string{{"gen.c", "."}, {".", "gen.c"}} {
		src, err = FindSources(root, args, opts)
		require.NoError(t, err)
		assert.Equal(t, []string{"a.c", "gen.c"}, rel(t, root, src.Files), args)
		assert.Empty(t, src.SkippedFiles, args)
	}

	opts.SkipFile = func(string) (bool, error) { return false, os.ErrPermission }
	_, err = FindSources(root, nil, opts)
	require.ErrorIs(t, err, os.ErrPermission)
}

func TestIsHeader(t *testing.T) {
	for _, name := range []string{"a.h", "A.H", "dir/a.hpp", "a.inl"} {
		assert.True(t, IsHeader(name), name)
		assert.True(t, IsSource(name), name)
	}

	for _, name := range []string{"a.c", "a.cpp", "h", "a.txt"} {
		assert.False(t, IsHeader(name), name)
	}
}
