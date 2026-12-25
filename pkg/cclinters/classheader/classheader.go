// Package classheader is the class-header linter: class definitions have the standard header
// comment of the id Software style above them (ADR 010).
//
//	/*
//	===============================================================================
//
//	  Description
//
//	===============================================================================
//	*/
//
// The rulers can have any length from four "=". The style does not ask for the class name, so the
// text is not checked. Other declarations can stand between the header and the class, but no
// function definition: a header there belongs to the function.
//
// A header that does not name the first class below it describes a group, and covers the classes
// that follow, up to a function definition or the next header.
//
// Not checked are structs, forward declarations, and classes in classes, functions and typedefs.
package classheader

import (
	"regexp"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/blockheader"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// Name is the linter name.
const Name = "class-header"

// New creates the linter.
func New() *ccanalysis.Analyzer {
	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Checks that classes start with the standard header comment.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			run(p)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass) {
	var (
		headers = blockheader.New(p)
		// taken is the offset up to which headers belong to earlier functions and classes.
		taken int
	)

	p.Tree.Root().Inspect(func(n ccsyntax.Node) bool {
		switch n.Kind() {
		case "function_definition":
			taken = n.Pos().Offset
			return false
		case "type_definition", "struct_specifier", "union_specifier":
			return false
		case "class_specifier":
		default:
			return true
		}

		if n.Field("body").IsZero() {
			return false
		}

		var (
			name  = n.Field("name")
			start = blockheader.Start(n)
			h     = headers.Last(start)
		)

		if h != nil && h.Start >= taken {
			if names(h, name.Text()) {
				taken = start
			}

			return false
		}

		if name.IsZero() || n.HasProblem() || inError(n) {
			return false
		}

		if _, other := headers.Above(start); other {
			p.Reportf(name.Pos(), "comment above class '%s' is not a standard header comment", name.Text())
		} else {
			p.Reportf(name.Pos(), "class '%s' has no header comment", name.Text())
		}

		return false
	})
}

// inError reports whether the parser did not understand the code around n.
func inError(n ccsyntax.Node) bool {
	for p := n.Parent(); !p.IsZero(); p = p.Parent() {
		if p.Kind() == "ERROR" {
			return true
		}
	}

	return false
}

var word = regexp.MustCompile(`\w+`)

func names(h *blockheader.Header, class string) bool {
	for _, w := range word.FindAllString(strings.Join(h.Lines, "\n"), -1) {
		if w == class {
			return true
		}
	}

	return false
}
