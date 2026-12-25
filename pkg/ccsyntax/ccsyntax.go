// Package ccsyntax parses C and C++ sources into syntax trees.
//
// It wraps tree-sitter (cgo) behind its own types, so analyzers never
// import the tree-sitter bindings directly (ADR 002).
package ccsyntax

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	sitterc "github.com/tree-sitter/tree-sitter-c/bindings/go"
	sittercpp "github.com/tree-sitter/tree-sitter-cpp/bindings/go"
)

// Language is a grammar a file is parsed with.
type Language int

// Supported languages.
const (
	C Language = iota + 1
	CPP
)

func (l Language) String() string {
	switch l {
	case C:
		return "c"
	case CPP:
		return "c++"
	default:
		return fmt.Sprintf("Language(%d)", int(l))
	}
}

var (
	langC   = sitter.NewLanguage(sitterc.Language())
	langCPP = sitter.NewLanguage(sittercpp.Language())
)

func (l Language) grammar() (*sitter.Language, error) {
	switch l {
	case C:
		return langC, nil
	case CPP:
		return langCPP, nil
	default:
		return nil, fmt.Errorf("unknown language %v", l)
	}
}

// langByExt maps lower-case file extensions to a grammar.
// ".h" is parsed as C; Languages overrides that per path.
var langByExt = map[string]Language{
	".c": C, ".h": C,
	".cc": CPP, ".cpp": CPP, ".cxx": CPP, ".c++": CPP,
	".hh": CPP, ".hpp": CPP, ".hxx": CPP, ".h++": CPP,
	".inl": CPP, ".ipp": CPP, ".tcc": CPP,
}

// LanguageForPath picks the grammar by file extension.
func LanguageForPath(path string) (Language, bool) {
	l, ok := langByExt[strings.ToLower(filepath.Ext(path))]
	return l, ok
}

// ProblemKind tells an ERROR node from a MISSING node.
type ProblemKind string

// Problem kinds.
const (
	ProblemError   ProblemKind = "ERROR"
	ProblemMissing ProblemKind = "MISSING"
)

// Problem is one ERROR or MISSING node in a tree.
//
// Line and Column are 1-based; Column counts bytes.
type Problem struct {
	Kind   ProblemKind
	Line   int
	Column int
}

// Tree is a parsed file. Call Close when done.
type Tree struct {
	lang Language
	src  []byte
	ts   *sitter.Tree

	// Filled by Root.
	nodes []flatNode
	kinds *kindTable
	lines []int // offsets of the line starts
}

// Parse parses src with the given grammar.
func Parse(lang Language, src []byte) (*Tree, error) {
	g, err := lang.grammar()
	if err != nil {
		return nil, err
	}

	p := sitter.NewParser()
	defer p.Close()

	if err := p.SetLanguage(g); err != nil {
		return nil, fmt.Errorf("set %v grammar: %w", lang, err)
	}

	ts := p.Parse(src, nil)
	if ts == nil {
		return nil, errors.New("tree-sitter returned no tree")
	}

	return &Tree{lang: lang, src: src, ts: ts}, nil
}

// ParseFile reads path and parses it with the grammar for its extension.
func ParseFile(path string) (*Tree, error) {
	lang, ok := LanguageForPath(path)
	if !ok {
		return nil, fmt.Errorf("%s: not a C or C++ file", path)
	}

	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	t, err := Parse(lang, src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	return t, nil
}

// Close frees the C memory of the tree. Nodes stay valid.
func (t *Tree) Close() {
	if t.ts != nil {
		t.ts.Close()
		t.ts = nil
	}
}

// Language returns the grammar the tree was parsed with.
func (t *Tree) Language() Language { return t.lang }

// Source returns the parsed bytes.
func (t *Tree) Source() []byte { return t.src }

// RootKind returns the kind of the root node, e.g. "translation_unit".
func (t *Tree) RootKind() string { return t.ts.RootNode().Kind() }

// HasError reports whether the tree has any ERROR or MISSING node.
func (t *Tree) HasError() bool { return t.ts.RootNode().HasError() }

// String returns the tree as an S-expression, for tests and debugging.
func (t *Tree) String() string { return t.ts.RootNode().ToSexp() }

// Problems returns every ERROR and MISSING node in source order.
//
// Nested ERROR nodes are each reported.
func (t *Tree) Problems() []Problem {
	root := t.ts.RootNode()
	if !root.HasError() {
		return nil
	}

	var out []Problem

	c := root.Walk()
	defer c.Close()

	for {
		n := c.Node()

		var kind ProblemKind

		switch {
		case n.IsMissing():
			kind = ProblemMissing
		case n.IsError():
			kind = ProblemError
		}

		if kind != "" {
			pos := n.StartPosition()
			out = append(out, Problem{Kind: kind, Line: int(pos.Row) + 1, Column: int(pos.Column) + 1})
		}

		// Skip subtrees without problems.
		if n.HasError() && c.GotoFirstChild() {
			continue
		}

		for !c.GotoNextSibling() {
			if !c.GotoParent() {
				return out
			}
		}
	}
}

// goodFunctions returns the number of functions without a problem inside.
func (t *Tree) goodFunctions() int {
	c := t.ts.RootNode().Walk()
	defer c.Close()

	good := 0

	for {
		n := c.Node()

		isFunction := n.Kind() == "function_definition"
		if isFunction && !n.HasError() {
			good++
		}

		// Functions inside of functions do not matter here.
		if !isFunction && mayHaveFunctions(n.Kind()) && c.GotoFirstChild() {
			continue
		}

		for !c.GotoNextSibling() {
			if !c.GotoParent() {
				return good
			}
		}
	}
}

func mayHaveFunctions(kind string) bool {
	switch kind {
	case "translation_unit", "ERROR", "linkage_specification", "declaration_list", "template_declaration",
		"namespace_definition", "class_specifier", "struct_specifier", "union_specifier", "field_declaration_list",
		"declaration", "field_declaration", "compound_statement", "type_definition":
		return true
	default:
		return strings.HasPrefix(kind, "preproc_")
	}
}

// CountProblems returns the number of ERROR and MISSING nodes.
func (t *Tree) CountProblems() (errs, missing int) {
	for _, p := range t.Problems() {
		switch p.Kind {
		case ProblemError:
			errs++
		case ProblemMissing:
			missing++
		}
	}

	return errs, missing
}
