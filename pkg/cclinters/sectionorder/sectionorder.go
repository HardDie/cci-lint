// Package sectionorder is the section-order linter: includes, constants, types, globals, macros,
// prototypes and functions stand in this or another order in a file.
//
// What counts is what stands at file level, also in extern "C", in a namespace and in #if.
// The branches of #if are read one after another. "struct a { ... } b;" is a global.
//
// Some things may stand anywhere:
//   - macros without a value, include guards and "#define a a";
//   - macros that the file removes with #undef;
//   - macros right before an #include that this file does not use: they are settings of the header.
//     The #include after them may stand anywhere too;
//   - includes of files that are no headers, such as "list.def" and "vector.inl".
//
// To move as little as possible, the largest set of items that is in order stays. The others are
// in the wrong place, except those that can't be moved: a table of functions needs the functions
// above it. Of neighbors of the same section only the first is reported.
package sectionorder

import (
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/ordering"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "section-order"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.SectionOrderSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.SectionOrder
	}

	s := *settings

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Checks the order of includes, constants, types, globals, macros and functions in a file.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			run(p, s)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass, s config.SectionOrderSettings) {
	if len(s.Order) < 2 {
		return
	}

	names := newUses(p)

	items := collect(p, names)
	for i := range items {
		items[i].rank = slices.Index(s.Order, items[i].section)
	}

	items = slices.DeleteFunc(items, func(it item) bool { return it.rank < 0 })

	ranks := make([]int, len(items))
	for i, it := range items {
		ranks[i] = it.rank
	}

	keep := ordering.Keep(ranks, len(s.Order))

	var (
		fixed    = make([]bool, len(items)) // can't be moved
		reported = -1                       // the section of the run that has a report
	)

	for i, it := range items {
		if i > 0 && (keep[i-1] || items[i-1].rank != it.rank) {
			reported = -1
		}

		if keep[i] {
			continue
		}

		where, other := "before", ordering.FirstAbove(ranks[:i], keep, it.rank)
		if other >= 0 {
			fixed[i] = names.needs(items, fixed, other, i)
		} else {
			where, other = "after", ordering.LastBelow(ranks, keep, it.rank)
			fixed[i] = names.neededBefore(items, i, other)
		}

		if fixed[i] || reported == it.rank {
			continue
		}

		reported = it.rank

		what := strings.TrimSuffix(it.section, "s")
		if it.name == "" {
			what = "unnamed " + what
		} else {
			what += " '" + it.name + "'"
		}

		p.Reportf(it.pos, "%s should stand %s the %s", what, where, items[other].section)
	}
}
