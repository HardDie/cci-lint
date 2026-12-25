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
	keep := inOrder(items, len(s.Order))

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

		where, other := "before", firstAbove(items[:i], keep, it.rank)
		if other >= 0 {
			fixed[i] = names.needs(items, fixed, other, i)
		} else {
			where, other = "after", lastBelow(items, keep, it.rank)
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

// inOrder marks the largest set of items that is in order. Of equal ones it takes the one that
// ends first, so that the later items are the wrong ones.
func inOrder(items []item, ranks int) []bool {
	var (
		size = make([]int, len(items)) // of the best set that ends with the item
		prev = make([]int, len(items))
		last = make([]int, ranks) // the end of the best set for each rank
		keep = make([]bool, len(items))
	)

	for r := range last {
		last[r] = -1
	}

	best := func(ranks []int) int {
		res := -1

		for _, i := range ranks {
			if i >= 0 && (res < 0 || size[i] > size[res] || size[i] == size[res] && i < res) {
				res = i
			}
		}

		return res
	}

	for i, it := range items {
		prev[i], size[i] = best(last[:it.rank+1]), 1
		if prev[i] >= 0 {
			size[i] += size[prev[i]]
		}

		last[it.rank] = i
	}

	for i := best(last); i >= 0; i = prev[i] {
		keep[i] = true
	}

	return keep
}

// firstAbove returns the first item that stays and belongs below rank, or -1.
func firstAbove(items []item, keep []bool, rank int) int {
	for i, it := range items {
		if keep[i] && it.rank > rank {
			return i
		}
	}

	return -1
}

// lastBelow returns the last item that stays and belongs above rank.
func lastBelow(items []item, keep []bool, rank int) int {
	for i, it := range slices.Backward(items) {
		if keep[i] && it.rank < rank {
			return i
		}
	}

	return -1
}
