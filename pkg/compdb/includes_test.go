package compdb

import (
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIncluder(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"src/a.c":          "#include \"a.h\"\n  #  include <inc.h>\n#include <local.h>\n#include MACRO\n// #include \"none.h\"\n",
		"src/a.h":          "#include \"sub/deep.h\"\r\n",
		"src/local.h":      "",
		"src/none.h":       "",
		"src/sub/deep.h":   "#include \"../a.h\"\n#include \"peer.h\"\n", // a cycle
		"src/sub/peer.h":   "",
		"src/b.c":          "#include \"a.h\"\n#include \"shared.h\"\n#include \"unit.c\"\n",
		"src/unit.c":       "",
		"inc/inc.h":        "",
		"inc/shared.h":     "#include <config.h>\n",
		"debug/config.h":   "",
		"release/config.h": "",
	})

	entry := func(file string, args ...string) Entry {
		return Entry{Directory: filepath.Join(root, "src"), File: file, Arguments: append([]string{"cc"}, args...)}
	}

	entries := []Entry{
		entry("missing.c"),
		entry("a.c", "-I../inc"),
		entry("b.c", "-I", "../inc", "-isystem", filepath.Join(root, "debug")),
		entry("b.c", "-I", "../inc", "-isystem../release"),
	}

	tests := []struct {
		file string
		want int // index in entries, or -1
	}{
		{file: "release/config.h", want: 3}, // the same headers with another search path
		{file: "debug/config.h", want: 2},
		{file: "src/a.h", want: 1},
		{file: "src/sub/deep.h", want: 1},
		{file: "src/sub/peer.h", want: 1},
		{file: "inc/inc.h", want: 1},
		{file: "inc/shared.h", want: 2},
		{file: "src/unit.c", want: 2},
		{file: "src/local.h", want: -1}, // <> does not search the includer's directory
		{file: "src/none.h", want: -1},
		{file: "src/a.c", want: -1},
	}

	check := func(t *testing.T, db *Database, file string, want int) {
		t.Helper()

		got, ok := db.Includer(filepath.Join(root, filepath.FromSlash(file)))
		assert.Equal(t, want >= 0, ok, file)

		if ok && want >= 0 {
			assert.Equal(t, entries[want], got, file)
		}
	}

	t.Run("in order", func(t *testing.T) {
		db := load(t, root, entries...)
		for _, tt := range tests {
			check(t, db, tt.file, tt.want)
		}
	})

	t.Run("lazy", func(t *testing.T) {
		db := load(t, root, entries...)
		assert.Zero(t, db.includes.next)

		check(t, db, "src/a.h", 1)
		assert.Equal(t, 2, db.includes.next)
	})

	t.Run("concurrent", func(t *testing.T) {
		db := load(t, root, entries...)

		var wg sync.WaitGroup
		for _, tt := range tests {
			wg.Go(func() { check(t, db, tt.file, tt.want) })
		}

		wg.Wait()
	})
}

func TestIncluder_Forced(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"a.c": "", "build/pch.h": "#include \"" + filepath.ToSlash(root) + "/all.h\"\n", "all.h": "",
	})

	db := load(t, root, Entry{
		Directory: "build", File: "../a.c",
		Arguments: []string{"clang", "-Xclang", "-include-pch", "-Xclang", "x.pch", "-Xclang", "-include", "-Xclang", "pch.h"},
	})

	_, ok := db.Includer(filepath.Join(root, "all.h"))
	require.True(t, ok)
}

func TestNewSearchPath(t *testing.T) {
	dir := t.TempDir()
	in := func(names ...string) []string {
		var res []string
		for _, n := range names {
			res = append(res, filepath.Join(dir, n))
		}

		return res
	}

	tests := []struct {
		name string
		args []string
		want searchPath
	}{
		{
			name: "gcc",
			args: []string{"gcc", "-idirafter", "z", "-isystem", "s", "-Ia", "-I", "b/../b", "-iquote", "q", "-iquoter", "-include", "f.h", "-I" + dir, "/Ix"},
			want: searchPath{quote: in("q", "r"), angle: in("a", "b", "", "s", "z"), forced: []string{"f.h"}},
		},
		{
			name: "cl",
			args: []string{`C:\VC\CL.exe`, "/Ia", "/I", "b", "-Ic", "/external:I", "s", "-imsvc", "t", "/FIf.h", "/c"},
			want: searchPath{angle: in("a", "b", "c", "s", "t"), forced: []string{"f.h"}},
		},
		{name: "clang-cl behind a launcher", args: []string{"ccache", "clang-cl", "/Ia"}, want: searchPath{angle: in("a")}},
		{name: "flag without a value", args: []string{"cc", "-include"}, want: searchPath{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := newSearchPath(&Entry{Directory: dir, Arguments: tt.args})
			assert.Equal(t, tt.want.quote, got.quote)
			assert.Equal(t, tt.want.angle, got.angle)
			assert.Equal(t, tt.want.forced, got.forced)
		})
	}
}
