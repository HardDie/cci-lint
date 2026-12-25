package doxygen

import (
	"regexp"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// comment is a Doxygen comment, or a run of line comments.
type comment struct {
	text string
	pos  ccsyntax.Position
	// first and last are the indexes of its tokens.
	first, last int
	// trailing is set for the forms with "<".
	trailing bool
	// function is set if the comment can be the one of the function below.
	function bool
	// quiet is set if the code after the comment needs no other one.
	quiet bool
}

// comments are the Doxygen comments of one file.
type comments struct {
	src    []byte
	tokens []ccsyntax.Token
	list   []*comment
	// byToken finds a comment by the index of its last token.
	byToken map[int]*comment
	// named are the functions that a \fn describes.
	named map[string]bool
}

var (
	// start has the forms of a comment, and the plain ones that Doxygen takes for groups: //@{
	// Code that is commented out is none, as in "/*!done &&*/" and "///*".
	start = regexp.MustCompile(`^(?:/\*\*(?:[^*/]|$)|/[/*]!(?:[^\w(]|$)|///(?:[^/*]|$)|/[/*][ \t]*@[{}])`)
	group = regexp.MustCompile(`(?m)[@\\]([{}])\s*(?:\*/)?\s*$`)
	cond  = regexp.MustCompile(`(?m)^[\s/*!]*[@\\](cond|endcond)\b`)
	// other finds comments that are not about the code below.
	other = regexp.MustCompile(`(?m)^[\s/*!]*[@\\](?:file|dir|mainpage|page|defgroup|addtogroup|weakgroup|name|` +
		`fn|var|def|typedef|struct|class|union|enum|namespace|property|concept|example|package|interface)\b`)
	named   = regexp.MustCompile(`[@\\](?:fn|overload)\b[^\n(]*?(\w+)[ \t\r]*(?:\(|\*/|\n|$)`)
	license = regexp.MustCompile(`(?i)copyright|licen[sc]e|rights reserved`)
	// marker finds what may stand in a body: \cond, groups, and "//! [name]" around a \snippet.
	marker = regexp.MustCompile(cond.String() + `|` + group.String() + `|^/[/*][/*!]\s*\[[^\]\n]+\]\s*(?:\*/)?$`)
	// groupOnly finds what is in the comment of a group but does not describe its members.
	groupOnly = regexp.MustCompile(`(?m)[@\\](?:name|ingroup)\b.*$`)
	letters   = regexp.MustCompile(`\pL`)
)

func findComments(p *ccanalysis.Pass) *comments {
	c := &comments{src: p.Src, tokens: p.Tokens(), byToken: map[int]*comment{}, named: map[string]bool{}}

	for i, t := range c.tokens {
		if !t.IsComment() || t.Directive {
			continue
		}

		text := t.Text(p.Src)
		if !start.MatchString(text) {
			continue
		}

		trailing := len(text) > 3 && text[3] == '<'

		if c.continues(i, trailing) {
			d := c.list[len(c.list)-1]
			d.text += "\n" + text
			d.last = i
		} else {
			c.list = append(c.list, &comment{text: text, pos: t.Pos, first: i, last: i, trailing: trailing})
		}
	}

	// Rulers such as "///====" are none.
	c.list = slices.DeleteFunc(c.list, func(d *comment) bool {
		return !letters.MatchString(d.text) && !group.MatchString(d.text)
	})

	c.classify()

	return c
}

// continues reports whether the line comment i belongs to the last comment.
func (c *comments) continues(i int, trailing bool) bool {
	if len(c.list) == 0 {
		return false
	}

	var (
		d       = c.list[len(c.list)-1]
		t, prev = c.tokens[i], c.tokens[max(i-1, 0)]
	)

	if d.last != i-1 || t.Kind != ccsyntax.TokenLineComment || prev.Kind != t.Kind || !t.FirstOnLine || t.Pos.Line != prev.Pos.Line+1 {
		return false
	}

	// The lines after "///<" may be "///", but one further to the left is about the next thing.
	if d.trailing {
		return t.Pos.Column == prev.Pos.Column
	}

	return !trailing && prev.FirstOnLine
}

func (c *comments) classify() {
	var (
		groups []bool // the open groups, and whether they have a description
		conds  int
	)

	for i, d := range c.list {
		c.byToken[d.last] = d

		for _, m := range named.FindAllStringSubmatch(d.text, -1) {
			c.named[m[1]] = true
		}

		mark := group.FindStringSubmatch(d.text)
		d.function = !d.trailing && mark == nil && !other.MatchString(d.text) && !cond.MatchString(d.text) &&
			!c.behindCode(d) && (d.first > 0 || !license.MatchString(d.text))

		switch {
		case mark == nil:
		case mark[1] == "{":
			above := i > 0 && c.list[i-1].last == d.first-1 && describesMembers(c.list[i-1].text)
			groups = append(groups, above || describesMembers(d.text))
		case len(groups) > 0:
			groups = groups[:len(groups)-1]
		}

		for _, m := range cond.FindAllStringSubmatch(d.text, -1) {
			if m[1] == "cond" {
				conds++
			} else {
				conds = max(conds-1, 0)
			}
		}

		d.quiet = conds > 0 || slices.Contains(groups, true)
	}
}

// behindCode reports whether d is at the end of a line with a complete declaration.
func (c *comments) behindCode(d *comment) bool {
	if c.tokens[d.first].FirstOnLine || d.first == 0 {
		return false
	}

	if next := d.last + 1; next < len(c.tokens) && !c.tokens[next].FirstOnLine {
		return false
	}

	prev := c.tokens[d.first-1]

	return prev.Is(c.src, ";") || prev.Is(c.src, "}") || prev.Is(c.src, ",")
}

// insideStatement reports whether d is commented out code, as in "a = b /** c*/;".
func (c *comments) insideStatement(d *comment) bool {
	next := d.last + 1
	if c.tokens[d.first].FirstOnLine || next >= len(c.tokens) || c.tokens[next].FirstOnLine {
		return false
	}

	prev := c.tokens[d.first-1]

	return !prev.Is(c.src, ";") && !prev.Is(c.src, "{") && !prev.Is(c.src, "}")
}

// describesMembers reports whether the comment of a group has words that are not its title.
func describesMembers(text string) bool {
	text = groupOnly.ReplaceAllString(text, "")
	return !other.MatchString(text) && letters.MatchString(text)
}

// index returns the index of the first token at or after offset.
func (c *comments) index(offset int) int {
	i, _ := slices.BinarySearchFunc(c.tokens, offset, func(t ccsyntax.Token, o int) int { return t.Pos.Offset - o })
	return i
}

// from returns the index of the first comment at or after offset.
func (c *comments) from(offset int) int {
	i, _ := slices.BinarySearchFunc(c.list, offset, func(d *comment, o int) int { return d.pos.Offset - o })
	return i
}

// each calls fn for the comments in n.
func (c *comments) each(n ccsyntax.Node, fn func(*comment)) {
	end := n.End().Offset

	for _, d := range c.list[c.from(n.Pos().Offset):] {
		if d.pos.Offset >= end {
			break
		}

		fn(d)
	}
}

// quiet reports whether the code at offset needs no comment.
func (c *comments) quiet(offset int) bool {
	i := c.from(offset)
	return i > 0 && c.list[i-1].quiet
}

// behind reports whether a comment with "<" follows the declaration that ends at offset.
func (c *comments) behind(offset int) bool {
	i := c.index(offset)
	for i < len(c.tokens) && c.tokens[i].Is(c.src, ";") {
		i++
	}

	for _, d := range c.list[c.from(offset):] {
		return d.first == i && d.trailing
	}

	return false
}

// above is what stands before the name of a function.
type above struct {
	comment *comment
	// sure is set if nothing between could be what the comment is about.
	sure bool
	// static and inline are the keywords, or macros for them.
	static, inline bool
}

// above looks at the tokens before a name, up to the end of the declaration before it.
// The declaration of the name starts at start.
func (c *comments) above(start, name int) above {
	res := above{sure: true}

	for i := c.index(name) - 1; i >= 0; i-- {
		t := c.tokens[i]

		switch {
		case t.Directive:
			if i = c.directive(i); i < 0 {
				return above{static: res.static, inline: res.inline}
			}
		case t.IsComment():
			if d := c.byToken[i]; d != nil && d.function {
				res.comment = d
				res.sure = res.sure && d.pos.Offset < start

				return res
			}
		default:
			text := t.Text(c.src)

			if t.Pos.Offset < start {
				switch text {
				case ";", "{", "}", ":":
					return above{static: res.static, inline: res.inline}
				}

				res.sure = false
			}

			if t.Kind == ccsyntax.TokenIdent {
				text = strings.ToLower(text)
				res.static = res.static || strings.Contains(text, "static") || text == "local" || text == "private" || text == "internal"
				res.inline = res.inline || strings.Contains(text, "inline") || text == "constexpr" || text == "consteval"
			}
		}
	}

	return above{static: res.static, inline: res.inline}
}

// directive returns the index of the "#" of the line that the token i is in. For #else and the
// like that is the "#" of the #if, because the code above it is also above the other branches.
// It is -1 for directives that end the search, such as #define and #include.
func (c *comments) directive(i int) int {
	for depth := 0; i >= 0; i-- {
		if !c.tokens[i].Directive || !c.tokens[i].FirstOnLine {
			continue
		}

		var name string
		if i+1 < len(c.tokens) && c.tokens[i+1].Directive {
			name = c.tokens[i+1].Text(c.src)
		}

		switch name {
		case "if", "ifdef", "ifndef":
			if depth <= 1 {
				return i
			}

			depth--
		case "else", "elif", "elifdef", "elifndef":
			depth = max(depth, 1)
		case "endif":
			if depth == 0 {
				return i
			}

			depth++
		case "pragma":
			if depth == 0 && !c.tokens[min(i+2, len(c.tokens)-1)].Is(c.src, "once") {
				return i
			}

			if depth == 0 {
				return -1
			}
		default:
			if depth == 0 {
				return -1
			}
		}
	}

	return -1
}
