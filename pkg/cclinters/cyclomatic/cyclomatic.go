// Package cyclomatic is the cyclomatic linter: functions with too many paths.
//
// The complexity is 1, plus 1 for each if, for, while, do, case, catch, ?:, && and ||.
// "default" and "else" add nothing. All branches of an #if in the function are counted, because it
// is not known which one is compiled; the #if itself adds nothing. Macros are not expanded.
// Lambdas belong to the function around them, functions of local classes do not.
package cyclomatic

import (
	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "cyclomatic"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.ComplexitySettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.Cyclomatic
	}

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports functions with a high cyclomatic complexity.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			for _, f := range cfunc.All(p.Tree) {
				if n := complexity(f); n > settings.Max {
					p.Reportf(f.Pos, "function '%s' has cyclomatic complexity %d, max is %d", f.Name, n, settings.Max)
				}
			}

			return nil
		},
	}
}

func complexity(f *cfunc.Func) int {
	total := 1

	var walk func(n cfunc.Node)

	walk = func(n cfunc.Node) {
		if isBranch(n) {
			total++
		}

		for c := range f.Children(n) {
			walk(c)
		}
	}

	for _, n := range f.Code() {
		walk(n)
	}

	return total
}

func isBranch(n cfunc.Node) bool {
	switch n.Kind() {
	case "if_statement", "for_statement", "for_range_loop", "while_statement", "do_statement",
		"catch_clause", "seh_except_clause", "conditional_expression":
		return true
	case "case_statement":
		return !n.Field("value").IsZero() // not for "default"
	case "binary_expression":
		return cfunc.LogicalOp(n) != ""
	default:
		return false
	}
}
