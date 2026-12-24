package whitespace

import "github.com/HardDie/cci-lint/pkg/ccsyntax"

// cursor walks over the tokens together with the lines and keeps track of the open braces.
type cursor struct {
	src    []byte
	tokens []ccsyntax.Token
	// next is the first token that starts at or after the last asked offset.
	next int
	// open has an entry per open brace: whether it is a block.
	open []bool
	// conds has an entry per open #if.
	conds []cond
}

// cond is about the braces around an #if: each branch starts with the same ones.
type cond struct {
	start []bool
	// longest is the state after the branch with the most open braces.
	longest []bool
}

// context returns what is around offset. Offsets must not go down.
func (c *cursor) context(offset int) context {
	for ; c.next < len(c.tokens) && c.tokens[c.next].Pos.Offset < offset; c.next++ {
		c.pass(c.next)
	}

	if c.next == 0 {
		return context{}
	}

	prev := c.tokens[c.next-1]
	res := context{prev: prev}

	if prev.End > offset {
		res.inside = prev
	}

	res.block = !prev.Directive && prev.Is(c.src, "{") && c.top()

	return res
}

// closesBlock reports whether the line at offset starts with the "}" of a block.
func (c *cursor) closesBlock(offset, line int) bool {
	c.context(offset)

	if c.next == len(c.tokens) {
		return false
	}

	t := c.tokens[c.next]

	return !t.Directive && t.Pos.Line == line && t.Is(c.src, "}") && c.top()
}

func (c *cursor) top() bool { return len(c.open) > 0 && c.open[len(c.open)-1] }

func (c *cursor) pass(i int) {
	t := c.tokens[i]

	switch {
	case t.Kind != ccsyntax.TokenPunct:
	case t.Directive:
		if t.FirstOnLine && t.Is(c.src, "#") && i+1 < len(c.tokens) && c.tokens[i+1].Directive {
			c.directive(c.tokens[i+1].Text(c.src))
		}
	case t.Is(c.src, "{"):
		// A copy: the conds share the old one.
		c.open = append(c.open[:len(c.open):len(c.open)], c.isBlock(i))
	case t.Is(c.src, "}") && len(c.open) > 0:
		c.open = c.open[:len(c.open)-1]
	}
}

func (c *cursor) directive(name string) {
	switch name {
	case "if", "ifdef", "ifndef":
		c.conds = append(c.conds, cond{start: c.open})
		return
	case "else", "elif", "elifdef", "elifndef", "endif":
	default:
		return
	}

	if len(c.conds) == 0 {
		return
	}

	top := &c.conds[len(c.conds)-1]
	if len(c.open) > len(top.longest) {
		top.longest = c.open
	}

	if name == "endif" {
		c.open = top.longest
		c.conds = c.conds[:len(c.conds)-1]
	} else {
		c.open = top.start
	}
}

// isBlock tells the "{" of code and types from the ones where blank lines at the edges are usual:
// namespaces, extern "C" and initializer lists.
func (c *cursor) isBlock(i int) bool {
	const longestNamespace = 32

	at := func(i int) ccsyntax.Token {
		for i--; i >= 0; i-- {
			if t := c.tokens[i]; !t.IsComment() && !t.Directive {
				return t
			}
		}

		return ccsyntax.Token{}
	}

	prev := at(i)

	switch prev.Kind {
	case ccsyntax.TokenString:
		return false
	case ccsyntax.TokenPunct:
		switch prev.Text(c.src) {
		case "=", ",", "(", "[", "]":
			return false
		case "{":
			// A block in a block, or a row of a table.
			return c.top()
		}
	}

	for j := i - 1; j >= 0 && j > i-longestNamespace; j-- {
		t := c.tokens[j]

		switch {
		case t.IsComment() || t.Directive:
		case t.Kind == ccsyntax.TokenIdent:
			if t.Is(c.src, "namespace") {
				return false
			}
		case t.Is(c.src, "::"), t.Is(c.src, ":"), t.Is(c.src, "["), t.Is(c.src, "]"):
		default:
			return true
		}
	}

	return true
}
