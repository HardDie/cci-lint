package analysistest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/result"
)

// numbers reports each number literal.
var numbers = &ccanalysis.Analyzer{Name: "numbers", Load: ccanalysis.LoadTokens, Run: func(p *ccanalysis.Pass) error {
	for _, tok := range p.Tokens() {
		if tok.Kind == ccsyntax.TokenNumber {
			p.Reportf(tok.Pos, "number %s", tok.Text(p.Src))
		}
	}

	return nil
}}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	write := func(name, src string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600))
	}

	write("a.c", "int a = 1; // want \"number 1\"\nint b = 2 + 3; /* want `^number 2$` \"3\" */\n")
	write("b.hpp", "int c = 4;\n// want:-1 \"4\"\n/*\n want:+2 \"5\"\n*/\nint d = 5;\n")
	write("notes.txt", "1")

	issues := Run(t, dir, numbers)
	require.Len(t, issues, 5)
	assert.Equal(t, result.Issue{
		FromLinter: "numbers", Text: "number 1", Pos: result.Position{Filename: "a.c", Line: 1, Column: 9},
	}, issues[0])

	assert.Len(t, Run(t, dir, numbers, "a.c"), 3)
}

func TestCompare(t *testing.T) {
	issues := []result.Issue{{Text: "x", Pos: result.Position{Line: 1, Column: 2}}}

	assert.Equal(t, []string{"a.c:1:2: unexpected issue: x"}, compare("a.c", []byte("int a;"), issues))
	assert.Equal(t, []string{`a.c:1: no issue matching "x"`}, compare("a.c", []byte(`// want "x" "x"`), issues))
	assert.Equal(t, []string{`a.c:2: no issue matching "x"`}, compare("a.c", []byte("\n// want \"x\""), nil))
	assert.Len(t, compare("a.c", []byte(`// want "(" "\q"`), nil), 2)
	assert.Empty(t, compare("a.c", []byte(`// we want that; char *s = "want \"x\"";`), nil))
}
