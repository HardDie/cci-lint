// Package functionheader is the function-header linter: function definitions start with the
// standard header comment of the id Software style (ADR 010).
//
//	/*
//	====================
//	idFoo::Bar
//
//	  Description
//	====================
//	*/
//
// The rulers can have any length from four "=". The name can be with or without its scope, return
// type and parameters. A description is not required. A header may name several functions that
// follow it; overloads need only one.
//
// Not checked are header files, where the style's own code mostly has bare inline functions,
// functions in class bodies and in functions, and what looks like a macro: TEST( a, b ) { }.
package functionheader

import (
	"path/filepath"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/blockheader"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "function-header"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.FunctionHeaderSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.FunctionHeader
	}

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Checks that functions start with the standard header comment.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			run(p, settings.MinLines)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass, minLines int) {
	switch strings.ToLower(filepath.Ext(p.File)) {
	case ".c", ".cc", ".cpp", ".cxx", ".c++":
	default:
		return
	}

	headers := blockheader.New(p)

	for _, f := range cfunc.All(p.Tree) {
		if !isChecked(p, f) {
			continue
		}

		var (
			name         = parseName(f.Name)
			start        = blockheader.Start(f.Body.Parent())
			above, other = headers.Above(start)
		)

		if above != nil && name.isIn(above.Lines) {
			continue
		}

		// The header can be further up: before static variables or before a group of functions.
		if last := headers.Last(start); last != nil && name.isTitleIn(last.Lines) {
			continue
		}

		if above != nil {
			if wrong := title(above.Lines); wrong != "" {
				p.Reportf(f.Pos, "header comment names '%s' instead of function '%s'", wrong, f.Name)
				continue
			}
		}

		switch {
		case lines(f) < minLines:
		case other:
			p.Reportf(f.Pos, "comment above function '%s' is not a standard header comment", f.Name)
		case above != nil:
			p.Reportf(f.Pos, "header comment does not name function '%s'", f.Name)
		default:
			p.Reportf(f.Pos, "function '%s' has no header comment", f.Name)
		}
	}
}

// isChecked leaves out functions in classes and functions, and those that a macro makes.
func isChecked(p *ccanalysis.Pass, f *cfunc.Func) bool {
	def := f.Body.Parent()

	for n := def.Parent(); !n.IsZero(); n = n.Parent() {
		switch n.Kind() {
		case "field_declaration_list", "compound_statement", "function_definition":
			return false
		}
	}

	// Without a type, C++ allows only members of classes, which have a scope here.
	if p.Lang == ccsyntax.CPP && def.Field("type").IsZero() && !strings.Contains(f.Name, "::") && !strings.HasPrefix(f.Name, "operator") {
		return false
	}

	return strings.ToUpper(f.Name) != f.Name || strings.ToLower(f.Name) == f.Name
}

// lines counts the lines between the braces.
func lines(f *cfunc.Func) int {
	open := f.Body
	if open.Kind() == "try_statement" {
		open = open.Field("body")
	}

	return max(0, f.Body.End().Line-open.Pos().Line-1)
}
