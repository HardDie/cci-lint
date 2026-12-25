package allocstyle

import (
	"regexp"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cdecl"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/noreturn"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

const (
	kindBlock    = "compound_statement"
	kindFunction = "function_definition"
	kindIdent    = "identifier"
	kindField    = "field_expression"
	kindElement  = "subscript_expression"
)

// verdict is what some code means for the freed pointer.
type verdict int

const (
	// open: nothing happened yet.
	open verdict = iota
	// fine: it was set, or it can't be used any more, or that is unknown.
	fine
	// stale: the old value was used, or stays in memory that others see.
	stale
)

// reach is what the function can still name.
type reach int

const (
	reachAll reach = iota
	// reachHolder: an index has changed, so "a[i]" is another element, but "a" is the same.
	reachHolder
	// reachNone: also the variable at the start has changed or is gone.
	reachNone
)

// holder is an expression that has the pointer inside: "s" and "s->a" for "s->a[i]".
type holder struct {
	text string
	// value tells that the pointer is a part of the object itself, as in "s.p".
	value bool
	// element tells that the next part is an index: the object is an array or a pointer.
	element bool
}

// flow follows the paths through a function from a call of free.
type flow struct {
	noreturn *noreturn.Functions
	lang     ccsyntax.Language
	free     []string
	// call is the call that is checked.
	call ccsyntax.Node
	// text is the freed expression, base the variable at its start, and names all variables in it.
	text, base string
	names      []string
	holders    []holder
	// owners are the variables that base was taken from: "o" after "base = &o->part".
	owners   []string
	function ccsyntax.Node
	// scope is the node where base is declared; zero if it is not a local variable.
	scope ccsyntax.Node
	// dies tells that the pointer itself, not only base, is gone after the scope.
	dies bool
	// inBranch tells that the call is in an #if.
	inBranch bool
	seen     map[step]bool
}

// step is a statement that the flow has come to.
type step struct {
	node  ccsyntax.Node
	reach reach
}

// checkFree checks a call in one of the functions, which are the nodes of the definitions.
func checkFree(p *ccanalysis.Pass, free []string, ends *noreturn.Functions, functions map[ccsyntax.Node]bool, call ccsyntax.Node) {
	if !slices.Contains(free, callee(call)) {
		return
	}

	arg := unwrap(inner(call.Field("arguments")))
	f := &flow{lang: p.Lang, free: free, noreturn: ends, call: call, text: textOf(arg), seen: map[step]bool{}}

	if !f.takeApart(arg) || !f.findFunction() || !functions[f.function] {
		return
	}

	f.findScope()
	f.findOwners()

	if f.fromCall() {
		p.Reportf(call.Pos(), "'%s' is not set to NULL after free", strings.Join(strings.Fields(arg.Text()), " "))
	}
}

// unwrap looks through parentheses and casts.
func unwrap(n ccsyntax.Node) ccsyntax.Node {
	for {
		switch n.Kind() {
		case kindParens:
			n = inner(n)
		case kindCast:
			n = n.Field("value")
		default:
			return n
		}
	}
}

// textOf returns the expression without white space, for comparing.
func textOf(n ccsyntax.Node) string {
	return strings.TrimPrefix(strings.Join(strings.Fields(n.Text()), ""), "this->")
}

// takeApart returns false if arg is not a variable, a member or an element.
func (f *flow) takeApart(arg ccsyntax.Node) bool {
	simple := true

	arg.Inspect(func(n ccsyntax.Node) bool {
		switch n.Kind() {
		case kindIdent:
			f.names = append(f.names, n.Text())
		case kindCall, "update_expression", "assignment_expression":
			simple = false // it is another object each time
		}

		return simple
	})

	for n := arg; simple; {
		switch n.Kind() {
		case kindIdent:
			f.base = n.Text()
			return true
		case "this":
			f.base = "this"
			return true
		case kindField, kindElement:
			element := n.Kind() == kindElement
			value := !element && !hasToken(n, "->")
			n = n.Field("argument")

			if n.Kind() == kindParens {
				n = unwrap(n)
			}

			f.holders = append(f.holders, holder{text: textOf(n), value: value, element: element})
		default:
			return false
		}
	}

	return false
}

func hasToken(n ccsyntax.Node, kind string) bool {
	for c := range n.Children() {
		if c.Kind() == kind {
			return true
		}
	}

	return false
}

func (f *flow) findFunction() bool {
	for n := f.call.Parent(); !n.IsZero(); n = n.Parent() {
		switch n.Kind() {
		case "preproc_if", "preproc_ifdef", "preproc_else", "preproc_elif", "preproc_elifdef":
			f.inBranch = true
		case "lambda_expression":
			return false // nobody knows when it runs
		case kindFunction:
			f.function = n
			return true
		}
	}

	return false
}

// findScope looks for the declaration of base that the call sees.
func (f *flow) findScope() {
	call := f.call.Pos().Offset

	f.function.Inspect(func(n ccsyntax.Node) bool {
		if n.Pos().Offset >= call {
			return false
		}

		var names []cdecl.Declarator

		switch n.Kind() {
		case "declaration":
			names = cdecl.All(n)
		case "parameter_declaration", "optional_parameter_declaration", "for_range_loop":
			if d, ok := cdecl.Parse(n.Field("declarator")); ok {
				names = append(names, d)
			}
		}

		for _, d := range names {
			if d.Name.Text() != f.base {
				continue
			}

			if scope := scopeOf(n); contains(scope, f.call) {
				f.scope = scope
				f.dies = f.isPart(n, d)
			}
		}

		return true
	})

	// The object of a destructor is gone after it.
	if f.scope.IsZero() && strings.Contains(f.function.Field("declarator").Text(), "~") {
		f.scope, f.dies = f.function, true
	}
}

// findOwners looks for the objects that base may point into. With them the pointer is gone too.
func (f *flow) findOwners() {
	f.function.Inspect(func(n ccsyntax.Node) bool {
		var value ccsyntax.Node

		switch n.Kind() {
		case "assignment_expression":
			if textOf(n.Field("left")) == f.base {
				value = n.Field("right")
			}
		case "init_declarator":
			if d, ok := cdecl.Parse(n); ok && d.Name.Text() == f.base {
				value = n.Field("value")
			}
		case "for_range_loop":
			if d, ok := cdecl.Parse(n.Field("declarator")); ok && d.Name.Text() == f.base {
				value = n.Field("right")
			}
		}

		if owner := root(value); owner.Kind() == kindIdent && owner.Text() != f.base {
			f.owners = append(f.owners, owner.Text())
		}

		return true
	})
}

// root returns the variable at the start of an expression, such as "a" for "&a[i].b->c".
func root(n ccsyntax.Node) ccsyntax.Node {
	for {
		switch n = unwrap(n); n.Kind() {
		case kindField, kindElement, "pointer_expression":
			n = n.Field("argument")
		default:
			return n
		}
	}
}

// scopeOf returns the statement or function that a declaration belongs to.
func scopeOf(n ccsyntax.Node) ccsyntax.Node {
	for ; !n.IsZero(); n = n.Parent() {
		switch n.Kind() {
		case kindBlock, "for_statement", "for_range_loop", "if_statement", "while_statement", "switch_statement",
			"catch_clause", "lambda_expression", kindFunction:
			return n
		}
	}

	return n
}

func contains(outer, n ccsyntax.Node) bool {
	return outer.Pos().Offset <= n.Pos().Offset && n.End().Offset <= outer.End().Offset
}

// isPart reports whether the pointer is a part of the local variable d, and not of an object that d
// points to.
func (f *flow) isPart(decl ccsyntax.Node, d cdecl.Declarator) bool {
	for c := range decl.Children() {
		if c.Kind() == "storage_class_specifier" && (c.Text() == "static" || c.Text() == "extern") {
			return false
		}
	}

	if d.Has(cdecl.Reference) {
		return false
	}

	for i, h := range f.holders {
		// A parameter is never an array, and nothing is known about the type of a member.
		array := h.element && (i < len(f.holders)-1 || d.Is(cdecl.Array) && decl.Kind() == "declaration")
		if !h.value && !array {
			return false
		}
	}

	return true
}

// fromCall reports whether the pointer is stale on a path from the call.
func (f *flow) fromCall() bool {
	n := f.call

	// free(p), p = NULL;
	for ; n.Parent().Kind() == "comma_expression"; n = n.Parent() {
		if right := n.Parent().Field("right"); right != n {
			if v, _ := f.eval(right, reachAll); v != open {
				return v == stale
			}
		}
	}

	return n.Parent().Kind() == "expression_statement" && f.after(n.Parent(), reachAll)
}

// after follows the paths that begin when the statement n is done.
func (f *flow) after(n ccsyntax.Node, r reach) bool {
	parent := n.Parent()

	if n == f.scope {
		if f.dies {
			return false
		}

		r = reachNone
	}

	switch parent.Kind() {
	case kindBlock, "case_statement", "labeled_statement", "preproc_if", "preproc_ifdef", "preproc_else",
		"preproc_elif", "preproc_elifdef":
		if next := nextStatement(parent, n); !next.IsZero() {
			return f.run(next, r)
		}

		return f.after(parent, r)
	case "if_statement", "else_clause", "switch_statement", "try_statement", "catch_clause":
		return f.after(parent, r)
	case "while_statement", "do_statement", "for_statement", "for_range_loop":
		return f.again(parent, r)
	case kindFunction:
		return f.end()
	default:
		return false
	}
}

// nextStatement returns the statement after n in a list; a zero n gives the first one.
func nextStatement(list, n ccsyntax.Node) ccsyntax.Node {
	var (
		alternative = list.Field("alternative")
		found       = n.IsZero()
	)

	if n == alternative && !found {
		return ccsyntax.Node{}
	}

	for c := range list.Children() {
		switch {
		case c == n:
			found = true
		case c == alternative:
			return ccsyntax.Node{}
		case found && c.IsNamed() && c.Kind() != "comment" && !isHead(list, c):
			return c
		}
	}

	return ccsyntax.Node{}
}

// isHead reports whether c is the value of a case, a label, or the condition of an #if.
func isHead(list, c ccsyntax.Node) bool {
	return c == list.Field("value") || c == list.Field("label") || c == list.Field("condition") || c == list.Field("name")
}

// end is the end of the function. After main the program ends too.
func (f *flow) end() bool {
	return !f.dies && f.function.Field("declarator").Field("declarator").Text() != "main"
}

// again follows a loop from the end of its body.
func (f *flow) again(loop ccsyntax.Node, r reach) bool {
	if f.visited(loop, r) {
		return false
	}

	if loop.Kind() == "for_range_loop" {
		return f.rangeLoop(loop, r)
	}

	v, r := f.eval(loop.Field("update"), r)
	if v != open {
		return v == stale
	}

	return f.loop(loop, r)
}

// rangeLoop follows "for (T x : list)" from where x gets a value.
func (f *flow) rangeLoop(loop ccsyntax.Node, r reach) bool {
	if f.after(loop, r) {
		return true
	}

	if d, ok := cdecl.Parse(loop.Field("declarator")); ok {
		var v verdict
		if v, r = f.set(d.Name.Text(), r); v != open {
			return false
		}
	}

	return f.run(loop.Field("body"), r)
}

// loop follows a loop from its condition.
func (f *flow) loop(loop ccsyntax.Node, r reach) bool {
	cond := loop.Field("condition")

	v, r := f.eval(cond, r)
	if v != open {
		return v == stale
	}

	if f.run(loop.Field("body"), r) {
		return true
	}

	// A second loop over the elements sets them all.
	if r != reachAll && f.isSetIn(loop.Field("body")) {
		return false
	}

	switch text := unwrap(cond).Text(); {
	case text == "1", text == "true", text == "" && loop.Kind() == "for_statement":
		return false // only break ends it
	default:
		return f.after(loop, r)
	}
}

func (f *flow) visited(n ccsyntax.Node, r reach) bool {
	s := step{n, r}
	if f.seen[s] {
		return true
	}

	f.seen[s] = true

	return false
}

// run follows the paths that begin with the statement n.
func (f *flow) run(n ccsyntax.Node, r reach) bool {
	if n.IsZero() || f.visited(n, r) {
		return false
	}

	switch n.Kind() {
	case kindBlock, "case_statement", "labeled_statement", "else_clause":
		if first := nextStatement(n, ccsyntax.Node{}); !first.IsZero() {
			return f.run(first, r)
		}

		return f.after(n, r)
	case "try_statement", "do_statement":
		return f.run(n.Field("body"), r)
	case "if_statement":
		return f.runIf(n, r)
	case "while_statement":
		return f.loop(n, r)
	case "for_statement":
		v, r := f.eval(n.Field("initializer"), r)
		if v != open {
			return v == stale
		}

		return f.loop(n, r)
	case "for_range_loop":
		v, r := f.eval(n.Field("right"), r)
		if v != open {
			return v == stale
		}

		return f.rangeLoop(n, r)
	case "switch_statement":
		return f.runSwitch(n, r)
	case "preproc_if", "preproc_ifdef":
		return f.runBranches(n, r)
	case "break_statement", "continue_statement", "goto_statement":
		return f.jump(n, r)
	case "return_statement", "throw_statement":
		v, _ := f.eval(n, r)

		return v == stale || v == open && f.end()
	case kindFunction, "preproc_def", "preproc_function_def", "preproc_call", "preproc_include", "type_definition":
		return f.after(n, r)
	}

	v, r := f.eval(n, r)
	if v != open {
		return v == stale
	}

	return f.after(n, r)
}

func (f *flow) runIf(n ccsyntax.Node, r reach) bool {
	v, r := f.eval(n.Field("condition"), r)
	if v != open {
		return v == stale
	}

	if f.run(n.Field("consequence"), r) {
		return true
	}

	if alternative := n.Field("alternative"); !alternative.IsZero() {
		return f.run(alternative, r)
	}

	return f.after(n, r)
}

func (f *flow) runSwitch(n ccsyntax.Node, r reach) bool {
	v, r := f.eval(n.Field("condition"), r)
	if v != open {
		return v == stale
	}

	var (
		bad        bool
		hasDefault bool
	)

	n.Field("body").Inspect(func(c ccsyntax.Node) bool {
		switch c.Kind() {
		case "case_statement":
			hasDefault = hasDefault || c.Field("value").IsZero()
			bad = bad || f.run(c, r)
		case "switch_statement":
			return false
		}

		return !bad
	})

	return bad || !hasDefault && f.after(n, r)
}

// runBranches follows the branches of an #if. If one of them sets the pointer, or if the call is in
// an #if too, the conditions may belong together, so that not every path is real.
func (f *flow) runBranches(n ccsyntax.Node, r reach) bool {
	if f.isSetIn(n) {
		return false
	}

	if f.inBranch {
		return f.after(n, r)
	}

	last := n
	for b := n; !b.IsZero(); b = b.Field("alternative") {
		if first := nextStatement(b, ccsyntax.Node{}); !first.IsZero() && f.run(first, r) {
			return true
		}

		last = b
	}

	return last.Kind() != "preproc_else" && f.after(n, r)
}

// isSetIn reports whether any code in n sets the pointer.
func (f *flow) isSetIn(n ccsyntax.Node) bool {
	sets := false

	n.Inspect(func(c ccsyntax.Node) bool {
		sets = sets || c.Kind() == "assignment_expression" && textOf(c.Field("left")) == f.text

		return !sets
	})

	return sets
}

func (f *flow) jump(n ccsyntax.Node, r reach) bool {
	target := f.target(n)
	if target.IsZero() {
		return false
	}

	isGoto, isContinue := n.Kind() == "goto_statement", n.Kind() == "continue_statement"

	// The jump may leave the scope of the variable.
	if !f.scope.IsZero() && (!contains(f.scope, target) || f.scope == target && !isContinue) {
		if f.dies {
			return false
		}

		r = reachNone
	}

	switch {
	case isGoto:
		return f.run(target, r)
	case isContinue:
		return f.again(target, r)
	default:
		return f.after(target, r)
	}
}

// target returns the label of a goto, or the loop or switch of a break or continue.
func (f *flow) target(n ccsyntax.Node) ccsyntax.Node {
	if n.Kind() == "goto_statement" {
		var res ccsyntax.Node

		f.function.Inspect(func(c ccsyntax.Node) bool {
			if c.Kind() == "labeled_statement" && c.Field("label").Text() == n.Field("label").Text() {
				res = c
			}

			return res.IsZero()
		})

		return res
	}

	for p := n.Parent(); !p.IsZero() && p != f.function; p = p.Parent() {
		switch p.Kind() {
		case "while_statement", "do_statement", "for_statement", "for_range_loop":
			return p
		case "switch_statement":
			if n.Kind() == "break_statement" {
				return p
			}
		}
	}

	return ccsyntax.Node{}
}

// eval looks at an expression, or at a statement without others inside, in the order of execution.
func (f *flow) eval(n ccsyntax.Node, r reach) (verdict, reach) {
	switch n.Kind() {
	case "", "comment", "field_identifier", "type_identifier", "type_descriptor", "sizeof_expression", "decltype",
		"alignof_expression", "offsetof_expression":
		return open, r
	case "lambda_expression":
		return fine, r
	case kindIdent, kindField, kindElement:
		if r == reachAll && textOf(n) == f.text {
			return stale, r
		}
	case "assignment_expression":
		return f.assign(n, r)
	case "update_expression":
		if v, r := f.eval(n.Field("argument"), r); v != open {
			return v, r
		}

		return f.set(textOf(unwrap(n.Field("argument"))), r)
	case "declaration", "init_declarator":
		return f.declare(n, r)
	case kindCall, "delete_expression":
		if v := f.callVerdict(n, r); v != open {
			return v, r
		}
	}

	return f.evalChildren(n, r)
}

func (f *flow) evalChildren(n ccsyntax.Node, r reach) (verdict, reach) {
	for c := range n.Children() {
		if !c.IsNamed() {
			continue
		}

		var v verdict
		if v, r = f.eval(c, r); v != open {
			return v, r
		}
	}

	return open, r
}

func (f *flow) assign(n ccsyntax.Node, r reach) (verdict, reach) {
	left := unwrap(n.Field("left"))
	text := textOf(left)

	v, r := f.eval(n.Field("right"), r)
	if v != open {
		return v, r
	}

	if text == f.text && n.Field("operator").Kind() == "=" {
		return fine, r
	}

	for _, h := range f.holders {
		if text == "*"+h.text || text == h.text && (h.value || isNull(n.Field("right"))) {
			return fine, r
		}
	}

	if v, r = f.eval(left, r); v != open {
		return v, r
	}

	return f.set(text, r)
}

func isNull(n ccsyntax.Node) bool {
	return n.Kind() == "null" || n.Text() == "0"
}

func (f *flow) declare(n ccsyntax.Node, r reach) (verdict, reach) {
	v, r := f.evalChildrenOfDeclaration(n, r)
	if v != open || n.Kind() != "declaration" {
		return v, r
	}

	for _, d := range cdecl.All(n) {
		if v, r = f.set(d.Name.Text(), r); v != open {
			return v, r
		}
	}

	return open, r
}

// evalChildrenOfDeclaration looks at the initializers, not at the names.
func (f *flow) evalChildrenOfDeclaration(n ccsyntax.Node, r reach) (verdict, reach) {
	if n.Kind() == "init_declarator" {
		return f.eval(n.Field("value"), r)
	}

	if value := n.Field("value"); !value.IsZero() { // if (int a = b)
		return f.eval(value, r)
	}

	for c := range n.Children() {
		if c.Kind() != "init_declarator" {
			continue
		}

		var v verdict
		if v, r = f.eval(c, r); v != open {
			return v, r
		}
	}

	return open, r
}

// set handles a new value of an expression that is not the pointer, or a new variable.
func (f *flow) set(text string, r reach) (verdict, reach) {
	switch {
	case text == f.text:
		return fine, r
	case text == f.base:
		return open, reachNone
	case slices.Contains(f.names, text), slices.ContainsFunc(f.holders, func(h holder) bool { return h.text == text }):
		return open, max(r, reachHolder)
	default:
		return open, r
	}
}

// resets matches methods that may set the members of their own object.
var resets = regexp.MustCompile(`^(?i:clear|init|reset)`)

// callVerdict handles what a call, or delete, does to the pointer and the objects around it.
func (f *flow) callVerdict(n ccsyntax.Node, r reach) verdict {
	if n == f.call && r != reachAll {
		return open // the next element of a loop
	}

	name := callee(n)
	if f.noreturn.Has(name) {
		return fine
	}

	var (
		args   = n.Field("arguments")
		isFree = slices.Contains(f.free, name)
	)

	if n.Kind() == "delete_expression" {
		args, isFree = n, true
	}

	// A method may do anything with its object.
	if method := n.Field("function"); method.Kind() == kindField {
		object := method.Field("argument")
		if f.isHolder(textOf(object), r) || slices.Contains(f.owners, textOf(object)) {
			return fine
		}
	}

	if f.lang == ccsyntax.CPP && f.scope.IsZero() && resets.MatchString(name) {
		return fine
	}

	for c := range args.Children() {
		if !c.IsNamed() {
			continue
		}

		arg := unwrap(c)
		text := textOf(arg)
		address := strings.TrimPrefix(text, "&")

		switch {
		case text == "this", f.isHolder(strings.TrimPrefix(address, "*"), r):
			return fine
		case address == f.text && r == reachAll:
			// The function may set it: through its address, a reference, or as a macro.
			if address != text || !isFree && (f.lang == ccsyntax.CPP || isMacroName(name)) {
				return fine
			}
		case isFree && slices.Contains(f.owners, root(arg).Text()):
			return fine
		}
	}

	return open
}

// isHolder reports whether text is an object with the pointer inside.
func (f *flow) isHolder(text string, r reach) bool {
	return r != reachNone && slices.ContainsFunc(f.holders, func(h holder) bool { return h.text == text })
}
