package compdb

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func depsTree(t *testing.T, files map[string]string) string {
	t.Helper()

	dir := t.TempDir()

	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
	}

	return dir
}

func scanIn(dir string, args ...string) *Deps {
	s := NewDepScanner([]string{filepath.Join(dir, "sys1"), filepath.Join(dir, "sys2")})
	return s.Scan(&Entry{Directory: dir, File: "a.c", Arguments: append([]string{"cc"}, args...)})
}

func depNames(t *testing.T, dir string, d *Deps) []string {
	t.Helper()

	var res []string

	for _, f := range d.Files {
		rel, err := filepath.Rel(dir, f)
		require.NoError(t, err)

		res = append(res, filepath.ToSlash(rel))
	}

	return res
}

func TestDepScanner(t *testing.T) {
	dir := depsTree(t, map[string]string{
		"a.c": "#include \"b.h\"\n# include /* x */ <lib.h>\n#include <none.h>\n#if __has_include(<maybe.h>)\n#endif\n" +
			"// text about #include of things\n#embed \"data.bin\"\n",
		"b.h":           "#include \"a.c\"\n#include \"inc/c.h\"\n",
		"inc/c.h":       "",
		"inc/maybe.h":   "",
		"inc2/lib.h":    "#include_next <lib.h>\n",
		"inc3/lib.h":    "",
		"sys1/lib.h":    "#include SYSTEM_MACRO\n",
		"sys2/lib.h":    "",
		"data.bin":      "x",
		"forced.h":      "",
		"forced.h.gch":  "pch",
		"never/used.h":  "",
		"inc/unused.md": "",
	})

	d := scanIn(dir, "-Iinc", "-isystem", "inc2", "-I", "inc3", "-include", "forced.h", "-c", "a.c")
	assert.Empty(t, d.Unknown)
	assert.ElementsMatch(t, []string{
		"a.c", "b.h", "inc/c.h", "inc/maybe.h", "inc3/lib.h", "data.bin", "forced.h", "forced.h.gch",
	}, depNames(t, dir, d))
	assert.Equal(t, []string{"<none.h>"}, d.Missing)
	assert.Positive(t, d.Size)

	// All candidates for #include_next and in system directories.
	d = scanIn(dir, "-Iinc2", "-Iinc3", "a.c")
	assert.Subset(t, depNames(t, dir, d), []string{"inc2/lib.h", "inc3/lib.h", "sys1/lib.h", "sys2/lib.h"})
	assert.Empty(t, d.Unknown, "macros in system headers don't count")
	assert.Contains(t, d.Missing, "<maybe.h>")
}

func TestDepScanner_Unknown(t *testing.T) {
	dir := depsTree(t, map[string]string{"a.c": "", "p.h": "", "p.h.gch/x": ""})

	for _, args := range [][]string{
		{"@flags.txt"}, {"-imacros", "x.h"}, {"-fmodules"}, {"-F", "x"}, {"-include", "p.h"}, {"-Xclang", "-ivfsoverlay", "-Xclang", "x"},
		{"--config=x"}, {"-fprofile-use=x"},
	} {
		assert.NotEmpty(t, scanIn(dir, args...).Unknown, args)
	}

	for _, args := range [][]string{{"-O2", "-fno-common", "-Wformat"}, {"-isysroot", "/none"}, {"--", "@a"}} {
		assert.Empty(t, scanIn(dir, args...).Unknown, args)
	}

	dir = depsTree(t, map[string]string{"a.c": "/* */ #include FT_HEADER\n"})
	assert.Contains(t, scanIn(dir).Unknown, "FT_HEADER")
}

func TestDepScanner_Sysroot(t *testing.T) {
	dir := depsTree(t, map[string]string{"a.c": "#include <s.h>\n", "root/usr/include/s.h": ""})

	assert.Equal(t, []string{"a.c", "root/usr/include/s.h"}, depNames(t, dir, scanIn(dir, "--sysroot=root")))
	assert.Equal(t, []string{"a.c", "root/usr/include/s.h"}, depNames(t, dir, scanIn(dir, "-isysroot", "root")))
	assert.Equal(t, []string{"a.c"}, depNames(t, dir, scanIn(dir)))
}

func TestScanIncludes_Prose(t *testing.T) {
	_, computed := scanIncludes([]byte("/* GCC 2 may\n   #include's protect themselves */\n"))
	assert.Empty(t, computed)

	_, computed = scanIncludes([]byte("#include HEADER\n"))
	assert.Equal(t, "#include HEADER", computed)
}
