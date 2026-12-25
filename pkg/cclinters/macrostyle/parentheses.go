package macrostyle

import "github.com/HardDie/cci-lint/pkg/ccanalysis"

func checkParentheses(p *ccanalysis.Pass, m macro) {
	r, ok := readReplacement(p, m)
	if !ok {
		return
	}

	name := m.name.Text(p.Src)

	if r.isOpenExpression() {
		p.Reportf(m.name.Pos, "replacement of macro '%s' needs parentheses", name)
	}

	// No argument for these can be an expression with an operator.
	skip := map[string]bool{"__VA_ARGS__": true}
	if m.variadic {
		skip[m.order[len(m.order)-1]] = true
	}

	for i := range r.toks {
		if word := r.text(i); r.params[word] && r.isName(i) {
			skip[word] = true
		}
	}

	for i, t := range r.toks {
		if word := r.text(i); r.params[word] && !skip[word] && r.isExposed(i) {
			skip[word] = true
			p.Reportf(t.Pos, "parameter '%s' of macro '%s' needs parentheses", word, name)
		}
	}
}

// isName reports whether the parameter at i stands for a type, a name or a string and not for a value.
func (r *replacement) isName(i int) bool {
	switch r.text(i - 1) {
	case "##", ".", "->", "::", "goto":
		return true
	}

	switch r.text(i + 1) {
	case "##", "::", "(", "{":
		return true
	}

	return r.isString(i-1) || r.isString(i+1) || r.isType(i) || r.isDeclared(i)
}

// isExposed reports whether an operator next to the parameter at i can take a part of the argument.
func (r *replacement) isExposed(i int) bool {
	prev, next := r.text(i-1), r.text(i+1)

	if prev == "#" {
		return false
	}

	switch next {
	case "?", "[", ".", "->", "++", "--":
		return true
	}

	if binary[prev] || unary[prev] || binary[next] {
		return true
	}

	open, ok := r.opener[i-1]

	return ok && r.isCast(open)
}

// notValue are words that no value starts with: types and statements.
var notValue = set("if", "for", "while", "do", "switch", "case", "default", "else", "return", "goto", "break", "continue",
	"throw", "try", "catch", "new", "delete", "operator", "template", "using", "namespace", "auto", "typename",
	"struct", "union", "enum", "class", "const", "volatile", "static", "extern", "register", "inline", "typedef", "constexpr",
	"unsigned", "signed", "void", "bool", "_Bool", "char", "short", "int", "long", "float", "double")

// isOpenExpression reports whether the replacement is an expression with an operator that has two or
// three operands, outside of parentheses.
func (r *replacement) isOpenExpression() bool {
	operators, conditions := 0, 0
	less, greater := false, false

	for i := 0; ; i++ {
		if i = r.operand(i); i < 0 {
			return false
		}

		if i == len(r.toks) {
			// Less and greater are the brackets of a template.
			return operators > 0 && conditions == 0 && (!less || !greater)
		}

		op := r.text(i)

		switch {
		case op == "?":
			conditions++
		case op == ":" && conditions > 0:
			conditions--
		case !binary[op], r.isStar(i) && r.isPointer(r.afterStars(i)):
			return false
		case r.cpp && (op == "<<" || op == ">>") && operators == 0 && r.isStream(i):
			return false
		}

		operators++
		less, greater = less || op == "<", greater || op == ">" || op == ">>"
	}
}

// isStream reports whether the shift at i is output: std::cout << x.
func (r *replacement) isStream(i int) bool {
	return r.isIdent(0) && !r.params[r.text(0)] && lower.MatchString(r.text(0)) && (r.isString(i+1) || !r.isLiteral(i+1))
}

// operand returns the index after the value at i with its unary operators, or -1 if there is none.
func (r *replacement) operand(i int) int {
	for {
		switch {
		case r.isPunct(i) && unary[r.text(i)], r.is(i, "sizeof"):
			i++
			continue
		case r.isCast(i):
			next := r.after(i)
			if r.isIdent(next) || r.isLiteral(next) || unary[r.text(next)] && r.isTypeName(i+1, next-1) {
				i = next
				continue
			}
		}

		break
	}

	switch {
	case r.isString(i):
		for r.isString(i + 1) {
			i++
		}
	case r.isLiteral(i), r.is(i, "("), r.isIdent(i) && !notValue[r.text(i)]:
	default:
		return -1
	}

	for i = r.after(i); ; {
		switch r.text(i) {
		case "(", "[":
			i = r.after(i)
		case "++", "--":
			i++
		case ".", "->", "::", "##":
			if i+1 >= len(r.toks) {
				return -1
			}

			i += 2
		default:
			return i
		}
	}
}

// isTypeName reports whether the tokens from start to end can be a type: (size_t)-1, but (x) - 1.
func (r *replacement) isTypeName(start, end int) bool {
	for i := start; i < end; i++ {
		if !r.isWord(i) && !r.is(i, "*") && !r.is(i, "::") || r.params[r.text(i)] && end == start+1 {
			return false
		}
	}

	return true
}
