package compdb

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// names lists the files in dir, to check that no temp file is left.
func names(t *testing.T, dir string) []string {
	t.Helper()

	items, err := os.ReadDir(dir)
	require.NoError(t, err)

	res := make([]string, 0, len(items))
	for _, it := range items {
		res = append(res, it.Name())
	}

	return res
}

func TestWrite(t *testing.T) {
	const want = `[
  {
    "directory": "/p",
    "file": "a.c",
    "arguments": [
      "cc",
      "-DS=\"<é&>\""
    ],
    "output": "a.o"
  },
  {
    "directory": "/p",
    "file": "b.c",
    "command": "cc -c b.c"
  }
]
`

	root := t.TempDir()
	path := filepath.Join(root, FileName)

	require.NoError(t, Write(path, []Entry{
		{Directory: "/p", File: "a.c", Arguments: []string{"cc", `-DS="<é&>"`}, Output: "a.o"},
		{Directory: "/p", File: "b.c", Command: "cc -c b.c"},
	}))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, want, string(data)) //nolint:testifylint // the exact text matters

	// A second write replaces the file.
	require.NoError(t, Write(path, nil))

	data, err = os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "[]\n", string(data))
	assert.Equal(t, []string{FileName}, names(t, root))
}

func TestWrite_Mode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no permission bits")
	}

	path := filepath.Join(t.TempDir(), FileName)

	for _, want := range []os.FileMode{0o644, 0o640} {
		require.NoError(t, Write(path, nil))

		fi, err := os.Stat(path)
		require.NoError(t, err)
		assert.Equal(t, want, fi.Mode().Perm())

		require.NoError(t, os.Chmod(path, 0o640))
	}
}

func TestWrite_Symlink(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{"build/" + FileName: "old"})

	link := filepath.Join(root, FileName)
	if err := os.Symlink(filepath.Join("build", FileName), link); err != nil {
		t.Skip("symlinks are not available:", err)
	}

	require.NoError(t, Write(link, nil))

	fi, err := os.Lstat(link)
	require.NoError(t, err)
	assert.NotZero(t, fi.Mode()&os.ModeSymlink, "the link stays a link")

	data, err := os.ReadFile(filepath.Join(root, "build", FileName))
	require.NoError(t, err)
	assert.Equal(t, "[]\n", string(data))
}

func TestWrite_Errors(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{"dir/keep": ""})

	require.ErrorContains(t, Write(filepath.Join(root, "dir"), nil), "can't write compilation database")
	require.ErrorIs(t, Write(filepath.Join(root, "none", FileName), nil), os.ErrNotExist)
	assert.Equal(t, []string{"dir"}, names(t, root))
}
