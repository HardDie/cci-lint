package fsutils

import (
	"os"
	"path/filepath"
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
			files, err := FindSources(root, tt.args)
			require.NoError(t, err)
			assert.Equal(t, tt.want, rel(t, root, files))

			for _, f := range files {
				assert.True(t, filepath.IsAbs(f), f)
			}
		})
	}
}

func TestFindSources_Missing(t *testing.T) {
	_, err := FindSources(t.TempDir(), []string{"nope"})
	require.ErrorContains(t, err, "can't read nope")
}

func TestFindSources_Empty(t *testing.T) {
	files, err := FindSources(t.TempDir(), nil)
	require.NoError(t, err)
	assert.Empty(t, files)
}

func TestIsSource(t *testing.T) {
	for _, p := range []string{"a.c", "a.H", "a.cc", "a.c++", "a.hxx", "a.inl"} {
		assert.True(t, IsSource(p), p)
	}

	for _, p := range []string{"a.go", "a", "Makefile", "a.c.orig"} {
		assert.False(t, IsSource(p), p)
	}
}
