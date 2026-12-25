package switchcases

import (
	"regexp"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

const (
	kindBlock    = "compound_statement"
	kindError    = "ERROR"
	kindFunction = "function_definition"
	kindStorage  = "storage_class_specifier"
)

// reach tells whether the end of some code can be reached.
type reach int

const (
	no reach = iota
	yes
	maybe
)

// either joins two paths, of which the program takes one.
func either(a, b reach) reach {
	switch {
	case a == yes || b == yes:
		return yes
	case a == maybe || b == maybe:
		return maybe
	default:
		return no
	}
}

// state is what is known at a place in a list of statements.
type state struct {
	reach reach
	// label is the last case before.
	label ccsyntax.Node
	// code is set if there is a statement after the label.
	code bool
	// end is where the last statement or directive ends.
	end int
}

// flow finds out where the control flow ends.
type flow struct {
	// noreturn has the functions that the file declares as such.
	noreturn map[string]bool
	// macros has the names that the file defines.
	macros map[string]bool
}

// libraryNoreturn are the functions of the C and C++ libraries and of compilers that do not return.
var libraryNoreturn = map[string]bool{
	"abort": true, "exit": true, "_exit": true, "_Exit": true, "quick_exit": true,
	"longjmp": true, "_longjmp": true, "siglongjmp": true, "terminate": true, "unreachable": true,
	"__builtin_abort": true, "__builtin_exit": true, "__builtin_longjmp": true,
	"__builtin_trap": true, "__builtin_unreachable": true,
}

var noreturnWord = regexp.MustCompile(`(?i)no_?return`)

func newFlow(p *ccanalysis.Pass) *flow {
	f := &flow{noreturn: map[string]bool{}, macros: map[string]bool{}}

	for _, d := range ccsyntax.Directives(p.Tokens(), p.Src) {
		if d.Name == "define" && len(d.Args) > 0 {
			f.macros[d.Args[0].Text(p.Src)] = true
		}
	}

	if !noreturnWord.Match(p.Src) {
		return f
	}

	p.Tree.Root().Inspect(func(n ccsyntax.Node) bool {
		if n.Kind() != "function_declarator" {
			return true
		}

		decl := n.Parent()
		for strings.HasSuffix(decl.Kind(), "_declarator") {
			decl = decl.Parent()
		}

		end := decl.End().Offset
		if body := decl.Field("body"); !body.IsZero() {
			end = body.Pos().Offset
		}

		if noreturnWord.Match(p.Src[decl.Pos().Offset:end]) {
			f.noreturn[lastName(n.Field("declarator").Text())] = true
		}

		return true
	})

	return f
}

// lastName returns "c" for "a::b.c".
func lastName(s string) string { return s[strings.LastIndexAny(s, ":.> ")+1:] }

// list follows the statements from the state st to their end. onCase, if any, gets the state
// before each case that is not inside of another statement.
func (f *flow) list(st state, nodes []ccsyntax.Node, onCase func(last state, next ccsyntax.Node)) state {
	for _, n := range nodes {
		switch kind := n.Kind(); {
		case isCase(n):
			if onCase != nil {
				onCase(st, n)
			}

			st = f.list(state{reach: yes, label: n, end: labelEnd(n)}, statements(n), onCase)
		case isConditional(n):
			st = f.conditional(st, n, onCase)
		case kind == "preproc_include":
			st.reach, st.end = maybe, n.End().Offset
		case kind == "preproc_call":
			if n.Field("directive").Text() == "#error" {
				st.reach = no
			}
		case strings.HasPrefix(kind, "preproc_"):
		default:
			st.end = n.End().Offset

			if n.Text() == ";" || kind == kindBlock && len(statements(n)) == 0 {
				continue
			}

			st.reach, st.code = f.step(st.reach, n), true
		}
	}

	return st
}

// conditional follows all branches of an #if. If they do not end alike, the end is unsure: other
// conditionals may depend on the same macro.
func (f *flow) conditional(st state, n ccsyntax.Node, onCase func(state, ccsyntax.Node)) state {
	var (
		all     = branches(n)
		ends    []state
		hasElse bool
	)

	for _, b := range all {
		ends = append(ends, f.list(st, statements(b), onCase))
		hasElse = hasElse || b.Kind() == "preproc_else"
	}

	if !hasElse {
		ends = append([]state{st}, ends...)
	}

	res := ends[len(ends)-1]
	if slices.ContainsFunc(ends, func(e state) bool { return e.reach != res.reach || e.reach == yes && e.code != res.code }) {
		res.reach = maybe
	}

	res.end = n.End().Offset

	return res
}

// step tells whether the end of the statement n is reached, if its start is reached as in says.
func (f *flow) step(in reach, n ccsyntax.Node) reach {
	switch {
	case contains(n, isCase, isSwitch):
		return maybe
	case in == no && !isLabel(n):
		if contains(n, isLabel, nil) {
			return maybe
		}

		return no
	default:
		return f.end(n)
	}
}

// block is the end of the statements in n, or of n itself if it has no braces.
func (f *flow) block(n ccsyntax.Node) reach {
	return f.list(state{reach: yes}, []ccsyntax.Node{n}, nil).reach
}

// end tells whether the end of the statement n is reached from its start.
func (f *flow) end(n ccsyntax.Node) reach {
	if isFallThrough(n) {
		return no // it is meant
	}

	if f.isMacro(n) {
		return maybe
	}

	switch n.Kind() {
	case "break_statement", "continue_statement", "return_statement", "goto_statement", "throw_statement", "co_return_statement":
		return no
	case "expression_statement":
		if f.neverReturns(n) {
			return no
		}
	case kindBlock, "labeled_statement", "attributed_statement":
		return f.list(state{reach: yes}, statements(n), nil).reach
	case "if_statement":
		if other := n.Field("alternative"); !other.IsZero() {
			return either(f.block(n.Field("consequence")), f.list(state{reach: yes}, statements(other), nil).reach)
		}
	case "while_statement", "for_statement", "do_statement":
		return f.loop(n)
	case "switch_statement":
		return f.nestedSwitch(n.Field("body"))
	case "try_statement":
		res := f.block(n.Field("body"))

		for c := range n.Children() {
			if c.Kind() == "catch_clause" {
				res = either(res, f.block(c.Field("body")))
			}
		}

		return res
	case "seh_try_statement":
		return maybe // __leave and __finally
	}

	return yes
}

func (f *flow) loop(n ccsyntax.Node) reach {
	body := n.Field("body")

	switch {
	case contains(body, isKind("break_statement"), func(n ccsyntax.Node) bool { return isSwitch(n) || isLoop(n) }):
		return yes
	case isEndless(n):
		return no
	case n.Kind() == "do_statement" && !contains(body, isKind("continue_statement"), isLoop):
		return f.block(body)
	default:
		return yes
	}
}

func isEndless(loop ccsyntax.Node) bool {
	condition := loop.Field("condition")
	if condition.IsZero() {
		return loop.Kind() == "for_statement"
	}

	switch strings.Trim(condition.Text(), "() \t") {
	case "1", "true", "TRUE":
		return true
	default:
		return false
	}
}

func (f *flow) nestedSwitch(body ccsyntax.Node) reach {
	if contains(body, isKind("break_statement"), func(n ccsyntax.Node) bool { return isSwitch(n) || isLoop(n) }) {
		return yes
	}

	res := f.list(state{}, statements(body), nil).reach
	isDefault := func(n ccsyntax.Node) bool { return isCase(n) && n.Field("value").IsZero() }

	// Without a default, it may still have all values of an enum.
	if res == no && !contains(body, isDefault, isSwitch) {
		return maybe
	}

	return res
}

func (f *flow) neverReturns(statement ccsyntax.Node) bool {
	call := expression(statement)
	if call.Kind() != "call_expression" {
		return false
	}

	name := call.Field("function").Text()

	return libraryNoreturn[strings.TrimPrefix(strings.TrimPrefix(name, "::"), "std::")] || f.noreturn[lastName(name)]
}

// expression returns the expression of a statement.
func expression(statement ccsyntax.Node) ccsyntax.Node {
	for c := range statement.Children() {
		if c.IsNamed() && c.Kind() != "comment" {
			return c
		}
	}

	return ccsyntax.Node{}
}

// macroName returns the name if the statement n may be a macro: "NAME;", "NAME(x);" or "NAME".
func macroName(n ccsyntax.Node) string {
	if n.Kind() == "expression_statement" {
		n = expression(n)
	}

	if n.Kind() == "call_expression" {
		n = n.Field("function")
	}

	if kind := n.Kind(); kind != "identifier" && kind != "type_identifier" {
		return ""
	}

	return n.Text()
}

// isMacro reports whether the statement n is a macro: in upper case or defined in the file.
func (f *flow) isMacro(n ccsyntax.Node) bool {
	name := macroName(n)
	return f.macros[name] || name != strings.ToLower(name) && name == strings.ToUpper(name)
}

// isFallThrough reports whether the statement n tells that a fall-through is meant.
func isFallThrough(n ccsyntax.Node) bool {
	switch n.Kind() {
	case kindError: // see readable
		return true
	case "attributed_statement":
		for c := range n.Children() {
			if c.Kind() == "attribute_declaration" && saysFallThrough(c.Text()) {
				return true
			}
		}
	}

	return saysFallThrough(macroName(n))
}

func saysFallThrough(s string) bool {
	return strings.Contains(strings.ToLower(strings.ReplaceAll(s, "_", "")), "fallthrough")
}

// statements returns the code directly in n: a block, a case, a label, an else or an #if branch.
func statements(n ccsyntax.Node) []ccsyntax.Node {
	var (
		res  []ccsyntax.Node
		skip []ccsyntax.Node
	)

	for _, field := range []string{"value", "label", "condition", "name", "alternative"} {
		if c := n.Field(field); !c.IsZero() {
			skip = append(skip, c)
		}
	}

	for c := range n.Children() {
		if c.IsNamed() && c.Kind() != "comment" && c.Kind() != "attribute_declaration" && !slices.Contains(skip, c) {
			res = append(res, c)
		}
	}

	return res
}

func isConditional(n ccsyntax.Node) bool {
	return n.Kind() == "preproc_if" || n.Kind() == "preproc_ifdef"
}

// branches returns the #if with its #elif and #else parts, without "#if 0".
func branches(n ccsyntax.Node) []ccsyntax.Node {
	var res []ccsyntax.Node

	for ; !n.IsZero(); n = n.Field("alternative") {
		if n.Field("condition").Text() != "0" {
			res = append(res, n)
		}
	}

	return res
}

func isKind(kind string) func(ccsyntax.Node) bool {
	return func(n ccsyntax.Node) bool { return n.Kind() == kind }
}

var (
	isCase   = isKind("case_statement")
	isLabel  = isKind("labeled_statement")
	isSwitch = isKind("switch_statement")
)

func isLoop(n ccsyntax.Node) bool {
	switch n.Kind() {
	case "while_statement", "for_statement", "do_statement", "for_range_loop":
		return true
	default:
		return false
	}
}

// contains reports whether n is or has inside a node that match accepts. Not looked at are nodes
// that stop accepts, lambdas and functions.
func contains(n ccsyntax.Node, match, stop func(ccsyntax.Node) bool) bool {
	found := false

	n.Inspect(func(c ccsyntax.Node) bool {
		if found || c.Kind() == "lambda_expression" || c.Kind() == kindFunction || stop != nil && stop(c) {
			return false
		}

		found = match(c)

		return !found
	})

	return found
}
