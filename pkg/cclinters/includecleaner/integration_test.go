//go:build integration

package includecleaner

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/tools"
	"github.com/HardDie/cci-lint/pkg/tools/tooltest"
)

// The tool does not report headers without an include guard.
const (
	deepH   = "#pragma once\nint deep(void);\n"
	myH     = "#pragma once\n#include \"deep.h\"\nint my(void);\n"
	unusedH = "#pragma once\nint nobody(void);\n"
	source  = "#include \"my.h\"\n#include \"unused.h\"\nint f(void) { return my() + deep(); }\n"
	broken  = source + "int g(void) { return missing_name; }\n"
)

func run(t *testing.T, p *project, settings *config.IncludeCleanerSettings) ([]result.Issue, error) {
	t.Helper()

	p.lc.Tools = map[string]tools.Program{toolName: tooltest.Program(t, toolName)}

	return New(settings).Run(t.Context(), p.lc)
}

func byFile(issues []result.Issue) map[string][]string {
	res := map[string][]string{}

	for _, i := range issues {
		name := filepath.Base(i.Pos.Filename)
		res[name] = append(res[name], i.FromLinter+": "+i.Text)
	}

	return res
}

func TestIntegration(t *testing.T) {
	p := newProject(t, map[string]string{
		"a.c": source, "b.cpp": source, "cl.c": source, "flags.c": source, "broken.c": broken, "cl_bad.c": broken,
		"foreign.c": "#include \"foreign.h\"\n",
		"two.c":     "#include \"my.h\"\n#include \"unused.h\"\n#ifdef X\nint v = sizeof(nobody());\n#endif\nint f(void) { return my(); }\n",
	}, map[string][][]string{
		"a.c":       {{"gcc", "-Iinc dir", "-Werror", "-c", "a.c", "-o", "a.o"}},
		"b.cpp":     {{"g++", "-Iinc dir", "-c", "b.cpp"}},
		"cl.c":      {{"clang-cl", "/Iinc dir", "/W4", "/c", "/Focl.obj", "cl.c"}},
		"cl_bad.c":  {{"clang-cl", "/Iinc dir", "/diagnostics:classic", "/c", "cl_bad.c"}},
		"flags.c":   {{"gcc", "-Iinc dir", "-fno-tree-foo", "-Wbogus", "-c", "flags.c"}},
		"two.c":     {{"gcc", "-Iinc dir", "two.c"}, {"gcc", "-DX", "-Iinc dir", "two.c"}},
		"broken.c":  {{"gcc", "-Iinc dir", "-fdiagnostics-color=always", "-fdiagnostics-format=msvc", "broken.c"}},
		"foreign.c": {{"gcc", "-Iinc dir", "foreign.c"}},
	}, nil)

	// Not linted.
	require.NoError(t, os.Mkdir(p.path("inc dir"), 0o750))

	for name, text := range map[string]string{
		"deep.h": deepH, "my.h": myH, "unused.h": unusedH, "foreign.h": "#pragma once\n#error foreign\n",
	} {
		require.NoError(t, os.WriteFile(p.path("inc dir/"+name), []byte(text), 0o600))
	}

	issues, err := run(t, p, nil)
	require.NoError(t, err)

	both := []string{linterName + `: unused include "unused.h"`, linterName + `: missing include "deep.h"`}
	missingName := []string{linter.Typecheck + ": use of undeclared identifier 'missing_name'"}

	assert.Equal(t, map[string][]string{
		"a.c": both, "b.cpp": both, "cl.c": both, "flags.c": both,
		"broken.c": missingName, "cl_bad.c": missingName,
		"foreign.c": {linter.Typecheck + ": error in inc dir/foreign.h:2: foreign"},
	}, byFile(issues))
	assert.Equal(t, 2, issues[0].Pos.Line)
	assert.Contains(t, p.log.String(), "unknown argument: '-fno-tree-foo'")

	text, err := os.ReadFile(p.path("a.c"))
	require.NoError(t, err)
	assert.Equal(t, source, string(text), "sources are not edited")
	assert.NoFileExists(t, p.path("a.o"))

	issues, err = run(t, p, &config.IncludeCleanerSettings{Unused: true, Missing: true, IgnoreHeaders: []string{`unus.*\.h`, `x\.h`}})
	require.NoError(t, err)
	assert.Equal(t, both[1:], byFile(issues)["a.c"])
}

func TestIntegration_Failures(t *testing.T) {
	call := []string{"gcc", "-target", "aarch64-linux-gnu", "-mcpu=no-such-cpu"}
	p := newProject(t, map[string]string{"a.c": "int a;\n", "b.c": "int b;\n"}, map[string][][]string{
		"a.c": {append(call[:4:4], "a.c")}, "b.c": {append(call[:4:4], "b.c")},
	}, nil)

	_, err := run(t, p, nil)
	require.ErrorContains(t, err, "(and 1 more): clang-include-cleaner failed: ")

	_, err = run(t, p, &config.IncludeCleanerSettings{Unused: true, IgnoreHeaders: []string{"("}})
	require.ErrorContains(t, err, "(and 1 more): clang-include-cleaner failed with exit code 1: Invalid regular expression '('")
}

func TestIntegration_MacOS(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("needs the headers of macOS")
	}

	p := newProject(t, map[string]string{
		"a.c":      "#include <pthread.h>\n#include \"unused.h\"\npthread_mutex_t m;\n",
		"b.c":      "#include <stdlib.h>\n#include <math.h>\nvoid *f(void) { return malloc(1); }\n",
		"unused.h": unusedH,
	}, map[string][][]string{"a.c": {{"cc", "-arch", "arm64", "-arch", "x86_64", "a.c"}}}, nil)

	issues, err := run(t, p, nil)
	require.NoError(t, err)
	assert.Equal(t, map[string][]string{
		"a.c": {linterName + `: unused include "unused.h"`},
		"b.c": {linterName + ": unused include <math.h>"},
	}, byFile(issues))
}

func TestIntegration_Fix(t *testing.T) {
	p := newProject(t, map[string]string{
		"a.c":      "#include \"my.h\"\r\n#include \"unused.h\" // why\r\n#include \"unused2.h\"\r\nint f(void) { return my(); }\r\n",
		"b.c":      source, // also misses an include
		"deep.h":   deepH,
		"my.h":     myH,
		"unused.h": unusedH, "unused2.h": unusedH,
	}, map[string][][]string{"a.c": {{"cc", "-I.", "a.c"}}, "b.c": {{"cc", "-I.", "b.c"}}}, nil)
	p.lc.Fix = true

	issues, err := run(t, p, nil)
	require.NoError(t, err)

	rest := applyFixes(t, issues)
	want := map[string][]string{"b.c": {linterName + `: unused include "unused.h"`, linterName + `: missing include "deep.h"`}}
	assert.Equal(t, want, byFile(rest))

	text, err := os.ReadFile(p.path("a.c"))
	require.NoError(t, err)
	assert.Equal(t, "#include \"my.h\"\r\nint f(void) { return my(); }\r\n", string(text))

	issues, err = run(t, p, nil)
	require.NoError(t, err)
	assert.Equal(t, want, byFile(issues))
	assert.Equal(t, issues, applyFixes(t, issues))
}
