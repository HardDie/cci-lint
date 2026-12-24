// Package nestingdepth is the nesting-depth linter: control statements that are nested too deep.
//
// if, for, while, do, switch and try are one level each, and so is their else or catch.
// "else if" stays on the level of its if. Plain blocks and a function try block are no level.
// A lambda is no level either, but what is in it counts on from the level it is at.
package nestingdepth

import (
	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "nesting-depth"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.NestingDepthSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.NestingDepth
	}

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports functions with deeply nested control statements.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			for _, f := range cfunc.All(p.Tree) {
				w := &walker{f: f, max: settings.Max}
				for _, n := range f.Code() {
					w.children(n, 0)
				}

				if w.deepest > settings.Max {
					p.Reportf(w.first.Pos(), "function '%s' has control statements nested %d deep, max is %d",
						f.Name, w.deepest, settings.Max)
				}
			}

			return nil
		},
	}
}

type walker struct {
	f       *cfunc.Func
	max     int
	deepest int
	// first is the first statement deeper than max.
	first cfunc.Node
}

// children visits what is in n; depth is that of n.
func (w *walker) children(n cfunc.Node, depth int) {
	if elseIf := w.f.ElseIf(n); !elseIf.IsZero() {
		w.children(elseIf, depth)
		return
	}

	for c := range w.f.Children(n) {
		if !isControl(c) {
			w.children(c, depth)
			continue
		}

		if depth+1 > w.max && w.first.IsZero() {
			w.first = c
		}

		w.deepest = max(w.deepest, depth+1)
		w.children(c, depth+1)
	}
}

func isControl(n cfunc.Node) bool {
	switch n.Kind() {
	case "if_statement", "for_statement", "for_range_loop", "while_statement", "do_statement",
		"switch_statement", "try_statement", "seh_try_statement":
		return true
	default:
		return false
	}
}
