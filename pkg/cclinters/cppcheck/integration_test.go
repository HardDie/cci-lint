//go:build integration

package cppcheck

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/toolrun"
	"github.com/HardDie/cci-lint/pkg/tools"
	"github.com/HardDie/cci-lint/pkg/tools/tooltest"
)

// run returns "file:line id" of each issue.
func (p *project) run(t *testing.T, settings *config.CppcheckSettings) []string {
	t.Helper()

	p.lc.Tools = map[string]tools.Program{"cppcheck": tooltest.Program(t, "cppcheck")}
	p.lc.Pool = toolrun.NewPool(0)

	issues, err := New(settings).Run(t.Context(), p.lc)
	require.NoError(t, err)

	var res []string

	for _, i := range issues {
		rel, err := filepath.Rel(p.dir, i.Pos.Filename)
		require.NoError(t, err)

		id := i.Text[strings.LastIndex(i.Text, "(")+1:]
		res = append(res, filepath.ToSlash(rel)+":"+string(rune('0'+i.Pos.Line))+" "+strings.TrimSuffix(id, ")"))
	}

	return res
}

const null = "{ int *p = 0; return *p; }\n"

func TestIntegration_Flags(t *testing.T) {
	files := map[string]string{
		"sp ace.c": "#include <stdio.h>\n#include \"q.h\"\n#ifdef FORCED\nint forced(void) " + null + "#endif\n" +
			"#ifdef OTHER\nint other(void) " + null + "#endif\n",
		"in c/q.h":     "static int q(void) " + null,
		"in c/force.h": "#define FORCED 1\n",
	}

	want := []string{"in c/q.h:1 nullPointer", "sp ace.c:4 nullPointer"}

	p := newProject(t, files, cc("sp ace.c", "-iquote", "in c", "-include", "in c/force.h", "-std=gnu11", `-DS="a b"`))
	assert.ElementsMatch(t, want, p.run(t, nil))

	e := cc("sp ace.c", "/I", "in c", "/FIforce.h", "/std:c11")
	e.Arguments[0] = "cl.exe"
	assert.ElementsMatch(t, want, newProject(t, files, e).run(t, nil))

	p = newProject(t, files, cc("sp ace.c", "-iquote", "in c", "-I"+strings.Repeat("x", maxArgs)))
	assert.ElementsMatch(t, want[:1], p.run(t, nil))
}

func TestIntegration_Configurations(t *testing.T) {
	system := "#if defined(_WIN32) || defined(__linux__) || defined(__APPLE__)\nint ok(void) " + null +
		"#else\n#error unknown system\n#endif\n"
	files := map[string]string{"a.c": system, "b.c": "#ifdef OTHER\nint other(void) " + null + "#endif\n"}

	assert.Equal(t, []string{"a.c:2 nullPointer"}, newProject(t, files, cc("a.c"), cc("b.c")).run(t, nil))
	// Without a database cppcheck also looks behind "#ifdef OTHER".
	assert.ElementsMatch(t, []string{"a.c:2 nullPointer", "b.c:2 nullPointer"}, newProject(t, files).run(t, nil))
}

func TestIntegration_Header(t *testing.T) {
	p := newProject(t, map[string]string{"a.hpp": "class A {\npublic:\nint f() " + null + "};\n"})
	assert.Equal(t, []string{"a.hpp:3 nullPointer"}, p.run(t, nil))
}

func TestIntegration_Settings(t *testing.T) {
	files := map[string]string{"a.c": "#include <stdio.h>\n#include \"nope.h\"\nint f(void) " + null}

	assert.Equal(t, []string{"a.c:3 nullPointer"}, newProject(t, files).run(t, nil))
	assert.Equal(t, []string{"a.c:2 missingInclude"}, newProject(t, files).run(t, &config.CppcheckSettings{
		Enable: []string{"information", "missingInclude"}, Suppress: []string{"nullPoint*", "uninitvar"},
	}))
}

func TestIntegration_Broken(t *testing.T) {
	p := newProject(t, map[string]string{"a.c": "int f( { return 0; }\n"}, cc("a.c"))
	assert.Equal(t, []string{"a.c:1 syntaxError"}, p.run(t, nil))
}

func TestIntegration_Attributes(t *testing.T) {
	p := newProject(t, map[string]string{
		"a.c": "#if __has_feature(x)\n#endif\ntypedef void (*fn)(void);\nvoid set(__attribute__((__noreturn__)) fn f);\nint f(void) " + null,
	}, cc("a.c"))
	assert.Equal(t, []string{"a.c:5 nullPointer"}, p.run(t, nil))
}

// The macro is in a system header, which cppcheck does not read.
func TestIntegration_SystemMacros(t *testing.T) {
	if _, err := exec.LookPath("cc"); err != nil {
		t.Skip("no compiler")
	}

	p := newProject(t, map[string]string{
		"a.c": "#include <limits.h>\n#ifndef INT_MAX\n#error no limits\n#endif\nint f(void) " + null,
	}, cc("a.c"))
	assert.Equal(t, []string{"a.c:5 nullPointer"}, p.run(t, nil))
}

func TestIntegration_Unused(t *testing.T) {
	files := map[string]string{
		"a.c":        "#include \"u.h\"\nint never(void) { return 1; }\nint main(void) { return used(); }\n",
		"u.c":        "#ifdef U\nint used(void) { return 0; }\n#endif\n",
		"in c/u.h":   "int used(void);\n",
		"in c/pre.h": "#define U 1\n",
	}
	settings := &config.CppcheckSettings{Enable: []string{"unusedFunction"}}

	p := newProject(t, files, cc("a.c", "-iquote", "in c"), cc("u.c", "-include", "in c/pre.h"))
	assert.Equal(t, []string{"a.c:2 unusedFunction"}, p.run(t, settings))

	files["b.c"] = "int f( { return never(); }\n"
	p = newProject(t, files)
	assert.Equal(t, []string{"b.c:1 syntaxError"}, p.run(t, settings))
	assert.Contains(t, p.log.String(), "unusedFunction is skipped")
}
