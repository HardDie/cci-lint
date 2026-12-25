// Package yoda is the yoda linter: the side of == and != on which the constant stands.
//
// Constants are literals, also with a sign, a ~, a cast or parentheses, NULL, nullptr, true, false,
// and names in upper case, which are macros and enum constants by convention. Comparisons of two
// constants, or of none, are fine, and so are those of a name with an address. Not checked are the
// other operators, the conditions of #if, and the bodies of macros, which are not parsed.
package yoda

import (
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "yoda"

const kindBinary = "binary_expression"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.YodaSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.Yoda
	}

	s := *settings

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports comparisons with the constant on the wrong side of == and !=.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			run(p, s)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass, s config.YodaSettings) {
	p.Tree.Reliable(func(n ccsyntax.Node) {
		left, right := n.Field("left"), n.Field("right")
		if !isEquality(n) || isConstant(left) == isConstant(right) || isVariable(left, right) || inDirective(n) {
			return
		}

		constant, side := left, "right"
		if s.Style == config.YodaAlways {
			constant, side = right, "left"
		}

		if !isConstant(constant) {
			return
		}

		const format = "constant '%s' should be on the %s of '%s'"

		args := []any{strings.Join(strings.Fields(constant.Text()), " "), side, n.Field("operator").Text()}

		if !canSwap(p, n, left, right) {
			p.Reportf(constant.Pos(), format, args...)
			return
		}

		between := string(p.Src[left.End().Offset:right.Pos().Offset])
		p.ReportFix(constant.Pos(), n.Pos().Offset, n.End().Offset, right.Text()+between+left.Text(), format, args...)
	}, kindBinary)
}

func isEquality(n ccsyntax.Node) bool {
	if n.Kind() != kindBinary {
		return false
	}

	switch n.Field("operator").Kind() {
	case "==", "!=", "not_eq":
		return true
	default:
		return false
	}
}

func isConstant(n ccsyntax.Node) bool {
	switch n.Kind() {
	case "number_literal", "char_literal", "string_literal", "raw_string_literal", "concatenated_string",
		"user_defined_literal", "null", "true", "false":
		return true
	case "identifier":
		return isUpper(n.Text())
	case "qualified_identifier":
		return isConstant(n.Field("name"))
	case "unary_expression":
		return n.Field("operator").Kind() != "!" && isConstant(n.Field("argument"))
	case "parenthesized_expression":
		return isConstant(inner(n))
	case "cast_expression":
		// "(a) - 1" and "(f)(1)" look like casts too.
		value := n.Field("value")
		return isConstant(value) && !strings.ContainsAny(value.Text()[:1], "+-(")
	default:
		return false
	}
}

// isVariable reports whether one side is a name and the other one an address: "CUR == &first".
// CUR is hardly an enum constant then, but it may be a variable.
func isVariable(left, right ccsyntax.Node) bool {
	return left.Kind() == "identifier" && isAddress(right) || right.Kind() == "identifier" && isAddress(left)
}

func isAddress(n ccsyntax.Node) bool {
	return n.Kind() == "pointer_expression" && n.Field("operator").Kind() == "&"
}

// inner returns what is in the parentheses.
func inner(n ccsyntax.Node) ccsyntax.Node {
	for c := range n.Children() {
		if c.IsNamed() && c.Kind() != "comment" {
			return c
		}
	}

	return ccsyntax.Node{}
}

// isUpper reports whether the name looks like a macro or an enum constant. One letter is not
// enough: "N" may be a variable or a template parameter.
func isUpper(name string) bool {
	letters := 0

	for _, r := range name {
		switch {
		case r >= 'A' && r <= 'Z':
			letters++
		case r != '_' && (r < '0' || r > '9'):
			return false
		}
	}

	return letters >= 2
}

// inDirective reports whether n is in the condition of an #if or #elif.
func inDirective(n ccsyntax.Node) bool {
	for {
		parent := n.Parent()

		switch parent.Kind() {
		case kindBinary, "parenthesized_expression", "unary_expression":
			n = parent
		case "preproc_if", "preproc_elif":
			return parent.Field("condition") == n
		default:
			return false
		}
	}
}

// canSwap reports whether n means the same with its operands swapped. In C++ it may not, because
// operators can be overloaded.
func canSwap(p *ccanalysis.Pass, n, left, right ccsyntax.Node) bool {
	return p.Lang == ccsyntax.C && !isEquality(n.Parent()) &&
		bindsTighter(left) && bindsTighter(right) &&
		!glues(p.Src, n.Pos().Offset, right.Text()) && isAllRead(p, n)
}

// bindsTighter reports whether n needs no parentheses on any side of ==. A macro may expand to
// anything, "a | b" too, so there must be none that is not in parentheses. A call may be one of a
// macro, whatever the case of its name.
func bindsTighter(n ccsyntax.Node) bool {
	switch n.Kind() {
	case kindBinary:
		if !slices.Contains([]string{"*", "/", "%", "+", "-", "<<", ">>", "<", ">", "<=", ">="}, n.Field("operator").Kind()) {
			return false
		}
	case "number_literal", "char_literal", "string_literal", "concatenated_string", "null", "true", "false",
		"identifier", "parenthesized_expression", "field_expression", "subscript_expression",
		"pointer_expression", "unary_expression", "update_expression", "cast_expression", "sizeof_expression":
	default:
		return false
	}

	res := true

	n.Inspect(func(c ccsyntax.Node) bool {
		if c.Kind() == "call_expression" || c.Kind() == "identifier" && isUpper(c.Text()) {
			res = false
		}

		return c.Kind() != "parenthesized_expression" && c.Kind() != "argument_list"
	})

	return res
}

// glues reports whether text at offset would become one token with what is before it, as in
// "return-1 == x" and "a &0 == &b".
func glues(src []byte, offset int, text string) bool {
	if offset == 0 {
		return false
	}

	before, first := src[offset-1], text[0]

	return before == '&' && first == '&' || isWord(before) && isWord(first)
}

func isWord(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// isAllRead reports whether n has no directives, and the parser has seen all tokens in and next
// to it. Macros and branches of #if that it could not read are not in the tree.
func isAllRead(p *ccanalysis.Pass, n ccsyntax.Node) bool {
	var (
		code       = p.Tokens()
		start, end = n.Pos().Offset, n.End().Offset
	)

	first, _ := slices.BinarySearchFunc(code, start, func(t ccsyntax.Token, o int) int { return t.Pos.Offset - o })
	last, _ := slices.BinarySearchFunc(code, end, func(t ccsyntax.Token, o int) int { return t.Pos.Offset - o })

	for _, t := range code[first:last] {
		if t.Is(p.Src, "#") {
			return false
		}
	}

	for first > 0 {
		if first--; !code[first].IsComment() {
			break
		}
	}

	for last < len(code) && code[last].IsComment() {
		last++
	}

	code = code[first:min(last+1, len(code))]
	outer := n

	for !outer.Parent().IsZero() &&
		(outer.Pos().Offset > code[0].Pos.Offset || outer.End().Offset < code[len(code)-1].End) {
		outer = outer.Parent()
	}

	if outer.HasProblem() {
		return false
	}

	seen := 0 // the tokens before it are in the tree

	outer.Inspect(func(c ccsyntax.Node) bool {
		for range c.Children() {
			return true
		}

		for seen < len(code) && (code[seen].IsComment() || code[seen].Pos.Offset < c.End().Offset) {
			if !code[seen].IsComment() && code[seen].Pos.Offset < c.Pos().Offset {
				return false // it is in a gap, and seen stays there
			}

			seen++
		}

		return false
	})

	return seen == len(code)
}
