//go:build integration

package clangtidy

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/tools"
	"github.com/HardDie/cci-lint/pkg/tools/tooltest"
)

const nullDeref = "int NAME(void) {\n  int *p = 0;\n  return *p;\n}\n"

func realContext(t *testing.T, dir string, files []string, entries ...compdb.Entry) *linter.Context {
	t.Helper()

	lc := newContext(t, dir, files, entries...)
	lc.Tools = map[string]tools.Program{toolName: tooltest.Program(t, toolName)}

	return lc
}

func gcc(dir string, args ...string) compdb.Entry {
	return compdb.Entry{Directory: dir, File: args[len(args)-1], Arguments: append([]string{"gcc"}, args...)}
}

type found struct {
	linter, file string
	line         int
}

func summary(issues []result.Issue) []found {
	var res []found
	for _, i := range issues {
		res = append(res, found{i.FromLinter, filepath.Base(i.Pos.Filename), i.Pos.Line})
	}

	return res
}

func TestIntegration_Database(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "with space")
	build := filepath.Join(dir, "build")

	header := write(t, filepath.Join(dir, "inc", "h.h"), "#pragma once\nstatic "+nullDeref)
	a := write(t, filepath.Join(dir, "a.c"), "#include \"h.h\"\nint a(int x) {\n  int unused;\n  return NAME() + 1 / (x - x);\n}\n")
	bad := write(t, filepath.Join(dir, "bad.c"), "int b(void) { return nope; }\n")
	two := write(t, filepath.Join(dir, "two.c"), "#ifdef A\n"+nullDeref+"#else\n"+nullDeref+"#endif\n")
	sys := write(t, filepath.Join(dir, "sys.c"), "#include <s.h>\nint s(void) { return 0; }\n")
	write(t, filepath.Join(dir, "sys", "s.h"), "static "+nullDeref)
	write(t, filepath.Join(build, "x"), "")

	var log bytes.Buffer

	lc := realContext(t, dir, []string{a, bad, header, sys, two},
		gcc(build, "-Wall", "-Werror", "-fno-ipa-sra", "-Wno-maybe-uninitialized", "-fdiagnostics-color=always",
			"-I../inc", "-c", "-o", "a.o", "../a.c"),
		gcc(build, "-c", "../bad.c"),
		gcc(build, "-isystem", "../sys", "-c", "../sys.c"),
		gcc(build, "-DA", "-c", "../two.c"),
		gcc(dir, "-c", "two.c"),
	)
	lc.Log = logutils.NewStderrLog(&log, true)

	issues, err := New(nil).Run(t.Context(), lc)
	require.NoError(t, err)

	got := summary(issues)
	assert.Contains(t, got, found{"clang-tidy", "h.h", 4})
	assert.Contains(t, got, found{"typecheck", "bad.c", 1})
	assert.Contains(t, got, found{"clang-tidy", "two.c", 4}, "first entry")
	assert.Contains(t, got, found{"clang-tidy", "two.c", 9}, "second entry, other directory")

	for _, i := range issues {
		assert.NotContains(t, i.Text, "clang-diagnostic-")
		assert.NotContains(t, i.Text, "unused")
		assert.NotContains(t, i.Pos.Filename, "sys")
	}

	assert.Contains(t, log.String(), "'-fno-ipa-sra'")
}

// Only the compiler that wrote a precompiled header can read it; the plain header is there too.
func TestIntegration_PrecompiledHeader(t *testing.T) {
	dir := t.TempDir()
	file := write(t, filepath.Join(dir, "a.c"), "int g(int *p) { return SIZE + *p; }\n")
	write(t, filepath.Join(dir, "all.h"), "#define SIZE 1\n")
	write(t, filepath.Join(dir, "all.h.gch"), "written by some other compiler")

	lc := realContext(t, dir, []string{file}, compdb.Entry{
		Directory: dir, File: "a.c", Arguments: []string{"cc", "-include", "all.h", "-c", "a.c"},
	})

	issues, err := New(nil).Run(t.Context(), lc)
	require.NoError(t, err)
	assert.Empty(t, issues)
}

func TestIntegration_HeaderAsMainFile(t *testing.T) {
	dir := t.TempDir()
	header := write(t, filepath.Join(dir, "h.h"), "#pragma once\nstatic "+nullDeref)

	issues, err := New(nil).Run(t.Context(), realContext(t, dir, []string{header}))
	require.NoError(t, err)
	assert.Equal(t, []found{{"clang-tidy", "h.h", 4}}, summary(issues))
}

func TestIntegration_ConfigFiles(t *testing.T) {
	const elseAfterReturn = "int f(int a) {\n  if (a) return 1;\n  else return 2;\n}\n"

	header := "static " + elseAfterReturn
	elseIssues := []found{{"clang-tidy", "h.h", 3}}

	for name, tt := range map[string]struct {
		tidy     string
		settings config.ClangTidySettings
		want     []found
		err      string
	}{
		"defaults": {},
		"HeaderFilterRegex and WarningsAsErrors": {
			tidy: "Checks: '-*,readability-else-after-return'\nHeaderFilterRegex: 'none'\nWarningsAsErrors: '*'\nUseColor: true\n",
			want: elseIssues,
		},
		"ExcludeHeaderFilterRegex": {
			tidy: "Checks: '-*,readability-else-after-return'\nExcludeHeaderFilterRegex: 'h\\.h$'\n",
		},
		"nothing enabled": {tidy: "Checks: '-*'\n"},
		"no Checks key, settings": {
			tidy: "FormatStyle: none\n", settings: config.ClangTidySettings{Checks: []string{"readability-else-after-return"}},
			want: elseIssues,
		},
		"settings win": {
			tidy:     "Checks: '-*,readability-else-after-return'\n",
			settings: config.ClangTidySettings{Checks: []string{"-readability-*"}},
		},
		"config-file": {
			tidy: "Checks: '-*'\n", settings: config.ClangTidySettings{ConfigFile: "other.yml"}, want: elseIssues,
		},
		"broken": {
			tidy: "Bogus: 1\n", settings: config.ClangTidySettings{Checks: []string{"bugprone-*"}}, err: "unknown key 'Bogus'",
		},
		"broken config-file": {settings: config.ClangTidySettings{ConfigFile: "broken.yml"}, err: "unknown key 'Bogus'"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			files := []string{
				write(t, filepath.Join(dir, "a.c"), "#include \"h.h\"\nint a(void) { return f(1); }\n"),
				write(t, filepath.Join(dir, "h.h"), header),
			}
			write(t, filepath.Join(dir, "other.yml"), "Checks: '-*,readability-else-after-return'\n")
			write(t, filepath.Join(dir, "broken.yml"), "Bogus: 1\n")

			if tt.tidy != "" {
				write(t, filepath.Join(dir, configName), tt.tidy)
			}

			issues, err := New(&tt.settings).Run(t.Context(), realContext(t, dir, files))
			if tt.err != "" {
				require.ErrorContains(t, err, tt.err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, summary(issues))
		})
	}
}

func TestIntegration_ErrorsAreNotHidden(t *testing.T) {
	dir := t.TempDir()
	file := write(t, filepath.Join(dir, "a.c"), "int f(void) { return g(3); }\n#include <s.h>\n")
	other := write(t, filepath.Join(dir, "b.c"), "#include <s.h>\n")
	write(t, filepath.Join(dir, "sys", "s.h"), "#include \"gone.h\"\n")

	issues, err := New(nil).Run(t.Context(), realContext(t, dir, []string{file, other},
		gcc(dir, "-isystem", "sys", "-c", "a.c"), gcc(dir, "-isystem", "sys", "-c", "b.c")))
	require.NoError(t, err)
	assert.Equal(t, []found{{"typecheck", "a.c", 1}, {"typecheck", "b.c", 1}}, summary(issues))
	assert.Contains(t, issues[0].Text, "(-Wimplicit-function-declaration)")
	assert.Contains(t, issues[1].Text, "'gone.h' file not found")
}

func TestIntegration_Fix(t *testing.T) {
	const checks = "-*,modernize-use-nullptr,readability-braces-around-statements,readability-redundant-member-init"

	dir := filepath.Join(t.TempDir(), "with späce")
	header := write(t, filepath.Join(dir, "h.h"), "#pragma once\n#include <stddef.h>\ninline void *q() { return 0; }\n")
	a := write(t, filepath.Join(dir, "a.cpp"), "#include \"h.h\"\r\n// \xe9\r\nvoid f();\r\n"+
		"int *g(int a, int b) {\r\n\tif (a)\r\n\t\tif (b) f();\r\n\treturn NULL;\r\n}\r\n"+
		"struct A { A(); int x; };\r\nstruct B { A a, b; B() : a(), b() {} };\r\n")
	b := write(t, filepath.Join(dir, "b.cpp"), "#include \"h.h\"\nint *p = 0;\n")
	bad := write(t, filepath.Join(dir, "bad.cpp"), "int *p = 0;\nint x = nope;\n")
	badText := read(t, bad)

	lc := realContext(t, dir, []string{a, b, bad, header})
	lc.Fix = true

	l := New(&config.ClangTidySettings{Checks: []string{checks}})

	run := func() []result.Issue {
		issues, err := l.Run(t.Context(), lc)
		require.NoError(t, err)

		return issues
	}

	before := run()
	assert.Contains(t, read(t, b), "p = 0", "the tool itself writes nothing")

	// The inner braces end where the outer ones do, so they need another run.
	left := applyFixes(t, before)
	assert.Equal(t, []found{
		{"clang-tidy", "a.cpp", 6}, {"clang-tidy", "a.cpp", 11}, {"clang-tidy", "a.cpp", 11},
		{"clang-tidy", "bad.cpp", 1}, {"typecheck", "bad.cpp", 2},
	}, summary(left))
	assert.Equal(t, summary(left), summary(run()), "found again where the fixer moved them")

	left = applyFixes(t, run())
	text := read(t, a)
	assert.Contains(t, text, "\tif (a) {\r\n\t\tif (b) { f();\r\n}\r\n}\r\n\treturn nullptr;\r\n")
	assert.Contains(t, text, "// \xe9\r\n")
	assert.Contains(t, text, "B() : a(), b() {}", "clang-tidy leaves the commas to a formatter")
	assert.Equal(t, "#include \"h.h\"\nint *p = nullptr;\n", read(t, b))
	assert.Contains(t, read(t, header), "return nullptr;")
	assert.Equal(t, badText, read(t, bad))

	after := run()
	assert.Equal(t, summary(left), summary(after))
	assert.Len(t, applyFixes(t, after), len(after))
	assert.Equal(t, text, read(t, a))
}
