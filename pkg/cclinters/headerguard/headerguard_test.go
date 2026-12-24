package headerguard

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
)

func TestTestdata(t *testing.T) {
	a := New(nil)
	assert.Equal(t, "header-guard", a.Name)
	analysistest.Run(t, "testdata", a)
}

func run(t *testing.T, style, name, src string) []string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New(&config.HeaderGuardSettings{Style: style})).
		Run(t.Context(), &linter.Context{Files: []string{path}})
	require.NoError(t, err)

	var res []string
	for _, i := range issues {
		res = append(res, fmt.Sprintf("%d:%d %s", i.Pos.Line, i.Pos.Column, i.Text))
	}

	return res
}

func TestAny(t *testing.T) {
	const (
		none  = "1:1 no include guard"
		guard = "#ifndef FOO_H\n#define FOO_H\nint a;\n#endif\n"
	)

	for name, tt := range map[string]struct {
		src  string
		want []string
	}{
		"empty":               {"", nil},
		"only comments":       {"// a\n/* b */\n", nil},
		"plain":               {"/* c */\n" + guard + "// end\n", nil},
		"crlf":                {"#ifndef FOO_H\r\n#define FOO_H\r\nint a;\r\n#endif // FOO_H\r\n", nil},
		"bom":                 {"\xef\xbb\xbf" + guard, nil},
		"with value":          {"#ifndef X_\n#define X_ 1\nint a;\n#endif\n", nil},
		"if not defined":      {"#if !defined(X)\n#define X\nint a;\n#endif\n", nil},
		"if not defined bare": {"# if !defined X\n# define X\nint a;\n#endif\n", nil},
		"pragma once":         {"// c\n#pragma once\nint a;\n", nil},
		"pragma for one compiler": {
			"#if _MSC_VER > 1000\n#pragma once\n#endif\n" + guard, nil,
		},
		"pragma and error outside": {"#pragma pack(1)\n#ifndef __cplusplus\n#error C++ only\n#endif\n" + guard + "#pragma pack()\n", nil},
		"include before define":    {"#ifndef FOO_H\n#include <a.h>\n#define FOO_H\nint a;\n#endif\n", nil},
		"nested and else":          {"#ifndef FOO_H\n#define FOO_H\n#ifdef A\nint a;\n#elif B\nint b;\n#else\nint c;\n#endif\n#endif\n", nil},
		"unterminated":             {"#ifndef FOO_H\n#define FOO_H\nint a;\n", nil},
		"stray endif":              {"#endif\n#pragma once\n#\n", nil},

		"none":              {"int a;\n", []string{none}},
		"only include":      {"#include <a.h>\n", []string{none}},
		"default of macro":  {"#ifndef MAX\n#define MAX 1\n#endif\nint a;\nint b;\nint c;\n", []string{none}},
		"default like name": {"#ifndef FOO_SIZE\n#define FOO_SIZE 1\n#endif\nint a;\nint b;\nint c;\n", []string{none}},
		"platform":          {"#ifndef WIN32\n#define UNIX\nint a;\n#endif\n", []string{none}},
		"platform values":   {"#ifndef WIN32\n#define stricmp strcasecmp\n#define FOO_H\nint a;\n#endif\n", []string{none}},
		"other condition":   {"#if defined(X) && Y\n#define X\nint a;\n#endif\n", []string{none}},
		"ifdef":             {"#ifdef X\n#define X\nint a;\n#endif\n", []string{none}},

		"typo": {
			"#ifndef FOO_H\n#define F00_H\nint a;\n#endif\n",
			[]string{"2:9 '#ifndef FOO_H' is followed by '#define F00_H': the include guard does not work"},
		},
		"typo in other name": {
			"#ifndef __AASMAIN_H\n#define __AASMIAN_H\nint a;\n#endif\n",
			[]string{"2:9 '#ifndef __AASMAIN_H' is followed by '#define __AASMIAN_H': the include guard does not work"},
		},
		"copied": {
			"#ifndef FOO_H\n#define SOMETHING_ELSE_H\nint a;\n#endif\n",
			[]string{"2:9 '#ifndef FOO_H' is followed by '#define SOMETHING_ELSE_H': the include guard does not work"},
		},
		"other define first": {"#ifndef FOO_H\n#define F\n#define FOO_H\nint a;\n#endif\n", nil},
		"no define": {
			"// c\n#ifndef FOO_H\nint a;\n#endif\n",
			[]string{"2:1 '#ifndef FOO_H' has no '#define FOO_H': the include guard does not work"},
		},

		"outside": {
			"#include <a.h>\nint b;\n" + guard + "\nint c;\n#define D\n",
			[]string{"1:1 code before the include guard 'FOO_H'", "8:1 code after the include guard 'FOO_H'"},
		},
		"small guard with the name": {
			"#ifndef FOO_H\n#define FOO_H\n#endif\nint a, b, c, d, e;\n",
			[]string{"4:1 code after the include guard 'FOO_H'"},
		},
		"outside with pragma once": {"#pragma once\n" + guard + "int c;\n", nil},
		"assert.h":                 {guard + "#undef foo\n#ifdef NDEBUG\n#define foo\n#endif\n", nil},
		"jerror.h": {
			"#ifndef MSG\n#ifndef FOO_H\n#define LIST\n#endif\n#endif\n" + guard + "int b;\n", nil,
		},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, run(t, config.HeaderGuardAny, "foo.h", tt.src))
		})
	}
}

func TestRepeated(t *testing.T) {
	for src, repeated := range map[string]bool{
		"X(a, 1)\nX(b, 2)\n":            true,
		"X(a);\nX(b);\n":                true,
		"{1, 2, foo},\n{3, -4, bar},\n": true,
		"{1, 2}\n{3, 4}\n":              true,
		"1.0f, 2.0f,\n\"a\", 'b'\n":     true,
		"A,\nB = 3,\nC\n":               true,
		"#ifndef OP\n#error define OP\n#endif\nint OP(int a);\n#undef OP\n": true,

		"int a;\n":                      false,
		"X(a)\nint a;\n":                false,
		"X(a) { return 1; }\n":          false,
		"X(a, int b;)\n":                false,
		"struct a { int b; };\n":        false,
		"#define A 1\n":                 false,
		"#undef min\nint min(int a);\n": false,
		"#ifdef A\n#undef A\n#define A\n#endif\nint a;\n": false,
	} {
		want := []string{"1:1 no include guard"}
		if repeated {
			want = nil
		}

		assert.Equal(t, want, run(t, config.HeaderGuardAny, "foo.h", src), src)
	}
}

func TestStyle(t *testing.T) {
	const (
		ifndef = "#ifndef FOO_H\n#define FOO_H\nint a;\n#endif\n"
		pragma = "#pragma once\n"
	)

	for _, tt := range []struct{ style, src, want string }{
		{config.HeaderGuardIfndef, ifndef, ""},
		{config.HeaderGuardIfndef, pragma + ifndef, ""},
		{config.HeaderGuardIfndef, pragma + "int a;\n", "1:1 #pragma once instead of an #ifndef include guard"},
		{config.HeaderGuardIfndef, "int a;\n", "1:1 no include guard"},
		{config.HeaderGuardPragmaOnce, pragma + "int a;\n", ""},
		{config.HeaderGuardPragmaOnce, pragma + ifndef, ""},
		{config.HeaderGuardPragmaOnce, ifndef, "1:1 include guard 'FOO_H' instead of #pragma once"},
		{config.HeaderGuardPragmaOnce, "int a;\n", "1:1 no include guard"},
	} {
		var want []string
		if tt.want != "" {
			want = []string{tt.want}
		}

		assert.Equal(t, want, run(t, tt.style, "foo.h", tt.src), tt)
	}
}

func TestOtherFiles(t *testing.T) {
	for _, name := range []string{"a.c", "a.cpp", "a.inl", "a.IPP", "a.tcc"} {
		assert.Empty(t, run(t, config.HeaderGuardAny, name, "int a;\n"), name)
	}

	assert.NotEmpty(t, run(t, config.HeaderGuardAny, "a.HPP", "int a;\n"))
}

func TestSimilar(t *testing.T) {
	assert.True(t, similar("__FOO_BAR_H", "FOO_BRA_H"))
	assert.True(t, similar("AB", "_ab_"))
	assert.False(t, similar("ABC", "ABD"))
	assert.False(t, similar("ENABLE_FOO", "DISABLE_FOO"))
}
