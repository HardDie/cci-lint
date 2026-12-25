// Package ccanalysis is the framework of the native linters, modeled on go/analysis (see ADR 002, 005).
//
// A native linter is an Analyzer. It looks at one file at a time and needs no compiler flags.
package ccanalysis

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
)

// LoadMode is what an Analyzer needs to know about a file.
type LoadMode int

const (
	// LoadTokens gives Pass.Src and Pass.Tokens.
	LoadTokens LoadMode = iota + 1
	// LoadSyntax also gives Pass.Tree. A file is parsed only if an enabled analyzer asks for it.
	LoadSyntax
)

// Analyzer is a native linter.
type Analyzer struct {
	// Name is the linter name.
	Name string
	// Doc is one sentence for "cci-lint linters".
	Doc  string
	Load LoadMode
	// Run checks one file. It is called for several files at once, so it must keep its state in
	// local variables. An error means that the linter itself failed, not that the code is bad.
	Run func(p *Pass) error
	// Inputs are files that Run reads besides the one of the Pass, relative to Pass.BaseDir.
	// Results are cached between runs: they must depend on nothing but the Pass, the settings
	// these files and the answers of Pass.FileExists.
	Inputs []string
}

// Pass is the work of one Analyzer on one file.
type Pass struct {
	// File is the absolute path.
	File string
	Lang ccsyntax.Language
	// BaseDir is the absolute directory that paths in the config are relative to.
	BaseDir string
	// Src is the content. It is shared and must not be changed.
	Src []byte
	// Tree is nil unless the analyzer has LoadSyntax. Prefer Tree.Reliable for walking it:
	// linters stay quiet about code that the parser did not understand.
	Tree *ccsyntax.Tree

	analyzer *Analyzer
	file     *file
	issues   []result.Issue
}

// Tokens returns all tokens of the file, comments included. They are shared and must not be changed.
func (p *Pass) Tokens() []ccsyntax.Token { return p.file.lex() }

// FileExists reports whether there is a file, not a directory, at the path. A relative path starts
// at the directory of File. A cached result is used only while all answers are the same.
func (p *Pass) FileExists(path string) bool {
	path = filepath.FromSlash(path)
	if !filepath.IsAbs(path) {
		path = filepath.Join(filepath.Dir(p.File), path)
	}

	return p.file.exists(path)
}

// Reportf adds an issue at pos.
func (p *Pass) Reportf(pos ccsyntax.Position, format string, args ...any) {
	p.issues = append(p.issues, result.Issue{
		FromLinter: p.analyzer.Name,
		Text:       fmt.Sprintf(format, args...),
		Pos:        result.Position{Filename: p.File, Line: pos.Line, Column: pos.Column},
	})
}

// ReportFix adds an issue at pos with a fix: the bytes from start up to end become newText.
// The fix must be right in all cases, because "run --fix" makes it without asking.
func (p *Pass) ReportFix(pos ccsyntax.Position, start, end int, newText, format string, args ...any) {
	p.Reportf(pos, format, args...)
	p.issues[len(p.issues)-1].Fix = &result.Fix{
		Edits: []result.Edit{{Filename: p.File, Start: start, End: end, NewText: newText}},
	}
}

// file has what the analyzers share. They run one after another, so there are no locks.
type file struct {
	path   string
	lang   ccsyntax.Language
	src    []byte
	lexed  bool
	tokens []ccsyntax.Token
	// probes has the answers of Pass.FileExists by absolute path.
	probes map[string]bool
}

func (f *file) exists(path string) bool {
	found, ok := f.probes[path]
	if !ok {
		if f.probes == nil {
			f.probes = map[string]bool{}
		}

		found = isFile(path)
		f.probes[path] = found
	}

	return found
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func (f *file) lex() []ccsyntax.Token {
	if !f.lexed {
		f.tokens, f.lexed = ccsyntax.Lex(f.lang, f.src), true
	}

	return f.tokens
}

// NewLinter returns the analyzers as one linter for the registry and the runner.
// Its issues carry the names of the analyzers.
func NewLinter(analyzers ...*Analyzer) *Linter { return &Linter{analyzers: analyzers} }

var _ linter.Linter = (*Linter)(nil)
