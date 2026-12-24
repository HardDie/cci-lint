package compdb

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// write creates files below root; names use "/".
func write(t *testing.T, root string, files map[string]string) {
	t.Helper()

	for name, content := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o750))
		require.NoError(t, os.WriteFile(p, []byte(content), 0o600))
	}
}

// load writes entries as a database in root and loads it.
func load(t *testing.T, root string, entries ...Entry) *Database {
	t.Helper()

	data, err := json.Marshal(entries)
	require.NoError(t, err)
	write(t, root, map[string]string{FileName: string(data)})

	db, err := Load(filepath.Join(root, FileName))
	require.NoError(t, err)

	return db
}

func TestLoad(t *testing.T) {
	root := t.TempDir()
	abs := filepath.Join(root, "abs", "c.c")

	db := load(t, root,
		Entry{Directory: filepath.Join(root, "build"), File: "../src/a.c", Command: `cc "-DX=1 2" -c ../src/a.c`, Output: "a.o"},
		Entry{Directory: "build", File: "../src/./b.c", Arguments: []string{"cc", "b.c"}, Command: "ignored 'bad"},
		Entry{Directory: root, File: abs, Arguments: []string{"cc"}},
		Entry{Directory: root, File: "src/a.c", Arguments: []string{"cc", "-DSECOND"}},
	)

	assert.Equal(t, filepath.Join(root, FileName), db.Path)
	assert.Len(t, db.Entries, 4)

	a := db.Lookup(filepath.Join(root, "src", "a.c"))
	require.Len(t, a, 2)
	assert.Equal(t, Entry{
		Directory: filepath.Join(root, "build"), File: "../src/a.c",
		Arguments: []string{"cc", "-DX=1 2", "-c", "../src/a.c"}, Output: "a.o",
	}, a[0])
	assert.Equal(t, []string{"cc", "-DSECOND"}, a[1].Arguments)

	b := db.Lookup(root + "/src/x/../b.c")
	require.Len(t, b, 1)
	assert.Equal(t, []string{"cc", "b.c"}, b[0].Arguments)
	assert.Equal(t, filepath.Join(root, "build"), b[0].Directory)
	assert.Equal(t, filepath.Join(root, "src", "b.c"), b[0].Path())

	assert.Len(t, db.Lookup(abs), 1)
	assert.Empty(t, db.Lookup(filepath.Join(root, "src", "none.c")))

	upper := db.Lookup(strings.ToUpper(abs))
	switch runtime.GOOS {
	case "windows":
		assert.Len(t, upper, 1)
	case "linux":
		assert.Empty(t, upper)
	}
}

func TestLoad_WindowsCommand(t *testing.T) {
	db := load(t, t.TempDir(),
		Entry{Directory: `C:\proj\build`, File: `C:\proj\a.c`, Command: `C:\VC\cl.exe /IC:\proj\inc /c C:\proj\a.c`},
		Entry{Directory: `d:/proj`, File: `D:/proj/a.c`, Command: `gcc.exe -DA=\"b\" -c D:\proj\a.c`},
	)

	assert.Equal(t, []string{`C:\VC\cl.exe`, `/IC:\proj\inc`, "/c", `C:\proj\a.c`}, db.Entries[0].Arguments)
	assert.Equal(t, []string{"gcc.exe", `-DA="b"`, "-c", `D:\proj\a.c`}, db.Entries[1].Arguments)
	assert.Equal(t, filepath.Clean(`C:\proj\a.c`), db.Entries[0].Path())
}

func TestLoad_Empty(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{FileName: "[]"})

	db, err := Load(filepath.Join(root, FileName))
	require.NoError(t, err)
	assert.Empty(t, db.Entries)
}

func TestLoad_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{name: "truncated", content: `[{"directory": "/p",`, wantErr: "unexpected end of JSON"},
		{name: "empty file", content: "", wantErr: "unexpected end of JSON"},
		{name: "object", content: `{}`, wantErr: "cannot unmarshal object"},
		{name: "null", content: `null`, wantErr: "not a JSON array"},
		{name: "no file", content: `[{"directory": "/p", "command": "cc"}]`, wantErr: `entry 0: "file" is missing`},
		{name: "no directory", content: `[{"file": "a.c", "command": "cc"}]`, wantErr: `entry 0: "directory" is missing`},
		{name: "no command", content: `[{"directory": "/p", "file": "a.c", "command": " "}]`, wantErr: `no "arguments" and no "command"`},
		{name: "bad quotes", content: `[{"directory": "/p", "file": "a.c", "command": "cc 'a"}]`, wantErr: "command of a.c: unterminated quote"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			write(t, root, map[string]string{FileName: tt.content})

			_, err := Load(filepath.Join(root, FileName))
			require.ErrorContains(t, err, tt.wantErr)
			assert.ErrorContains(t, err, FileName)
		})
	}

	_, err := Load(filepath.Join(t.TempDir(), FileName))
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestLookup_Symlink(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	write(t, root, map[string]string{"real/a.c": ""})

	link := filepath.Join(root, "link")
	if err := os.Symlink(filepath.Join(root, "real"), link); err != nil {
		t.Skip("no symlinks:", err)
	}

	db := load(t, root, Entry{Directory: filepath.Join(root, "real"), File: "a.c", Arguments: []string{"cc"}})
	assert.Len(t, db.Lookup(filepath.Join(link, "a.c")), 1)
}

func TestNilDatabase(t *testing.T) {
	var db *Database

	assert.Empty(t, db.Lookup("/a.c"))

	_, ok := db.Includer("/a.h")
	assert.False(t, ok)
}

func TestFind(t *testing.T) {
	root := filepath.Join(t.TempDir(), "a[b") // not a glob pattern

	want := []string{
		"", "build", "out", "cmake-build-debug", "cmake-build-release", "builddir",
	}
	for i, d := range want {
		want[i] = filepath.Join(root, d, FileName)
		write(t, root, map[string]string{d + "/" + FileName: "[]"})
	}

	write(t, root, map[string]string{
		"src/" + FileName:                      "[]",
		"cmake-build-x":                        "a file",
		"cmake-build-dir/" + FileName + "/a.c": "a directory",
	})

	got, err := Find(root)
	require.NoError(t, err)
	assert.Equal(t, want, got)

	got, err = Find(t.TempDir())
	require.NoError(t, err)
	assert.Empty(t, got)

	_, err = Find(filepath.Join(root, "missing"))
	require.ErrorIs(t, err, os.ErrNotExist)
}
