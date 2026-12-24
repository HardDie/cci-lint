package ccsyntax

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func stats(t *testing.T, lang Language, src string) Stats {
	t.Helper()

	tree, err := Parse(lang, []byte(src))
	require.NoError(t, err)
	defer tree.Close()

	return tree.Stats()
}

func TestStatsClean(t *testing.T) {
	s := stats(t, C, "int a(void) { return 0; }\nint b(void) { return 1; }\n")
	assert.Equal(t, Stats{Functions: 2}, s)
}

func TestStatsBrokenFunction(t *testing.T) {
	s := stats(t, C, "int ok(void) { return 0; }\n\nint bad(void) {\n\treturn 1\n}\n")

	assert.Equal(t, 2, s.Functions)
	assert.Equal(t, 1, s.FunctionsWithProblems)
	assert.Equal(t, 1, s.Missing)
	assert.Zero(t, s.ProblemsOutsideFunctions)
	assert.Zero(t, s.ProblemsInConditional)
}

func TestStatsMatchesCountProblems(t *testing.T) {
	src := "int ok(void) { return 0; }\n@@ $$\nint bad(void) { int x = ; @@ }\n"

	tree, err := Parse(C, []byte(src))
	require.NoError(t, err)
	defer tree.Close()

	errs, missing := tree.CountProblems()
	s := tree.Stats()

	assert.Equal(t, errs, s.Errors)
	assert.Equal(t, missing, s.Missing)
	assert.Positive(t, s.ProblemsOutsideFunctions)
	assert.Positive(t, s.ErrorBytes)
	assert.Less(t, s.ErrorBytes, len(src))
}

func TestStatsInConditional(t *testing.T) {
	s := stats(t, C, "int f(void) {\n#if 0\n\tbroken(\n#endif\n\treturn 0;\n}\n")

	assert.Positive(t, s.Errors+s.Missing)
	assert.Equal(t, s.Errors+s.Missing, s.ProblemsInConditional)
}

func TestStatsCPPMethods(t *testing.T) {
	s := stats(t, CPP, "namespace n {\nclass A {\n\tint f() { return 1; }\n};\nint A2::g() { return 2; }\n}\n")
	assert.Equal(t, 2, s.Functions)
	assert.Zero(t, s.FunctionsWithProblems)
}

func TestParseLanguage(t *testing.T) {
	for in, want := range map[string]Language{"c": C, "C": C, "c++": CPP, "cpp": CPP, "cxx": CPP} {
		got, err := ParseLanguage(in)
		require.NoError(t, err, in)
		assert.Equal(t, want, got, in)
	}

	_, err := ParseLanguage("go")
	require.Error(t, err)
}
