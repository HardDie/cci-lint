package bannedapi

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
)

func check(t *testing.T, settings *config.BannedAPISettings, files map[string]string) ([]result.Issue, error) {
	t.Helper()

	dir := t.TempDir()

	var paths []string

	for name, src := range files {
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

		paths = append(paths, path)
	}

	slices.Sort(paths)

	return ccanalysis.NewLinter(New(settings)).Run(t.Context(), &linter.Context{Files: paths, BaseDir: dir})
}

func texts(issues []result.Issue) []string {
	var res []string
	for _, i := range issues {
		res = append(res, i.Text)
	}

	return res
}

func TestDefault(t *testing.T) {
	a := New(nil)
	assert.Equal(t, "banned-api", a.Name)
	analysistest.Run(t, "testdata", a)
}

func TestDefaultFunctions(t *testing.T) {
	assert.True(t, slices.IsSortedFunc(DefaultFunctions, func(a, b config.BannedFunction) int {
		if a.Name < b.Name {
			return -1
		}

		return 1
	}))

	for _, f := range DefaultFunctions {
		assert.NotEmpty(t, f.Message, f.Name)
	}
}

func TestFunctions(t *testing.T) {
	const src = "void f() { gets(a); alloca(1); ::ns :: make<int>(1); make(1); std::rand(); rand(); strcpy(a, b); }\n"

	functions := []config.BannedFunction{
		{Name: "gets", Message: "ask Bob"}, {Name: "strcpy"}, {Name: "alloca"}, {Name: ""},
		{Name: "::ns::make", Message: "no"}, {Name: "std::rand", Message: "use <random>"},
	}

	issues, err := check(t, &config.BannedAPISettings{UseDefault: true, Functions: functions}, map[string]string{"a.cpp": src})
	require.NoError(t, err)
	assert.Equal(t, []string{
		"call of banned function 'gets': ask Bob",
		"call of banned function 'alloca'",
		"call of banned function '::ns::make': no",
		"call of banned function 'std::rand': use <random>",
		"call of banned function 'strcpy': use snprintf, or memcpy with a length check",
	}, texts(issues))
	assert.Equal(t, 12, issues[0].Pos.Column)

	issues, err = check(t, &config.BannedAPISettings{Functions: functions[:1]}, map[string]string{"a.cpp": src})
	require.NoError(t, err)
	assert.Len(t, issues, 1)
}

// A C++ header may be read as C.
func TestCPPAsC(t *testing.T) {
	issues, err := check(t, nil, map[string]string{"a.h": "inline void f() { my::gets(a); }\ninline void g() { gets(a); }\n"})
	require.NoError(t, err)
	require.Len(t, issues, 1)
	assert.Equal(t, 2, issues[0].Pos.Line)
}

func TestIncludes(t *testing.T) {
	settings := &config.BannedAPISettings{Includes: []config.BannedInclude{
		{Path: `^malloc\.h$`, Message: "use stdlib.h"}, {Path: `^old/`}, {Path: `malloc`},
	}}

	issues, err := check(t, settings, map[string]string{
		"a.c": "#include <malloc.h>\n# include \"old/x.h\"\n#include <sys/malloc.h>\n#include <stdio.h>\n#include MALLOC\n#include\n// #include <malloc.h>\n",
	})
	require.NoError(t, err)
	assert.Equal(t, []string{
		"include of banned header 'malloc.h': use stdlib.h",
		"include of banned header 'old/x.h'",
		"include of banned header 'sys/malloc.h'",
	}, texts(issues))
	assert.Equal(t, 10, issues[0].Pos.Column)
}

func TestBadRegex(t *testing.T) {
	settings := &config.BannedAPISettings{Includes: []config.BannedInclude{{Path: "("}, {Path: "malloc"}}}

	issues, err := check(t, settings, map[string]string{"a.c": "#include <malloc.h>\n", "b.c": "#include <malloc.h>\n"})
	require.ErrorContains(t, err, "includes: error parsing regexp")

	joined, ok := err.(interface{ Unwrap() []error })
	if ok {
		assert.Len(t, joined.Unwrap(), 1, "only one file fails")
	}

	assert.Len(t, issues, 2)
}

func TestIdentifiers(t *testing.T) {
	analysistest.Run(t, "testdata/identifiers", New(&config.BannedAPISettings{
		UseDefault: true,
		Identifiers: []config.BannedIdentifier{
			{Pattern: `^UINT[124]$`, Message: "use the types of stdint.h"},
			{Pattern: `^UINT4(_HEADER)?$`},
			{Pattern: `^TRUE$`},
			{Pattern: `^__FUNCTION__$`, Message: "use __func__"},
			{Pattern: `is_not_`},
			{Pattern: `^(goto|gets|strcpy)$`},
		},
	}))
}

func TestIdentifierPlaces(t *testing.T) {
	settings := &config.BannedAPISettings{
		Functions:   []config.BannedFunction{{Name: "ns::make"}},
		Identifiers: []config.BannedIdentifier{{Pattern: "^make$"}, {Pattern: "BOOL"}},
	}

	issues, err := check(t, settings, map[string]string{
		"a.cpp": "void f() { ns::make<int>(1); make(1); }\r\nMY_BO\\\r\nOL a;\r\n",
	})
	require.NoError(t, err)
	assert.Equal(t, []string{
		"call of banned function 'ns::make'",
		"use of banned name 'make'",
		"use of banned name 'MY_BOOL'",
	}, texts(issues))
	assert.Equal(t, 30, issues[1].Pos.Column)
	assert.Equal(t, 2, issues[2].Pos.Line)
}

func TestBadIdentifierRegex(t *testing.T) {
	settings := &config.BannedAPISettings{
		Includes:    []config.BannedInclude{{Path: "("}},
		Identifiers: []config.BannedIdentifier{{Pattern: "["}, {Pattern: "BOOL"}},
	}

	issues, err := check(t, settings, map[string]string{"a.c": "BOOL a;\n"})
	require.ErrorContains(t, err, "includes: error parsing regexp")
	require.ErrorContains(t, err, "identifiers: error parsing regexp")
	assert.Len(t, issues, 1)
}
