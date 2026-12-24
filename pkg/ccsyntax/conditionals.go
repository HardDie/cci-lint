package ccsyntax

import (
	"slices"
	"strings"
)

// Defines are macros whose state is known: from -D the value, from -U nil.
type Defines map[string]*string

// branch is one part of a conditional, from its directive to the next one.
type branch struct {
	directive Directive
	// body are the offsets between the directives.
	bodyStart, bodyEnd int
}

// conditional is #if ... #endif.
type conditional struct {
	branches []branch
	endif    Directive
	children []*conditional
}

func (c *conditional) start() int { return c.branches[0].directive.Hash.Pos.Offset }

// conditionals returns the top-level conditionals. Incomplete ones are left out.
func conditionals(src []byte, tokens []Token) []*conditional {
	var (
		top   []*conditional
		stack []*conditional
	)

	for _, d := range Directives(tokens, src) {
		switch d.Name {
		case "if", "ifdef", "ifndef":
			stack = append(stack, &conditional{branches: []branch{{directive: d, bodyStart: d.end()}}})
		case "elif", "elifdef", "elifndef", "else":
			if len(stack) > 0 {
				c := stack[len(stack)-1]
				c.branches[len(c.branches)-1].bodyEnd = d.Hash.Pos.Offset
				c.branches = append(c.branches, branch{directive: d, bodyStart: d.end()})
			}
		case "endif":
			if len(stack) == 0 {
				continue
			}

			c := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			c.branches[len(c.branches)-1].bodyEnd = d.Hash.Pos.Offset
			c.endif = d

			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				parent.children = append(parent.children, c)
			} else {
				top = append(top, c)
			}
		}
	}

	return top
}

// end is the offset after the directive; comments behind it do not belong to it.
func (d *Directive) end() int {
	if len(d.Args) > 0 {
		return d.Args[len(d.Args)-1].End
	}

	return d.Hash.End + len(d.Name) // good enough: only used to cut the text into parts
}

// blankSplits returns a copy of src in which conditionals that cut through a statement, an
// expression or a block have only one branch left, or nil if there are none.
//
//	#ifdef A
//		if ( x ) {
//	#else
//		if ( y ) {
//	#endif
//
// The grammar takes branches only around complete declarations and statements, so such code can't
// be parsed as it is. The other conditionals keep all of their branches: linters should see them.
func blankSplits(src []byte, tokens []Token, known Defines) []byte {
	var (
		out  []byte
		code = codeTokens(tokens)
		ctx  = contexts(src, code)
	)

	blank := func(from, to int) {
		if out == nil {
			out = slices.Clone(src)
		}

		blankBytes(out[from:to])
	}

	var visit func(cs []*conditional)

	visit = func(cs []*conditional) {
		for _, c := range cs {
			if !splits(src, code, ctx, c) {
				visit(c.children)
				continue
			}

			keep := c.active(src, known)

			for i, b := range c.branches {
				if i == keep {
					blank(b.directive.Hash.Pos.Offset, b.bodyStart)
				} else {
					blank(b.directive.Hash.Pos.Offset, b.bodyEnd)
				}
			}

			blank(c.endif.Hash.Pos.Offset, c.endif.end())

			if keep < 0 {
				continue
			}

			body := c.branches[keep]
			i := slices.IndexFunc(c.children, func(k *conditional) bool { return k.start() >= body.bodyStart })

			for ; i >= 0 && i < len(c.children) && c.children[i].start() < body.bodyEnd; i++ {
				visit(c.children[i : i+1])
			}
		}
	}

	visit(conditionals(src, tokens))

	return out
}

// active returns the branch to keep, or -1 if none is taken: the first one that is not known
// to be off.
func (c *conditional) active(src []byte, known Defines) int {
	for i, b := range c.branches {
		if evalDirective(src, b.directive, known) != no {
			return i
		}
	}

	return -1
}

// context is where a token stands: in which brackets, and whether they are an initializer list.
type context byte

const (
	inBlock context = iota
	inParens
	inInitializer
)

// contexts returns the context before each token of code, and one more for the end.
func contexts(src []byte, code []Token) []context {
	var (
		res   = make([]context, 0, len(code)+1)
		stack = []context{inBlock}
	)

	for i, t := range code {
		cur := stack[len(stack)-1]
		res = append(res, cur)

		if t.Kind != TokenPunct {
			continue
		}

		switch src[t.Pos.Offset] {
		case '(', '[':
			stack = append(stack, inParens)
		case '{':
			next := inBlock
			if cur != inBlock || i > 0 && code[i-1].Is(src, "=") {
				next = inInitializer
			}

			stack = append(stack, next)
		case ')', ']', '}':
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		}
	}

	return append(res, stack[len(stack)-1])
}

// splits reports whether a branch of c is not a series of complete statements or declarations.
func splits(src []byte, code []Token, ctx []context, c *conditional) bool {
	first := tokenAt(code, c.start())
	if ctx[first] != inBlock || !endsStatement(src, code[:first]) {
		return true
	}

	for _, b := range c.branches {
		body := code[tokenAt(code, b.bodyStart):tokenAt(code, b.bodyEnd)]
		if len(body) == 0 {
			continue
		}

		if body[0].Is(src, "else") || !endsStatement(src, body) || !balanced(src, body) {
			return true
		}
	}

	return false
}

// tokenAt returns the index of the first token at or after offset.
func tokenAt(code []Token, offset int) int {
	i, _ := slices.BinarySearchFunc(code, offset, func(t Token, o int) int { return t.Pos.Offset - o })
	return i
}

// endsStatement reports whether a statement or a declaration can start after code.
func endsStatement(src []byte, code []Token) bool {
	if len(code) == 0 {
		return true
	}

	last := code[len(code)-1]

	return last.Kind == TokenPunct && strings.IndexByte(";{}:", src[last.Pos.Offset]) >= 0 && last.End == last.Pos.Offset+1
}

func balanced(src []byte, code []Token) bool {
	depth := 0

	for _, t := range code {
		if t.Kind != TokenPunct {
			continue
		}

		switch src[t.Pos.Offset] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth--; depth < 0 {
				return false
			}
		}
	}

	return depth == 0
}

// truth is the value of a condition as far as it is known.
type truth int

const (
	maybe truth = iota
	yes
	no
)

func truthOf(b bool) truth {
	if b {
		return yes
	}

	return no
}

func (t truth) not() truth {
	switch t {
	case yes:
		return no
	case no:
		return yes
	default:
		return maybe
	}
}

func evalDirective(src []byte, d Directive, known Defines) truth {
	defined := func(args []Token) truth {
		if len(args) == 0 {
			return maybe
		}

		value, ok := known[args[0].Text(src)]
		if !ok {
			return maybe
		}

		return truthOf(value != nil)
	}

	switch d.Name {
	case "ifdef", "elifdef":
		return defined(d.Args)
	case "ifndef", "elifndef":
		return defined(d.Args).not()
	case "else":
		return yes
	default:
		e := evaluator{src: src, args: d.Args, known: known}

		res := e.or()
		if e.pos < len(e.args) {
			return maybe // arithmetic and comparisons are not understood
		}

		return res
	}
}

// evaluator knows !, &&, ||, parentheses, defined, 0, 1 and names.
type evaluator struct {
	src   []byte
	args  []Token
	pos   int
	known Defines
}

func (e *evaluator) accept(text string) bool {
	if e.pos < len(e.args) && e.args[e.pos].Is(e.src, text) {
		e.pos++
		return true
	}

	return false
}

func (e *evaluator) or() truth {
	res := e.and()

	for e.accept("||") {
		switch right := e.and(); {
		case res == yes || right == yes:
			res = yes
		case res == no && right == no:
			res = no
		default:
			res = maybe
		}
	}

	return res
}

func (e *evaluator) and() truth {
	res := e.unary()

	for e.accept("&&") {
		switch right := e.unary(); {
		case res == no || right == no:
			res = no
		case res == yes && right == yes:
			res = yes
		default:
			res = maybe
		}
	}

	return res
}

func (e *evaluator) unary() truth {
	switch {
	case e.accept("!"):
		return e.unary().not()
	case e.accept("("):
		res := e.or()
		if !e.accept(")") {
			e.pos = 0 // reported as not understood
		}

		return res
	case e.accept("defined"):
		parens := e.accept("(")
		res := maybe

		if e.pos < len(e.args) {
			if value, ok := e.known[e.args[e.pos].Text(e.src)]; ok {
				res = truthOf(value != nil)
			}

			e.pos++
		}

		if parens {
			e.accept(")")
		}

		return res
	case e.pos < len(e.args):
		text := e.args[e.pos].Text(e.src)
		e.pos++

		if value, ok := e.known[text]; ok {
			if value == nil {
				return no // an undefined name is 0
			}

			text = *value
		}

		switch text {
		case "0":
			return no
		case "1":
			return yes
		}
	}

	return maybe
}
