package compdb

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRelative(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{"build/x": "", "src/a.c": "", "inc/a.h": ""})

	out := t.TempDir()
	abs := func(s string) string {
		return strings.NewReplacer("$P", filepath.ToSlash(root), "$O", filepath.ToSlash(out)).Replace(s)
	}

	tests := []struct {
		name string
		// $P is the project, $O a directory outside of it.
		path, dir, args   string
		wantDir, wantArgs string
	}{
		{
			name: "make", path: "$P/db.json", dir: "$P", args: "cc -Iinc -c src/a.c",
			wantDir: ".", wantArgs: "cc -Iinc -c src/a.c",
		},
		{
			name: "cmake", path: "$P/db.json", dir: "$P/build",
			args:    "$P/tools/cc -I$P/inc -I$P/build -isystem $P/ext -isystem$P/ext -include $P/inc/a.h -o x.o -c $P/src/a.c",
			wantDir: "./build", wantArgs: "../tools/cc -I../inc -I. -isystem ../ext -isystem../ext -include ../inc/a.h -o x.o -c ../src/a.c",
		},
		{
			name: "database next to the objects", path: "$P/build/db.json", dir: "$P/src", args: "cc -I$P/src/sub -I$P",
			wantDir: "../src", wantArgs: "cc -I./sub -I..",
		},
		{
			name: "cl", path: "$P/db.json", dir: "$P", args: "cl /I$P/inc /external:I $P/ext /FI$P/inc/a.h /Fo$P/a.obj /DX=$P/inc /c $P/a.c",
			wantDir: ".", wantArgs: "cl /I./inc /external:I ./ext /FI./inc/a.h /Fo./a.obj /DX=$P/inc /c ./a.c",
		},
		{
			name: "values", path: "$P/db.json", dir: "$P", args: "cc --sysroot=$P/sys @$P/a.rsp -DX=$P/inc/a.h -ffile-prefix-map=$P/=",
			wantDir: ".", wantArgs: "cc --sysroot=./sys @./a.rsp -DX=$P/inc/a.h -ffile-prefix-map=$P/=",
		},
		{
			name: "outside and similar names", path: "$P/db.json", dir: "$P", args: "$O/cc -I$O -I$P-other",
			wantDir: ".", wantArgs: "$O/cc -I$O -I$P-other",
		},
		{
			name: "directory outside", path: "$P/db.json", dir: "$O", args: "cc -I$P/inc",
			wantDir: "$O", wantArgs: "cc -I$P/inc",
		},
		{
			name: "database outside", path: "$O/db.json", dir: "$P", args: "cc -I$P/inc",
			wantDir: "$P", wantArgs: "cc -I$P/inc",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := Entry{Directory: filepath.FromSlash(abs(tt.dir)), File: "a.c", Arguments: strings.Fields(abs(tt.args))}

			got := Relative([]Entry{in}, abs(tt.path), root)
			require.Len(t, got, 1)
			assert.Equal(t, abs(tt.wantDir), filepath.ToSlash(got[0].Directory))
			assert.Equal(t, strings.Fields(abs(tt.wantArgs)), got[0].Arguments)
			assert.Equal(t, strings.Fields(abs(tt.args)), in.Arguments, "the input stays")

			assert.Equal(t, []Entry{in}, Relative([]Entry{in}, abs(tt.path), ""))
		})
	}
}

func TestRelative_Command(t *testing.T) {
	root := t.TempDir()
	in := Entry{Directory: root, File: filepath.Join(root, "a b.c"), Command: `cc "-DS=1 2" -c "` + filepath.Join(root, "a b.c") + `"`, Output: filepath.Join(root, "a.o")}

	assert.Equal(t, []Entry{{
		Directory: ".", File: "./a b.c", Output: "./a.o", Arguments: []string{"cc", "-DS=1 2", "-c", "./a b.c"},
	}}, Relative([]Entry{in}, filepath.Join(root, FileName), root))
}

// The database is written above the working directory, which is all that the caller knows.
func TestRelative_DatabaseAboveRoot(t *testing.T) {
	root := t.TempDir()
	build := filepath.Join(root, "build")

	got := Relative([]Entry{{Directory: build, File: filepath.Join(root, "a.c"), Arguments: []string{"cc"}}}, filepath.Join(root, FileName), build)
	assert.Equal(t, []Entry{{Directory: "./build", File: "../a.c", Arguments: []string{"cc"}}}, got)
}

func symlink(t *testing.T, target, link string) {
	t.Helper()

	if err := os.Symlink(target, link); err != nil {
		t.Skip("symlinks are not available:", err)
	}
}

// For a compiler that runs in such a directory, ".." is not in the project.
func TestRelative_SymlinkedBuildDirectory(t *testing.T) {
	root, disk := t.TempDir(), t.TempDir()
	build := filepath.Join(root, "build")
	symlink(t, disk, build)

	src, gen := filepath.Join(root, "a.c"), filepath.Join(build, "gen")

	got := Relative([]Entry{{Directory: build, File: src, Arguments: []string{"cc", "-I" + gen, src}}}, filepath.Join(root, FileName), root)
	assert.Equal(t, []Entry{{Directory: "./build", File: src, Arguments: []string{"cc", "-I./gen", src}}}, got)
}

// A build may record the real path of a project that the user sees through a symlink.
func TestRelative_SymlinkedProject(t *testing.T) {
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	write(t, tmp, map[string]string{"real/a.c": ""})

	link, dir := filepath.Join(tmp, "link"), filepath.Join(tmp, "real")
	symlink(t, "real", link)

	in := []Entry{{Directory: dir, File: filepath.Join(link, "a.c"), Arguments: []string{"cc", filepath.Join(dir, "a.c")}}}
	want := []Entry{{Directory: ".", File: "./a.c", Arguments: []string{"cc", "./a.c"}}}
	assert.Equal(t, want, Relative(in, filepath.Join(link, FileName), link))
}

// The database moves with its project, and an update there replaces the old entries.
func TestMerge_MovedProject(t *testing.T) {
	tmp := t.TempDir()
	old, moved := filepath.Join(tmp, "old"), filepath.Join(tmp, "moved")
	entry := func(root, flag string) []Entry {
		return []Entry{{Directory: filepath.Join(root, "build"), File: filepath.Join(root, "a.c"), Arguments: []string{"cc", "-I" + filepath.Join(root, "inc"), flag}}}
	}

	write(t, old, map[string]string{"a.c": "", "build/x": ""})

	in := filepath.Join(tmp, "in.json")
	require.NoError(t, Write(in, entry(old, "-D1")))

	_, err := Merge(filepath.Join(old, FileName), []string{in}, old)
	require.NoError(t, err)
	require.NoError(t, os.Rename(old, moved))

	db, err := Load(filepath.Join(moved, FileName))
	require.NoError(t, err)

	got := db.Lookup(filepath.Join(moved, "a.c"))
	require.Len(t, got, 1)
	assert.Equal(t, filepath.Join(moved, "build"), got[0].Directory)
	assert.Equal(t, []string{"cc", "-I../inc", "-D1"}, got[0].Arguments)

	require.NoError(t, Write(in, entry(moved, "-D2")))

	n, err := Merge(filepath.Join(moved, FileName), []string{filepath.Join(moved, FileName), in}, moved)
	require.NoError(t, err)
	assert.Equal(t, 1, n)
}

// Relative directories start at the database itself, not at a link to it.
func TestLoad_LinkedRelativeDirectory(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{"build/" + FileName: `[{"directory": ".", "file": "a.c", "command": "cc a.c"}]`})

	link := filepath.Join(root, FileName)
	symlink(t, filepath.Join("build", FileName), link)

	db, err := Load(link)
	require.NoError(t, err)

	want, err := filepath.EvalSymlinks(filepath.Join(root, "build"))
	require.NoError(t, err)
	assert.Equal(t, want, db.Entries[0].Directory)
}
