package ccsyntax

import "fmt"

// Stats counts problems and functions in one tree.
type Stats struct {
	// Errors is the number of ERROR nodes, nested ones included.
	Errors int
	// Missing is the number of MISSING nodes.
	Missing int
	// ProblemsInConditional counts ERROR and MISSING nodes inside an #if, #ifdef, #elif or #else branch.
	ProblemsInConditional int
	// ProblemsOutsideFunctions counts ERROR and MISSING nodes outside any function_definition.
	ProblemsOutsideFunctions int
	// Functions is the number of function_definition nodes the grammar recognised.
	Functions int
	// FunctionsWithProblems counts functions with any ERROR or MISSING node inside.
	FunctionsWithProblems int
	// ErrorBytes is the size of the source covered by outermost ERROR nodes.
	ErrorBytes int
}

// conditionalKinds are the node kinds of preprocessor conditional branches.
var conditionalKinds = map[string]bool{
	"preproc_if":      true,
	"preproc_ifdef":   true,
	"preproc_elif":    true,
	"preproc_elifdef": true,
	"preproc_else":    true,
}

const functionKind = "function_definition"

// Stats walks the whole tree once and counts problems and functions.
func (t *Tree) Stats() Stats {
	var s Stats

	type scope struct{ inConditional, inFunction, inError bool }

	c := t.ts.RootNode().Walk()
	defer c.Close()

	// stack[i] describes the ancestors of the nodes at depth i.
	stack := []scope{{}}

	for {
		n := c.Node()
		kind := n.Kind()
		sc := stack[len(stack)-1]

		problem := true

		switch {
		case n.IsMissing():
			s.Missing++
		case n.IsError():
			s.Errors++

			if !sc.inError {
				s.ErrorBytes += int(n.EndByte() - n.StartByte())
			}
		default:
			problem = false
		}

		if problem {
			if sc.inConditional {
				s.ProblemsInConditional++
			}

			if !sc.inFunction {
				s.ProblemsOutsideFunctions++
			}
		}

		if kind == functionKind {
			s.Functions++

			if n.HasError() {
				s.FunctionsWithProblems++
			}
		}

		if c.GotoFirstChild() {
			stack = append(stack, scope{
				inConditional: sc.inConditional || conditionalKinds[kind],
				inFunction:    sc.inFunction || kind == functionKind,
				inError:       sc.inError || n.IsError(),
			})

			continue
		}

		for !c.GotoNextSibling() {
			if !c.GotoParent() {
				return s
			}

			stack = stack[:len(stack)-1]
		}
	}
}

// ParseLanguage reads a language name: "c", or "c++" ("cpp", "cxx").
func ParseLanguage(s string) (Language, error) {
	switch s {
	case "c", "C":
		return C, nil
	case "c++", "cpp", "cxx", "C++", "CPP":
		return CPP, nil
	default:
		return 0, fmt.Errorf("unknown language %q, want c or c++", s)
	}
}
