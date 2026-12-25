package sectionorder

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
)

func TestDefaults(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(nil))

	require.NotEmpty(t, issues)
	assert.Equal(t, Name, issues[0].FromLinter)
}

// lint returns the issues as "line:column: text", parsed as in a real run.
func lint(t *testing.T, name, src string, order ...string) []string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New(&config.SectionOrderSettings{Order: order})).Run(t.Context(), &linter.Context{
		Files: []string{path}, Syntax: ccsyntax.Options{SplitConditionals: true, GuessMacros: true},
	})
	require.NoError(t, err)

	var got []string
	for _, issue := range issues {
		got = append(got, fmt.Sprintf("%d:%d: %s", issue.Pos.Line, issue.Pos.Column, issue.Text))
	}

	return got
}

func TestOrder(t *testing.T) {
	const src = "int f(void) { return 0; }\nint f(void);\n#define M(a) a\nint g;\nstruct s { int a; };\n#define C 1\n#include <a.h>\n"

	reversed := []string{
		config.SectionFunctions, config.SectionPrototypes, config.SectionMacros, config.SectionGlobals,
		config.SectionTypes, config.SectionConstants, config.SectionIncludes,
	}

	assert.Empty(t, lint(t, "a.c", src))
	assert.Empty(t, lint(t, "a.c", src, config.SectionIncludes))
	assert.Empty(t, lint(t, "a.c", src, reversed...))

	assert.Equal(t, []string{"2:5: prototype 'f' should stand before the functions"},
		lint(t, "a.c", src, config.SectionPrototypes, config.SectionFunctions))
	assert.Equal(t, []string{"5:8: type 's' should stand before the macros"},
		lint(t, "a.c", src, config.SectionTypes, config.SectionMacros))
	assert.Equal(t, []string{"4:5: global 'g' should stand before the macros", "5:8: type 's' should stand before the macros"},
		lint(t, "a.c", src, config.SectionTypes, config.SectionGlobals, config.SectionMacros))
}

func TestContinuationsAndCRLF(t *testing.T) {
	src := strings.ReplaceAll("int a;\nint b;\n#define \\\n  LONG \\\n  1\n", "\n", "\r\n")

	assert.Equal(t, []string{"4:3: constant 'LONG' should stand before the globals"},
		lint(t, "a.c", src, config.SectionConstants, config.SectionGlobals))
}

// TestConditionals checks blocks around declarations, and those that cut through one.
func TestConditionals(t *testing.T) {
	order := []string{
		config.SectionIncludes, config.SectionConstants, config.SectionTypes,
		config.SectionGlobals, config.SectionFunctions,
	}

	tests := []struct {
		name, src string
		want      []string
	}{
		{
			"branches in source order", "#if A\nint a;\nint b;\n#elif B\nstruct s { int m; };\n#else\nint c;\n#endif\n",
			[]string{"5:8: type 's' should stand before the globals"},
		},
		{
			"two signatures", "#ifdef A\nint f(int a) {\n#else\nint f(void) {\n#endif\n#define IN 1\nint x;\nreturn 0;\n}\nint y;\n",
			[]string{"10:5: global 'y' should stand before the functions"},
		},
		{
			"guard with defined", "#if !defined(A_H)\n#define A_H 1\nstruct s { int a; };\n#include <a.h>\n#endif\n",
			[]string{"4:10: include 'a.h' should stand before the types"},
		},
		{
			"extern C in blocks", "#ifdef __cplusplus\nextern \"C\" {\n#endif\nint a;\nint b;\nstruct s { int m; };\n#ifdef __cplusplus\n}\n#endif\n",
			[]string{"6:8: type 's' should stand before the globals"},
		},
		{
			"constant in #if", "#define A 1\n#if A\n#include <a.h>\n#include <b.h>\n#endif\n",
			nil,
		},
		{
			"macro for parameters", "int f(void) { return 0; }\nextern int g PROTO((int a));\nint h;\n",
			[]string{"3:5: global 'h' should stand before the functions"},
		},
		{"broken code", "int a;\nstruct s { int ( };\n#include\n#define\n", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, lint(t, "a.h", tt.src, order...))
		})
	}
}
