package overloads

import (
	"sort"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// facts are the conditions that hold in a branch of #if, as text; "!" is before those that do not.
type facts map[string]bool

// dead tells code in "#if 0" and in the #else of "#if 1".
func (f facts) dead() bool { return f["0"] || f["!1"] }

// together reports whether there is surely a build with both places. That is so if one has all the
// conditions of the other. "#ifdef A" and "#ifdef B" may be different platforms.
func (f facts) together(g facts) bool { return f.has(g) || g.has(f) }

func (f facts) has(g facts) bool {
	for fact := range g {
		if !f[fact] {
			return false
		}
	}

	return true
}

// conditions are the facts of all places of a file. It works on tokens, because the tree has no
// branches where a conditional cuts through a declaration.
type conditions struct {
	starts []int
	facts  []facts // from starts[i] on
}

func newConditions(src []byte, tokens []ccsyntax.Token) *conditions {
	type level struct {
		failed  []string // the conditions of the branches before
		current string   // "" in #else
	}

	var (
		c     = &conditions{}
		stack []level
	)

	for _, d := range ccsyntax.Directives(tokens, src) {
		top := len(stack) - 1

		switch d.Name {
		case "if", "ifdef", "ifndef":
			stack = append(stack, level{current: condition(src, d)})
		case "elif", "elifdef", "elifndef", "else":
			if top < 0 {
				continue
			}

			stack[top].failed = append(stack[top].failed, not(stack[top].current))
			stack[top].current = ""

			if d.Name != "else" {
				stack[top].current = condition(src, d)
			}
		case "endif":
			if top < 0 {
				continue
			}

			stack = stack[:top]
		default:
			continue
		}

		now := facts{}

		for _, l := range stack {
			for _, f := range l.failed {
				now[f] = true
			}

			if l.current != "" {
				now[l.current] = true
			}
		}

		c.starts = append(c.starts, d.Hash.Pos.Offset)
		c.facts = append(c.facts, now)
	}

	return c
}

func (c *conditions) at(offset int) facts {
	i := sort.SearchInts(c.starts, offset+1)
	if i == 0 {
		return nil
	}

	return c.facts[i-1]
}

// condition returns the condition as text. "#ifdef A", "#if defined(A)" and "#if defined A" are equal.
func condition(src []byte, d ccsyntax.Directive) string {
	words := make([]string, 0, len(d.Args))
	for _, a := range d.Args {
		words = append(words, a.Text(src))
	}

	negated := strings.HasSuffix(d.Name, "ndef")

	if strings.HasSuffix(d.Name, "def") {
		words = append([]string{"defined"}, words...)
	}

	simple := func(w []string) bool {
		return len(w) == 1 || len(w) == 2 && w[0] == "defined" ||
			len(w) == 4 && w[0] == "defined" && w[1] == "("
	}

	if len(words) > 1 && words[0] == "!" && simple(words[1:]) {
		words, negated = words[1:], true
	}

	if len(words) == 4 && simple(words) {
		words = []string{words[0], words[2]}
	}

	text := strings.Join(words, " ")
	if negated {
		return not(text)
	}

	return text
}

func not(s string) string {
	if t, ok := strings.CutPrefix(s, "!"); ok && !strings.HasPrefix(t, " ") {
		return t
	}

	return "!" + s
}

// macros returns the names that the file defines.
func macros(src []byte, tokens []ccsyntax.Token) map[string]bool {
	names := map[string]bool{}

	for _, d := range ccsyntax.Directives(tokens, src) {
		if d.Name == "define" && len(d.Args) > 0 {
			names[d.Args[0].Text(src)] = true
		}
	}

	return names
}
