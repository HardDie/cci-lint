package doxygen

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

// check returns the issues as "line: text".
func check(t *testing.T, name, src string, s config.DoxygenSettings, opts ccsyntax.Options) []string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New(&s)).Run(t.Context(), &linter.Context{Files: []string{path}, Syntax: opts})
	require.NoError(t, err)

	got := []string{}
	for _, issue := range issues {
		got = append(got, fmt.Sprintf("%d: %s", issue.Pos.Line, issue.Text))
	}

	return got
}

const (
	headerSrc = `/** Doc. */
void a(void);
void b(void);
static int c(void) { return 0; }
/** Doc. */
static int d(void) { return 0; }
inline int e(void) { return 0; }
/** Doc. */
inline int f(void);
`
	sourceSrc = `/** Doc. */
void a(void) { /** Doc. */ }
void b(void) { }
static void c(void) { }
/** Doc. */
static void d(void);
static void d(void) { }
void e(void);
int main(void) { return 0; }
`
	classSrc = `class A {
	/** Doc. */
	void a();
	/** Doc. */
	virtual void b() = 0;
	/** Doc. */
	void c();
	void d() override;
	void e();
};
inline void A::c() {}
void A::d() {}
void A::e() {}
template <class T> class B {
	/** Doc. */
	void a();
};
namespace {
void h() {}
}
`
)

func TestSettings(t *testing.T) {
	const (
		missing = "function '%s' has no Doxygen comment"
		header  = "Doxygen comment of '%s' belongs to its declaration in the header"
		source  = "Doxygen comment of '%s' belongs to its definition in the source"
		body    = "Doxygen comment in the body of function '%s'"
	)

	issue := func(line int, format, name string) string { return fmt.Sprintf("%d: "+format, line, name) }

	tests := []struct {
		functions, place string
		bodies           bool
		file, src        string
		want             []string
	}{
		{"extern", "header", true, "a.h", headerSrc, []string{issue(3, missing, "b"), issue(7, missing, "e")}},
		{"all", "header", true, "a.h", headerSrc, []string{issue(3, missing, "b"), issue(4, missing, "c"), issue(7, missing, "e")}},
		{"extern", "source", true, "a.h", headerSrc, []string{issue(1, source, "a"), issue(7, missing, "e")}},
		{"extern", "any", true, "a.h", headerSrc, []string{issue(3, missing, "b"), issue(7, missing, "e")}},
		{"none", "header", true, "a.h", headerSrc, []string{}},

		{"extern", "header", true, "a.c", sourceSrc, []string{issue(1, header, "a"), issue(2, body, "a")}},
		{"extern", "header", false, "a.c", sourceSrc, []string{issue(1, header, "a")}},
		{"all", "header", false, "a.c", sourceSrc, []string{issue(1, header, "a"), issue(4, missing, "c")}},
		{"extern", "source", false, "a.c", sourceSrc, []string{issue(3, missing, "b"), issue(9, missing, "main")}},
		{"all", "any", false, "a.c", sourceSrc, []string{issue(4, missing, "c")}},
		{"extern", "any", false, "a.c", sourceSrc, []string{}},
		{"none", "header", true, "a.c", sourceSrc, []string{issue(2, body, "a")}},

		{"extern", "source", false, "a.hpp", classSrc, []string{issue(2, source, "a"), issue(13, missing, "A::e")}},
		{"all", "header", false, "a.hpp", classSrc, []string{issue(9, missing, "e"), issue(19, missing, "h")}},
	}

	for _, tt := range tests {
		for _, eol := range []string{"\n", "\r\n"} {
			t.Run(fmt.Sprintf("%s %s %s %q", tt.functions, tt.place, tt.file, eol), func(t *testing.T) {
				s := config.DoxygenSettings{Functions: tt.functions, Place: tt.place, Bodies: tt.bodies}
				got := check(t, tt.file, strings.ReplaceAll(tt.src, "\n", eol), s, ccsyntax.Options{})
				assert.ElementsMatch(t, tt.want, got)
			})
		}
	}
}

// TestConditionals checks #if in and around a declaration, with and without the help for the parser.
func TestConditionals(t *testing.T) {
	all := config.DoxygenSettings{Functions: config.DoxygenAll, Place: config.DoxygenSource, Bodies: true}

	tests := []struct {
		name, src string
		want      []string
	}{
		{"signature", "/** Doc. */\n#ifdef A\nint f(int a)\n#else\nint f(void)\n#endif\n{\nreturn 0;\n}\n", nil},
		{"return type", "/** Doc. */\n#ifdef A\nstatic\n#endif\nint f(void)\n{\nreturn 0;\n}\n", nil},
		{"nested", "/** Doc. */\n#if A\n#if B\nint g;\n#else\nint h;\n#endif\n#else\nint f(void) { return 0; }\n#endif\n", nil},
		{"comments", "#ifdef A\n/** Doc. */\n#else\n/** Other. */\n#endif\nint f(void) { return 0; }\n", nil},
		{"unmatched", "/** Doc. */\n#else\nint f(void) { return 0; }\n", []string{"3: function 'f' has no Doxygen comment"}},
	}

	for _, tt := range tests {
		for _, help := range []bool{false, true} {
			t.Run(fmt.Sprint(tt.name, help), func(t *testing.T) {
				got := check(t, "a.c", tt.src, all, ccsyntax.Options{SplitConditionals: help, GuessMacros: help})
				assert.ElementsMatch(t, tt.want, got)
			})
		}
	}
}
