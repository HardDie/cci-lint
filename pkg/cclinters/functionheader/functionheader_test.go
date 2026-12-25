package functionheader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
)

func TestFunctionHeader(t *testing.T) {
	for _, i := range analysistest.Run(t, "testdata", New(nil)) {
		assert.Equal(t, Name, i.FromLinter)
	}
}

func TestCRLF(t *testing.T) {
	src, err := os.ReadFile("testdata/a.cpp")
	require.NoError(t, err)

	text := strings.ReplaceAll(string(src), "\r\n", "\n")
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.cpp"), []byte(strings.ReplaceAll(text, "\n", "\r\n")), 0o600))

	assert.NotEmpty(t, analysistest.Run(t, dir, New(nil)))
}

func TestMinLines(t *testing.T) {
	const src = `void Two() {
	a();
	b();
}

void Three() { // want "function 'Three' has no header comment"
	a();
	b();
	c();
}

/*
====
Wrong
====
*/
void Short() { } // want "names 'Wrong'"
`

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.cpp"), []byte(src), 0o600))
	analysistest.Run(t, dir, New(&config.FunctionHeaderSettings{MinLines: 3}))
}

func TestFind(t *testing.T) {
	tests := []struct {
		function, line string
		want           bool
	}{
		{"f", "f", true},
		{"f", "int *f( void )", true},
		{"f", "ff", false},
		{"f", "g, f", true},
		{"A::f", "f", true},
		{"A::f", "A :: f", true},
		{"A::f", "ns::A::f", true},
		{"A::f", "B::f", false},
		{"A::f", "B::f and A::f", true},
		{"A<int>::f", "A<T>::f", true},
		{"A<B<int>>::f", "A::f", true},
		{"f<int>", "f", true},
		{"A::A", "A::~A", false},
		{"A::~A", "A::A", false},
		{"A::~A", "~A", true},
		{"A::operator==", "A::operator ==", true},
		{"operator<<", "operator<<", true},
		{"A::operator const char *", "A::operator const char*", true},
		{"A::operator ns::B", "A::operator ns::B", true},
	}

	for _, tt := range tests {
		_, ok := parseName(tt.function).find(normalize(tt.line))
		assert.Equal(t, tt.want, ok, "%s in %q", tt.function, tt.line)
	}
}

func TestTitle(t *testing.T) {
	for line, want := range map[string]string{
		"Foo":                     "Foo",
		"idFoo::Bar()":            "idFoo::Bar",
		"void Foo( int a )":       "Foo",
		"idFoo::~idFoo":           "idFoo::~idFoo",
		"idFoo::operator==":       "idFoo::operator==",
		"SOUND":                   "",
		"Sound system":            "",
		"Returns the value of a.": "",
		"":                        "",
	} {
		assert.Equal(t, want, title([]string{line}), line)
	}

	assert.Empty(t, title(nil))
}
