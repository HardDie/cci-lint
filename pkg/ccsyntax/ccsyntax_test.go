package ccsyntax

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLanguageForPath(t *testing.T) {
	cases := map[string]Language{
		"a.c":       C,
		"a.h":       C,
		"dir/A.C":   C,
		"a.cpp":     CPP,
		"a.cc":      CPP,
		"a.hpp":     CPP,
		"a.inl":     CPP,
		"x/y/z.cxx": CPP,
	}
	for path, want := range cases {
		got, ok := LanguageForPath(path)
		assert.True(t, ok, path)
		assert.Equal(t, want, got, path)
	}

	_, ok := LanguageForPath("a.go")
	assert.False(t, ok)
}

func TestParseCleanC(t *testing.T) {
	src := []byte(`#include <stdio.h>

static int add(int a, int b) {
	return a + b;
}

int main(void) {
#ifdef DEBUG
	printf("debug\n");
#else
	printf("release\n");
#endif
	printf("%d\n", add(1, 2));
	return 0;
}
`)

	tree, err := Parse(C, src)
	require.NoError(t, err)
	defer tree.Close()

	assert.Equal(t, C, tree.Language())
	assert.Equal(t, "translation_unit", tree.RootKind())
	assert.False(t, tree.HasError())
	assert.Empty(t, tree.Problems())
	assert.Contains(t, tree.String(), "function_definition")
}

func TestParseCleanCPP(t *testing.T) {
	src := []byte(`namespace demo {

template <typename T>
class Box {
public:
	explicit Box(T v) : v_(v) {}
	T get() const { return v_; }
private:
	T v_;
};

}  // namespace demo

auto twice = [](int x) { return x * 2; };
`)

	tree, err := Parse(CPP, src)
	require.NoError(t, err)
	defer tree.Close()

	assert.False(t, tree.HasError())
	assert.Empty(t, tree.Problems())
	assert.Contains(t, tree.String(), "template_declaration")
}

func TestParseMissingSemicolon(t *testing.T) {
	src := []byte("int f(void) {\n\treturn 1\n}\n")

	tree, err := Parse(C, src)
	require.NoError(t, err)
	defer tree.Close()

	assert.True(t, tree.HasError())

	errs, missing := tree.CountProblems()
	assert.Equal(t, 0, errs)
	assert.Equal(t, 1, missing)
	assert.Equal(t, []Problem{{Kind: ProblemMissing, Line: 2, Column: 10}}, tree.Problems())
}

func TestParseErrorNode(t *testing.T) {
	src := []byte("int ok(void) { return 0; }\n\nint bad(void) { int x = ; @@ }\n")

	tree, err := Parse(C, src)
	require.NoError(t, err)
	defer tree.Close()

	errs, _ := tree.CountProblems()
	assert.Positive(t, errs)

	for _, p := range tree.Problems() {
		assert.Equal(t, 3, p.Line, "problem outside the broken function: %+v", p)
	}
}

func TestParseCPPAsCFails(t *testing.T) {
	src := []byte("template <typename T> T id(T x) { return x; }\n")

	c, err := Parse(C, src)
	require.NoError(t, err)
	defer c.Close()
	assert.True(t, c.HasError())

	cpp, err := Parse(CPP, src)
	require.NoError(t, err)
	defer cpp.Close()
	assert.False(t, cpp.HasError())
}

// tree-sitter parses inactive #if branches too, so junk there is an ERROR.
func TestParseInactiveBranchJunk(t *testing.T) {
	src := []byte("int f(void) {\n#if 0\n\tbroken(\n#endif\n\treturn 0;\n}\n")

	tree, err := Parse(C, src)
	require.NoError(t, err)
	defer tree.Close()

	assert.True(t, tree.HasError())
}

func TestParseUnknownLanguage(t *testing.T) {
	_, err := Parse(Language(0), []byte("int x;"))
	require.Error(t, err)
}

func TestParseFile(t *testing.T) {
	dir := t.TempDir()

	cpp := filepath.Join(dir, "a.cpp")
	require.NoError(t, os.WriteFile(cpp, []byte("struct S { int f() { return 1; } };\n"), 0o600))

	tree, err := ParseFile(cpp)
	require.NoError(t, err)
	defer tree.Close()
	assert.Equal(t, CPP, tree.Language())
	assert.False(t, tree.HasError())

	_, err = ParseFile(filepath.Join(dir, "a.txt"))
	require.Error(t, err)

	_, err = ParseFile(filepath.Join(dir, "missing.c"))
	require.Error(t, err)
}

func TestParseConcurrent(t *testing.T) {
	src := []byte("int f(int a) { return a; }\n")

	const n = 16

	errs := make([]error, n)
	broken := make([]bool, n)

	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			tree, err := Parse(C, src)
			if err != nil {
				errs[i] = err
				return
			}
			defer tree.Close()
			broken[i] = tree.HasError()
		})
	}
	wg.Wait()

	for i := range n {
		require.NoError(t, errs[i])
		assert.False(t, broken[i])
	}
}
