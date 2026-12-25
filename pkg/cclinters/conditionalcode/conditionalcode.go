// Package conditionalcode is the conditional-code linter: #if, #ifdef and #ifndef in the bodies
// of functions and in the lists of enums.
//
// One report is for one block, from #if to #endif: neither #elif and #else nor the blocks inside
// of it are reported again. The condition does not matter, "#if 0" counts too.
//
// Lambdas and local classes belong to the function around them. A block counts only if all of it
// is between the braces. So not reported are blocks around functions, in a signature or in an
// initializer list of a constructor, and blocks that also have the closing brace.
package conditionalcode

import (
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "conditional-code"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.ConditionalCodeSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.ConditionalCode
	}

	s := *settings

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports #if in functions and enums.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			run(p, s)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass, s config.ConditionalCodeSettings) {
	// The tree does not have all directives: some are blanked before parsing.
	blocks := conditionals(ccsyntax.Directives(p.Tokens(), p.Src))
	if len(blocks) == 0 {
		return
	}

	var (
		places   = findPlaces(p.Tree, s)
		reported int // the end of the last reported block
	)

	for _, b := range blocks {
		if b.end <= reported {
			continue
		}

		if in := innermost(places, b); in != nil {
			p.Reportf(b.directive.Hash.Pos, "#%s in %s", b.directive.Name, in.what)
			reported = b.end
		}
	}
}

// block is a conditional from its "#if" to the "#" of its #endif.
type block struct {
	directive  ccsyntax.Directive
	start, end int
}

// conditionals returns the blocks in source order, outer ones first. Those without #endif are
// left out.
func conditionals(directives []ccsyntax.Directive) []block {
	var (
		all  []block
		open []int // indexes in all
	)

	for _, d := range directives {
		offset := d.Hash.Pos.Offset

		switch d.Name {
		case "if", "ifdef", "ifndef":
			open = append(open, len(all))
			all = append(all, block{directive: d, start: offset})
		case "endif":
			if len(open) > 0 {
				all[open[len(open)-1]].end = offset
				open = open[:len(open)-1]
			}
		}
	}

	res := all[:0]

	for _, b := range all {
		if b.end > 0 {
			res = append(res, b)
		}
	}

	return res
}

// place is the code between the braces of a function or an enum.
type place struct {
	what       string
	start, end int
}

func findPlaces(tree *ccsyntax.Tree, s config.ConditionalCodeSettings) []place {
	var res []place

	if s.Functions {
		for _, f := range cfunc.All(tree) {
			start := f.Body
			if block := f.Body.Field("body"); !block.IsZero() {
				start = block // of a function try block, which may have initializers before it
			}

			res = append(res, place{"function '" + f.Name + "'", start.Pos().Offset, f.Body.End().Offset})
		}
	}

	if s.Enums {
		tree.Reliable(func(n ccsyntax.Node) {
			list := n.Field("body")
			if list.IsZero() {
				return
			}

			what := "an enum"
			if name := n.Field("name"); !name.IsZero() {
				what = "enum '" + strings.Join(strings.Fields(name.Text()), " ") + "'"
			}

			res = append(res, place{what, list.Pos().Offset, list.End().Offset})
		}, "enum_specifier")
	}

	return res
}

// innermost returns the smallest place around b, or nil.
func innermost(places []place, b block) *place {
	var res *place

	for i := range places {
		in := &places[i]
		if in.start < b.start && b.end < in.end && (res == nil || in.start > res.start) {
			res = in
		}
	}

	return res
}
