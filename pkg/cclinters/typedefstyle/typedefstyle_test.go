package typedefstyle

import (
	"fmt"
	"os"
	"path/filepath"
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
	assert.Equal(t, 31, issues[0].Pos.Column)
}

func TestForbid(t *testing.T) {
	const (
		aStruct  = "typedef struct s { int a; } s_t;"
		aUnion   = "typedef union u { int a; } u_t;"
		anEnum   = "typedef enum e { A } e_t;"
		aPointer = "typedef struct s *s_p;"
	)

	sources := map[string]string{
		config.TypedefStruct: aStruct, config.TypedefUnion: aUnion,
		config.TypedefEnum: anEnum, config.TypedefPointer: aPointer,
	}

	for forbid := range sources {
		src := ""

		for kind, line := range sources {
			src += line
			if kind == forbid {
				src += ` // want "hides"`
			}

			src += "\n"
		}

		checkFile(t, src, forbid)
	}

	checkFile(t, aStruct+aUnion+anEnum+aPointer+"\n")
}

func TestTags(t *testing.T) {
	tests := map[string]config.TypedefStyleSettings{
		"require":   {Require: []string{config.TypedefStruct, config.TypedefUnion, config.TypedefEnum}},
		"samename":  {SameName: true},
		"nokeyword": {NoKeyword: true},
		"keyword":   {Keyword: true},
	}

	for dir, settings := range tests {
		t.Run(dir, func(t *testing.T) {
			analysistest.Run(t, filepath.Join("testdata", dir), New(&settings))
		})
	}
}

func TestRequire_Kinds(t *testing.T) {
	sources := map[string]string{
		config.TypedefStruct: "struct s { int a; } s;",
		config.TypedefUnion:  "union u { int a; } u;",
		config.TypedefEnum:   "enum e { A } e;",
	}

	for require := range sources {
		src := ""

		for kind, line := range sources {
			src += line
			if kind == require {
				src += ` // want "has no typedef"`
			}

			src += "\n"
		}

		checkSettings(t, src, config.TypedefStyleSettings{Require: []string{require}})
	}
}

// TestCombined has a type that must have a typedef and must not.
func TestCombined(t *testing.T) {
	settings := config.TypedefStyleSettings{
		Forbid: []string{config.TypedefStruct}, Require: []string{config.TypedefStruct},
		SameName: true, NoKeyword: true,
	}

	checkSettings(t, `struct a { int a; } x; // want "struct 'a' has no typedef"
typedef struct b { int a; } c; // want "typedef 'c' hides a struct" "typedef 'c' should have the name of struct 'b'"
struct b *b; // want "use the typedef 'c'"
`, settings)
	checkSettings(t, "typedef struct b { int a; } c;\r\nstruct b \\\r\n*b; // want:-1 \"use the typedef 'c'\"\r\n",
		config.TypedefStyleSettings{NoKeyword: true})
}

// TestSplits checks blocks that cut through a declaration. Real runs blank all but one of their
// branches before parsing.
func TestSplits(t *testing.T) {
	const src = `typedef struct a {
#ifdef A
	int a; } a;
#else
	int b; } a;
#endif
#ifdef A
typedef struct b b; struct c {
#else
typedef struct d d; struct c {
#endif
	int c; } c;
struct b { int a; };
struct d { int a; };
struct a *p;
#ifdef __cplusplus
extern "C" {
#endif
struct e { struct a a; };
#ifdef __cplusplus
}
#endif
`

	path := filepath.Join(t.TempDir(), "a.h")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	a := New(&config.TypedefStyleSettings{
		Require: []string{config.TypedefStruct}, SameName: true, NoKeyword: true,
	})
	issues, err := ccanalysis.NewLinter(a).Run(t.Context(), &linter.Context{
		Files:  []string{path},
		Syntax: ccsyntax.Options{SplitConditionals: true, GuessMacros: true},
	})
	require.NoError(t, err)

	var got []string
	for _, i := range issues {
		got = append(got, fmt.Sprintf("%d: %s", i.Pos.Line, i.Text))
	}

	assert.ElementsMatch(t, []string{
		"8: struct 'c' has no typedef",
		"15: use the typedef 'a' instead of 'struct a'",
		"19: struct 'e' has no typedef",
		"19: use the typedef 'a' instead of 'struct a'",
	}, got)
}

func checkFile(t *testing.T, src string, forbid ...string) {
	t.Helper()
	checkSettings(t, src, config.TypedefStyleSettings{Forbid: forbid})
}

func checkSettings(t *testing.T, src string, settings config.TypedefStyleSettings) {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.c"), []byte(src), 0o600))
	analysistest.Run(t, dir, New(&settings))
}
