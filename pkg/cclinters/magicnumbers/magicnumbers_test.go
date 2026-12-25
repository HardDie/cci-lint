package magicnumbers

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
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
)

func TestTestdata(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(nil))

	require.NotEmpty(t, issues)
	assert.Equal(t, Name, issues[0].FromLinter)
	assert.Nil(t, issues[0].Fix)

	seen := map[string]bool{}

	for _, i := range issues {
		key := fmt.Sprintf("%s:%d:%d", i.Pos.Filename, i.Pos.Line, i.Pos.Column)
		assert.False(t, seen[key], "two issues for one number: %s", key)
		seen[key] = true
	}
}

func lint(t *testing.T, s config.MagicNumbersSettings, src string) []string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.c")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New(&s)).Run(t.Context(), &linter.Context{Files: []string{path}})
	require.NoError(t, err)

	var got []string
	for _, i := range issues {
		got = append(got, fmt.Sprintf("%d:%d %s", i.Pos.Line, i.Pos.Column, i.Text))
	}

	return got
}

func TestChecks(t *testing.T) {
	src := `int f(int a, int *b) {
	f(50, b);
	b[50]++;
	a = 50;
	switch (a) { case 50: break; }
	if (a > 50) { }
	a += 50;
	return 50;
}
`
	all := config.NewDefault().Linters.Settings.MagicNumbers.Checks
	require.Len(t, where, len(all))

	// The default order is the one of the lines in src.
	for i, check := range all {
		got := lint(t, config.MagicNumbersSettings{Checks: []string{check}}, src)
		require.NotEmpty(t, got, check)

		for _, text := range got {
			assert.Contains(t, text, "magic number 50 in "+where[check]+",")
			assert.True(t, strings.HasPrefix(text, fmt.Sprintf("%d:", i+2)), "%s: %s", check, text)
		}

		assert.Len(t, got, 1, check)
	}

	assert.Empty(t, lint(t, config.MagicNumbersSettings{}, src))
}

func TestIgnoreNumbers(t *testing.T) {
	src := "void f(double a) {\n\ta = 255;\n\ta = -0xFF;\n\ta = 255.0f;\n\ta = 0.1f;\n\ta = 1;\n}\n"

	got := lint(t, config.MagicNumbersSettings{Checks: []string{config.MagicAssign}, IgnoreNumbers: []float64{255, 0.1}}, src)
	assert.Equal(t, []string{"6:6 magic number 1 in an assignment, make it a constant"}, got)
}

func TestParse(t *testing.T) {
	for text, want := range map[string]float64{
		"10": 10, "010": 8, "0x10": 16, "0b11": 3, "1'000": 1000, "0xFFu": 255, "10ull": 10, "7i64": 7, "7ui8": 7,
		"1.5f": 1.5, "1.5L": 1.5, "1e3": 1000, "0x1p3": 8, "-5": 5, "0x1F": 31, "2.": 2, "5z": 5,
	} {
		got, ok := parse(text)
		assert.True(t, ok, text)
		assert.InDelta(t, want, got, 0, text)
	}

	for _, text := range []string{"", "0xZ", "1x2", "08a"} {
		_, ok := parse(text)
		assert.False(t, ok, text)
	}
}
