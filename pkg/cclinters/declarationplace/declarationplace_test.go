package declarationplace

import (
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
	"github.com/HardDie/cci-lint/pkg/result"
)

func TestDefaults(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New(nil))

	require.NotEmpty(t, issues)
	assert.Equal(t, Name, issues[0].FromLinter)
}

func TestNever(t *testing.T) {
	analysistest.Run(t, "testdata/never", New(&config.DeclarationPlaceSettings{HeaderBodies: config.HeaderBodiesNever}))
}

func TestStaticInline(t *testing.T) {
	for _, mode := range []string{config.HeaderBodiesAny, config.HeaderBodiesInline} {
		analysistest.Run(t, "testdata/static", New(&config.DeclarationPlaceSettings{HeaderBodies: mode, StaticInline: true}))
	}

	never := New(&config.DeclarationPlaceSettings{HeaderBodies: config.HeaderBodiesNever, StaticInline: true})
	issues, err := lint(t, "a.h", "inline int f(void) { return 1; }\n", never)
	require.NoError(t, err)
	require.Len(t, issues, 1, "one issue per function")
	assert.Contains(t, issues[0].Text, "move it to a source")

	issues, err = lint(t, "a.h", "#define FAST inline\nFAST int f(void) { return 1; }\nstatic FAST int g(void) { return 1; }\n",
		New(&config.DeclarationPlaceSettings{HeaderBodies: config.HeaderBodiesInline, StaticInline: true}))
	require.NoError(t, err)
	require.Len(t, issues, 1, "macros of the file")
	assert.Contains(t, issues[0].Text, "'f'")
}

func TestMainFile(t *testing.T) {
	analysistest.Run(t, "testdata/main", New(&config.DeclarationPlaceSettings{
		HeaderBodies: config.HeaderBodiesAny, MainFile: `^main\.c`,
	}))
}

// lint runs with the parser options of real runs, which analysistest does not set.
func lint(t *testing.T, name, src string, a *ccanalysis.Analyzer) ([]result.Issue, error) {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	return ccanalysis.NewLinter(a).Run(t.Context(), &linter.Context{
		Files: []string{path}, Syntax: ccsyntax.Options{SplitConditionals: true, GuessMacros: true},
	})
}

func TestOff(t *testing.T) {
	a := New(&config.DeclarationPlaceSettings{HeaderBodies: config.HeaderBodiesAny})

	for _, name := range []string{"a.h", "a.c"} {
		issues, err := lint(t, name, "extern int f(void);\nint main(void) { return 0; }\n", a)
		require.NoError(t, err)
		assert.Empty(t, issues, name)
	}
}

func TestBadRegex(t *testing.T) {
	a := New(&config.DeclarationPlaceSettings{HeaderBodies: config.HeaderBodiesInline, SourceExtern: true, MainFile: "("})

	issues, err := lint(t, "a.c", "extern int f(void);\n", a)
	require.ErrorContains(t, err, "main-file: ")
	assert.Len(t, issues, 1)

	issues, err = lint(t, "a.c", "extern int f(void);\n", a)
	require.NoError(t, err, "the error is returned once")
	assert.Len(t, issues, 1)
}

func TestSplits(t *testing.T) {
	tests := []struct {
		name, file, src string
		want            []string // names of functions
	}{
		{"CRLF", "a.h", "static int\r\nf(void)\r\n{\r\n}\r\n#define A static \\\r\n inline\r\nA int g(void) { }\r\n", []string{"f"}},
		{
			"extern C around the header", "a.h",
			"#ifdef __cplusplus\nextern \"C\" {\n#endif\nint f(void) { }\nstatic inline int g(void) { }\n#ifdef __cplusplus\n}\n#endif\n",
			[]string{"f"},
		},
		{"inline in one branch", "a.h", "#ifdef A\ninline int f(int a) {\n#else\nint f(void) {\n#endif\n}\nint g(void) { }\n", []string{"g"}},
		{"macros", "a.h", "ID_INLINE static int f(void) { }\nEXPORT void API g(void) { }\n", []string{"g"}},
		{
			"macros that are not inline", "a.h",
			"#define LOCAL static\nLOCAL int f(void) { }\nstatic NOINLINE int g(void) { }\n",
			[]string{"f", "g"},
		},
		{"macro in a source", "a.c", "extern API int f(void);\n", []string{"f"}},
		{"stray endif and brace", "a.h", "#endif\n}\nint f(void) { }\n", []string{"f"}},
		{
			"C++ in a header read as C", "a.h",
			"class A : public B {\npublic:\n\tint f() { return 1; }\n};\ntemplate <class T> int g(T a) { return 1; }\n",
			nil,
		},
		{
			"class with unknown macros read as C", "a.h",
			"class A : public B {\npublic:\n\tA();\n\tvirtual ~A();\n\tint f() { return 1; }\n\tint g() const { return 1; }\n};\nint h(void) { }\n",
			[]string{"h"},
		},
		{"class without an end", "a.h", "int f(void) { }\nclass A : public B {\nA();\nint g() { return 1; }\n", []string{"f"}},
		{"extern in a branch", "a.c", "#ifdef A\nextern int f(int a\n#else\nextern int f(void\n#endif\n);\n", []string{"f"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issues, err := lint(t, tt.file, tt.src, New(nil))
			require.NoError(t, err)

			var got []string
			for _, issue := range issues {
				got = append(got, strings.Split(issue.Text, "'")[1])
			}

			assert.Equal(t, tt.want, got)
		})
	}
}
