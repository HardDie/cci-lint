// Package memberorder is the member-order linter: friends, access levels, and variables and methods
// in a fixed order.
//
// Only variables and methods count. Types, using, static_assert and macros may stand anywhere,
// because other members may need them first. Macro sections such as "signals:" and "public slots:"
// have no place in the order.
package memberorder

import (
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "member-order"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.MemberOrderSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.MemberOrder
	}

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Checks the order of class members.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			if p.Lang != ccsyntax.CPP {
				return nil
			}

			p.Tree.Root().Inspect(func(n node) bool {
				if k := n.Kind(); k == kindClass || k == kindStruct {
					checkClass(p, settings, n)
				}

				return true
			})

			return nil
		},
	}
}

func checkClass(p *ccanalysis.Pass, settings *config.MemberOrderSettings, class node) {
	body := class.Field("body")
	if body.IsZero() || !strings.HasSuffix(body.Text(), "}") || inError(class) {
		return
	}

	c := &checker{settings: settings, name: className(class), varsReported: map[int]bool{}}

	st := state{level: "private", section: body.Pos().Offset}
	if class.Kind() == kindStruct {
		st.level = "public"
	}

	if _, ok := c.members(body, st); !ok {
		return
	}

	for _, i := range c.issues {
		p.Reportf(i.pos, i.format, i.args...)
	}
}

type issue struct {
	pos    ccsyntax.Position
	format string
	args   []any
}

// checker checks one class. It keeps the issues until it knows that all members are understood.
type checker struct {
	settings *config.MemberOrderSettings
	name     string
	issues   []issue

	friendReported bool
	accessReported bool
	// varsReported has the sections with an issue about variables and methods.
	varsReported map[int]bool
}

// state is what stands before a member. Each branch of an #if has its own.
type state struct {
	// level is "public" and so on, or "" in a macro section or if #if branches differ.
	level string
	// section tells sections apart. One more "public:" in a public section does not start a new one.
	section int
	// label is where the section starts; zero at the start of the class.
	label ccsyntax.Position
	// member is the first variable or method of the class.
	member string
	// method and variable are the first ones of the section.
	method, variable string
	// last is the level that comes last in the wanted order, of those with members so far.
	last string
}

func (s *state) open(level string, label ccsyntax.Position) {
	if level != "" && level == s.level {
		return
	}

	s.level, s.label, s.section = level, label, label.Offset
	s.method, s.variable = "", ""
}

// members checks what is directly in n: a class body or a branch of an #if.
// It returns false if there is something that the parser did not understand.
func (c *checker) members(n node, st state) (state, bool) {
	condition := n.Field("condition")
	afterLabel := false // between "public" and its colon

	for m := range n.Children() {
		if !m.IsNamed() {
			afterLabel = afterLabel && m.Kind() != ":"
			continue
		}

		switch m.Kind() {
		case "access_specifier":
			st.open(m.Text(), m.Pos())

			afterLabel = true

			continue
		case "ERROR":
			switch {
			case afterLabel && word.MatchString(m.Text()), macroLabel.MatchString(m.Text()):
				st.open("", m.Pos())
			default:
				return st, false
			}

			continue
		case "preproc_if", "preproc_ifdef":
			var ok bool
			if st, ok = c.conditional(m, st); !ok {
				return st, false
			}

			continue
		case "preproc_else", "preproc_elif", "preproc_elifdef":
			continue // conditional visits them
		}

		if m == condition {
			continue
		}

		kind, name := c.classify(m)
		switch kind {
		case unclear:
			return st, false
		case friend:
			c.friend(m, &st)
		case variable, constant, method:
			c.member(kind, name, &st)
		}
	}

	return st, true
}

// conditional checks the branches of an #if, each as if the others were not there.
func (c *checker) conditional(n node, before state) (state, bool) {
	var (
		ends    []state
		hasElse bool
	)

	for !n.IsZero() {
		hasElse = n.Kind() == "preproc_else"

		if n.Field("condition").Text() != "0" { // #if 0 is no code
			end, ok := c.members(n, before)
			if !ok {
				return before, false
			}

			ends = append(ends, end)
		}

		n = n.Field("alternative")
	}

	if !hasElse || len(ends) == 0 {
		ends = append(ends, before)
	}

	merged := ends[0]
	for _, e := range ends[1:] {
		merged = c.merge(merged, e)
	}

	return merged, true
}

// merge returns the state after two branches: what is in one of them is before the next members.
func (c *checker) merge(a, b state) state {
	if a.member == "" {
		a.member = b.member
	}

	if c.rank(b.last) > c.rank(a.last) {
		a.last = b.last
	}

	switch {
	case a.level != b.level:
		a.level, a.method, a.variable = "", "", ""
	case a.section != b.section:
		// The same level, but only one branch opened it anew. Assume nothing about its members.
		a.method, a.variable = "", ""
	default:
		if a.method == "" {
			a.method = b.method
		}

		if a.variable == "" {
			a.variable = b.variable
		}
	}

	return a
}

// rank is the place of a level in the wanted order, or -1.
func (c *checker) rank(level string) int { return slices.Index(c.settings.Access, level) }

func (c *checker) report(pos ccsyntax.Position, format string, args ...any) {
	c.issues = append(c.issues, issue{pos, format, args})
}

func (c *checker) friend(m node, st *state) {
	if !c.settings.FriendsFirst || c.friendReported || st.member == "" {
		return
	}

	c.friendReported = true
	c.report(m.Pos(), "friends should stand before all other members, this one is after '%s'", st.member)
}

func (c *checker) member(kind memberKind, name node, st *state) {
	text := name.Text()
	switch name.Kind() {
	case kindUnion:
		text = "anonymous union"
	case kindStruct:
		text = "anonymous struct"
	}

	if st.member == "" {
		st.member = text
	}

	c.access(st)

	section := "in this section"
	if st.level != "" {
		section = "of the " + st.level + " section"
	}

	switch {
	case c.settings.Variables == config.VariablesAny || c.varsReported[st.section]:
	case kind == method && c.settings.Variables == config.VariablesLast && st.variable != "":
		c.varsReported[st.section] = true
		c.report(name.Pos(), "method '%s' should stand before the variables %s, it is after '%s'", text, section, st.variable)
	case kind != method && c.settings.Variables == config.VariablesFirst && st.method != "":
		c.varsReported[st.section] = true
		c.report(name.Pos(), "variable '%s' should stand before the methods %s, it is after '%s'", text, section, st.method)
	}

	switch {
	case kind == method && st.method == "":
		st.method = text
	case kind == variable && st.variable == "":
		// Not constants: methods may need them, for example as the size of a parameter.
		st.variable = text
	}
}

// access checks the section of st, which has a member.
func (c *checker) access(st *state) {
	rank, last := c.rank(st.level), c.rank(st.last)

	switch {
	case rank < 0:
	case rank >= last:
		st.last = st.level
	case !c.accessReported:
		c.accessReported = true
		c.report(st.label, "%s members should stand before %s members", st.level, st.last)
	}
}
