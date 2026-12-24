package ccanalysis

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/cclinters/cppcheck"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
)

func analyzer(name string, load LoadMode, run func(*Pass) error) *Analyzer {
	return &Analyzer{Name: name, Doc: name + " doc", Load: load, Run: run}
}

func TestLinter_Run(t *testing.T) {
	dir := t.TempDir()
	file := func(name, src string) string {
		p := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(p, []byte(src), 0o600))

		return p
	}

	files := []string{file("a.c", "int a;\n"), file("b.h", "int b;\n"), file("c.txt", "int c;\n"), filepath.Join(dir, "gone.c")}

	var (
		log   bytes.Buffer
		first = map[string]*ccsyntax.Token{}
	)

	tokens := analyzer("tokens", LoadTokens, func(p *Pass) error {
		assert.Nil(t, p.Tree)

		tok := p.Tokens()[1]
		p.Reportf(tok.Pos, "%s in %v", tok.Text(p.Src), p.Lang)

		return nil
	})
	syntax := analyzer("syntax", LoadSyntax, func(p *Pass) error {
		require.NotNil(t, p.Tree)

		if filepath.Base(p.File) == "a.c" {
			return errors.New("boom")
		}

		p.Reportf(p.Tree.Root().Pos(), "%s", p.Tree.Root().Kind())

		return nil
	})
	panics := analyzer("panics", LoadTokens, func(p *Pass) error {
		if filepath.Base(p.File) == "b.h" {
			_ = *first["nothing"]
		}

		return nil
	})

	lc := &linter.Context{
		Files: files, Languages: ccsyntax.Languages{Header: ccsyntax.CPP}, Log: logutils.NewStderrLog(&log, true),
	}
	issues, err := NewLinter(tokens, syntax, panics).Run(t.Context(), lc)

	require.ErrorContains(t, err, files[0]+": syntax: boom")
	require.ErrorContains(t, err, files[1]+": panics: panic: ")
	require.ErrorIs(t, err, os.ErrNotExist)
	assert.Contains(t, log.String(), "ccanalysis_test.go", "the stack is logged")

	at := func(linter, text, file string, col int) result.Issue {
		return result.Issue{FromLinter: linter, Text: text, Pos: result.Position{Filename: file, Line: 1, Column: col}}
	}

	assert.Equal(t, []result.Issue{
		at("tokens", "a in c", files[0], 5),
		at("tokens", "b in c++", files[1], 5), at("syntax", "translation_unit", files[1], 1),
		at("tokens", "c in c", files[2], 5), at("syntax", "translation_unit", files[2], 1),
	}, issues)
}

func TestMerge(t *testing.T) {
	a := linter.NewConfig(NewLinter(analyzer("a", LoadTokens, nil)))
	b := linter.NewConfig(NewLinter(analyzer("b", LoadTokens, nil)))
	tool := linter.NewConfig(cppcheck.New(nil))

	assert.Equal(t, "a", a.Name())
	assert.Equal(t, "a doc", a.Linter.Desc())

	got := Merge([]*linter.Config{a, tool, b})
	require.Len(t, got, 2)
	assert.Same(t, tool, got[0])
	assert.Equal(t, "native", got[1].Name())
	assert.NotEmpty(t, got[1].Linter.Desc())
	assert.Len(t, got[1].Linter.(*Linter).analyzers, 2)

	assert.Equal(t, []*linter.Config{tool}, Merge([]*linter.Config{tool}))
}
