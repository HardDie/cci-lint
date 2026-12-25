package floatliteral

import (
	"bytes"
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
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/result/processors"
)

func TestTestdata(t *testing.T) {
	a := New(nil)
	assert.Equal(t, "float-literal", a.Name)
	analysistest.Run(t, "testdata", a)
}

// fix returns the file after one run with --fix, and the issues before it.
func fix(t *testing.T, s *config.FloatLiteralSettings, src string) (string, []result.Issue) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.cpp")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New(s)).Run(t.Context(), &linter.Context{Files: []string{path}})
	require.NoError(t, err)

	fixer := processors.NewFixer(logutils.NewStderrLog(&bytes.Buffer{}, false))
	_, err = processors.Run(slices.Clone(issues), processors.NewSortResults(), fixer)
	require.NoError(t, err)

	data, err := os.ReadFile(path)
	require.NoError(t, err)

	return string(data), issues
}

func TestSettings(t *testing.T) {
	const src = "a = 1.0 + 1.f + .5;"

	for _, tt := range []struct {
		settings config.FloatLiteralSettings
		columns  []int
	}{
		{config.FloatLiteralSettings{}, nil},
		{config.FloatLiteralSettings{Suffix: true}, []int{5, 17}},
		{config.FloatLiteralSettings{Digits: true}, []int{11, 17}},
		{config.FloatLiteralSettings{Suffix: true, Digits: true}, []int{5, 11, 17}},
	} {
		_, issues := fix(t, &tt.settings, src)

		var columns []int
		for _, i := range issues {
			columns = append(columns, i.Pos.Column)
		}

		assert.Equal(t, tt.columns, columns, "%+v", tt.settings)
	}
}

func TestFix(t *testing.T) {
	digits := &config.FloatLiteralSettings{Digits: true}

	for src, want := range map[string]string{
		"a = 1.;\r\n":             "a = 1.0;\r\n",
		".5f":                     "0.5f",
		"a = -.5 + (float).5L;":   "a = -0.5 + (float)0.5L;",
		"1.e5 0x.8p1 0x1.P1 1'0.": "1.0e5 0x0.8p1 0x1.0P1 1'0.0",
		"/**/.5":                  "/**/0.5",
		"#define A \\\n .5":       "#define A \\\n 0.5",
		// The digit would become a part of the word.
		"return.5f;":       "return.5f;",
		"return\\\n.5f;":   "return\\\n.5f;",
		"return\\\r\n.5f;": "return\\\r\n.5f;",
		// The operator may look at the text.
		"a = 1._km;": "a = 1._km;",
		// A line continuation in the literal.
		"a = 1\\\n.;": "a = 1\\\n.;",
	} {
		got, issues := fix(t, digits, src)
		assert.Equal(t, want, got, "%q", src)
		assert.NotEmpty(t, issues, "%q", src)
	}

	// The suffix is never added, and the issue must not go away with half of a fix.
	const src = "a = 1.0 + 1. + .5;"

	got, issues := fix(t, nil, src)
	assert.Equal(t, src, got)
	assert.Len(t, issues, 3)
}

func TestUnfinishedAssembly(t *testing.T) {
	for _, src := range []string{"__asm", "__asm {", "__asm { 1.0", "asm(1.0"} {
		_, issues := fix(t, nil, src)
		assert.Empty(t, issues, src)
	}
}
