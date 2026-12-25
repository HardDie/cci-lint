// Package singleexit is the single-exit linter: functions that get a resource, such as memory from
// malloc, and then have several returns. Each return needs the same cleanup, and one of them
// usually lacks it.
//
// It counts the returns that may hold the same resource. The linter follows the statements of a function, and
// knows which local variables are set from the functions in the settings. So these do not count:
//   - returns before the first resource, and in branches that did not get one;
//   - the return after a failed call, as in "if (p == NULL) return", if nothing else is held;
//   - returns after the variable is gone, or its value is stored in something that is not local;
//   - returns after the resource was released for all of the following code. A release right before
//     a return is different: that is the repeated cleanup which one exit avoids.
//
// What a function does with its argument is judged by the name: one with "free" or "close" in it
// releases it, and one with "add" or "push" gives it another owner.
//
// A result counts only if it is stored in a local variable, or if the function gets the address of
// one, as in "load(name, &data)". What is stored in a global variable, in a member or in an object
// that frees it, or is passed on or returned, does not belong to the function.
//
// The end of a function without a return does not count, and neither do the returns of lambdas and
// inner functions. Of the branches of an #if, only the one with the most returns counts.
package singleexit

import (
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "single-exit"

// Node is a node of the syntax tree.
type Node = ccsyntax.Node

// New creates the linter; nil settings mean the defaults.
func New(settings *config.SingleExitSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.SingleExit
	}

	functions := map[string]bool{}
	for _, name := range settings.Functions {
		functions[strings.TrimPrefix(name, "::")] = true
	}

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports functions that allocate or open something and have several returns.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			run(p, functions)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass, functions map[string]bool) {
	// Most files have none of the names, and need no walk over the tree.
	if !mentioned(p, functions) {
		return
	}

	methods := map[string]bool{}
	if p.Lang == ccsyntax.CPP {
		methods = findMethods(p.Tree)
	}

	for _, f := range cfunc.All(p.Tree) {
		w := &walker{
			f: f, functions: functions, methods: methods, cpp: p.Lang == ccsyntax.CPP,
			locals: findLocals(f, p.Lang == ccsyntax.CPP),
			state:  state{}, labels: map[string]state{}, calls: map[int]*resource{}, returns: map[*resource]int{},
		}

		for _, n := range f.Code() {
			w.walk(n)
		}

		if r, count := w.worst(); count > 1 {
			p.Reportf(f.Pos, "function '%s' calls '%s' and has %d returns after that, use one exit",
				f.Name, r.function, count)
		}
	}
}

func mentioned(p *ccanalysis.Pass, functions map[string]bool) bool {
	last := map[string]bool{}
	for name := range functions {
		last[lastPart(name)] = true
	}

	for _, t := range p.Tokens() {
		if t.Kind == ccsyntax.TokenIdent && last[string(p.Src[t.Pos.Offset:t.End])] {
			return true
		}
	}

	return false
}

func lastPart(name string) string { return name[strings.LastIndexByte(name, ':')+1:] }
