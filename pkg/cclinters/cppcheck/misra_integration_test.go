//go:build integration

package cppcheck

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/cache"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

func needPython(t *testing.T) {
	t.Helper()

	if _, err := findPython(t.Context(), nil); err != nil {
		t.Skip(err)
	}
}

// files returns the paths of all files of the project.
func (p *project) files(t *testing.T) []string {
	t.Helper()

	var res []string

	require.NoError(t, filepath.WalkDir(p.dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			res = append(res, path)
		}

		return err
	}))

	return res
}

func TestIntegration_Misra(t *testing.T) {
	needPython(t)

	p := newProject(t, map[string]string{
		"sp ace.c": "#include <stdint.h>\n#include \"in/a.h\"\n#define NEVER 1\nint32_t f(int32_t x)\n{\n    return x + SHARED + 017;\n}\n",
		"b.c": "#include <stdint.h>\n#include \"in/a.h\"\nint32_t g(void)\n{\n    int32_t y = f(1);\n" +
			"    goto end;\nend:\n    return y;\n}\n",
		"in/a.h": "#ifndef A_H\n#define A_H\n#define SHARED 2\nint32_t f(int32_t x);\nint32_t g(void);\n#endif\n",
	}, cc("sp ace.c", "-std=c99"), cc("b.c", "-std=c99"))
	before := p.files(t)

	t.Setenv(cache.EnvDir, t.TempDir())

	store, err := cache.Open(p.lc.Log)
	require.NoError(t, err)

	p.lc.Cache = toolrun.NewCache(store, "", p.lc.Log)

	want := []string{
		"b.c:6 misra-c2012-15.1", "sp ace.c:6 misra-c2012-7.1",
		"sp ace.c:3 misra-c2012-2.5", "b.c:3 misra-c2012-8.7",
	}
	assert.ElementsMatch(t, want, p.run(t, misraSettings()))
	assert.Equal(t, before, p.files(t), "the addon leaves no files")

	// The summaries come from the cache too.
	p.lc.Cache = toolrun.NewCache(store, "", p.lc.Log)
	assert.ElementsMatch(t, want, p.run(t, misraSettings()))
	p.lc.Cache.Report()
	assert.Contains(t, p.log.String(), "2 results reused, 2 new") // of both runs
}

// cppcheck runs the addon with a shell.
func TestIntegration_MisraShellName(t *testing.T) {
	needPython(t)

	p := newProject(t, map[string]string{"a.c": "static int x = 07;\n", "$(touch PWNED).c": "static int y = 07;\n"})
	t.Chdir(p.dir)

	got := p.run(t, misraSettings())
	assert.Contains(t, got, "a.c:1 misra-c2012-7.1")
	assert.NotContains(t, strings.Join(got, "\n"), "PWNED")
	assert.NoFileExists(t, "PWNED")
	assert.Contains(t, p.log.String(), "special characters")
}

func TestIntegration_MisraBroken(t *testing.T) {
	needPython(t)

	p := newProject(t, map[string]string{"a.c": "int f( { return 0; }\n", "b.c": "#define NEVER 1\nstatic int y = 07;\n"})
	got := p.run(t, misraSettings())
	assert.Contains(t, got, "a.c:1 syntaxError")
	assert.Contains(t, got, "b.c:2 misra-c2012-7.1")
	assert.NotContains(t, got, "b.c:1 misra-c2012-2.5")
}

// Reports of the addon that are wrong, next to right ones.
func TestIntegration_MisraFilter(t *testing.T) {
	needPython(t)

	p := newProject(t, map[string]string{"a.c": "#include <unistd.h>\n" +
		"typedef union u { int a; } u_t;\n" +
		"typedef struct { u_t m; } s_t;\n" +
		"static long f(long al, s_t *s)\n{\n" +
		"    int x = 1, y = 2;\n" +
		"    for (; x < y; x++, y--) { }\n" +
		"    return al + 1l + x + read(0, &s->m, 1u);\n}\n"}, cc("a.c"))

	var got []string

	for _, i := range p.run(t, misraSettings()) {
		if _, rule, _ := strings.Cut(i, "misra-c2012-"); rule == "7.3" || rule == "12.3" || rule == "17.3" || rule == "19.2" {
			got = append(got, i)
		}
	}

	assert.ElementsMatch(t, []string{"a.c:2 misra-c2012-19.2", "a.c:7 misra-c2012-12.3", "a.c:8 misra-c2012-7.3"}, got)
}
