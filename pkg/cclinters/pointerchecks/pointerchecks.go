// Package pointerchecks is the pointer-checks linter.
//
// It follows the order of the source, not the flow of data: a check anywhere before the use
// counts, whatever it does. A check is
//
//   - a pointer that is tested: in a condition, by "!", "==", "!=", "&&", "||" and "?:";
//   - a pointer that is passed to a function in a condition, as in "if (!valid(p))", but not to
//     one of the C library that needs a valid pointer, such as strcmp;
//   - a pointer in the arguments of a macro or function that is named like an assertion.
//
// A use is "*p", "p->x" and "p[i]"; for the results of functions also the call of a C library
// function that needs a valid pointer. Operands that are not evaluated, "&*p" and "&p[i]" are no
// uses. After an assignment, or after its address is taken, a parameter is not looked at any more.
//
// Quiet are references, arrays, pointers to functions, types that hide the pointer, parameters
// that are marked as not NULL, the parameters of main, members as in "s->p = malloc(n)", and the
// code of lambdas.
package pointerchecks

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cdecl"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/noreturn"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "pointer-checks"

// Node is a node of the syntax tree.
type Node = ccsyntax.Node

// New creates the linter; nil settings mean the defaults. noReturn are functions of the project
// that do not return.
func New(settings *config.PointerChecksSettings, noReturn ...string) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.PointerChecks
	}

	c := &checker{parameters: settings.Parameters, alloc: map[string]bool{}, noReturn: noReturn}

	if settings.Results {
		for _, name := range settings.Alloc {
			c.alloc[name] = true
		}
	}

	var errs []error

	for _, s := range settings.IgnoreFunctions {
		re, err := regexp.Compile(s)
		if err != nil {
			errs = append(errs, fmt.Errorf("ignore-functions: %w", err))
			continue
		}

		c.ignore = append(c.ignore, re)
	}

	c.err = errors.Join(errs...)

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports pointers that are used without a check for NULL.",
		Load: ccanalysis.LoadSyntax,
		Run:  c.run,
	}
}

type checker struct {
	parameters bool
	// alloc is empty if results are not checked.
	alloc  map[string]bool
	ignore []*regexp.Regexp
	// noReturn are functions of the project that do not return.
	noReturn []string
	err      error
	errOnce  sync.Once
}

func (c *checker) run(p *ccanalysis.Pass) error {
	if c.parameters || len(c.alloc) > 0 {
		asserted, ends := assertions(p), noreturn.New(p, c.noReturn)

		for _, f := range cfunc.All(p.Tree) {
			if !c.ignored(f) {
				w := &walker{checker: c, pass: p, fn: f, asserted: asserted, noreturn: ends, state: map[string]*pointer{}}
				w.function()
			}
		}
	}

	var err error

	c.errOnce.Do(func() { err = c.err })

	return err
}

func (c *checker) ignored(f *cfunc.Func) bool {
	return slices.ContainsFunc(c.ignore, func(re *regexp.Regexp) bool {
		return re.MatchString(f.Name) || re.MatchString(f.BaseName)
	})
}

var (
	assertName = regexp.MustCompile(`(?i:assert|return_if|return_val_if)|^[^a-z]*(CHECK|REQUIRE|VERIFY|NULL|ENSURE|EXPECT)[^a-z]*$`)
	staticName = regexp.MustCompile(`(?i)static_?assert`)
)

// assertions returns the offsets of the names in the arguments of assertions. It reads tokens,
// because the parser may have left out a macro that it did not understand.
func assertions(p *ccanalysis.Pass) map[string][]int {
	var (
		res   = map[string][]int{}
		depth = 0 // of the parentheses in the arguments, 0 is outside
		last  ccsyntax.Token
	)

	for _, t := range p.Tokens() {
		if t.Directive || t.IsComment() {
			continue
		}

		switch {
		case t.Is(p.Src, "("):
			if depth > 0 || last.Kind == ccsyntax.TokenIdent && isAssertion(last.Text(p.Src)) {
				depth++
			}
		case t.Is(p.Src, ")"):
			depth = max(0, depth-1)
		case depth > 0 && t.Kind == ccsyntax.TokenIdent:
			name := t.Text(p.Src)
			res[name] = append(res[name], t.Pos.Offset)
		}

		last = t
	}

	return res
}

func isAssertion(name string) bool {
	return assertName.MatchString(name) && !staticName.MatchString(name)
}

// pointer is a value that was not checked yet.
type pointer struct {
	// name is the variable that it was found in. Other variables may have a copy: a check of
	// them counts too, but only uses of this one are reported.
	name string
	// fn is the function that it came from, "" for a parameter.
	fn    string
	since int
	// done is set after a check, a report or another assignment. It holds for all branches.
	done bool
}

// walker goes through one function.
type walker struct {
	noreturn *noreturn.Functions
	*checker

	pass     *ccanalysis.Pass
	fn       *cfunc.Func
	asserted map[string][]int
	// state has what is in the variables at this point.
	state map[string]*pointer
	// declared has the variables of the open blocks, and what the names meant before.
	declared []declared
	// outer is the state before the innermost switch; broken is what its cases with a break left.
	outer, broken map[string]*pointer
}

type declared struct {
	name   string
	before *pointer
}

func (w *walker) function() {
	if w.parameters && w.fn.Name != "main" {
		w.addParameters(w.fn.Body.Parent())
	}

	for _, n := range w.fn.Code() {
		w.walk(n)
	}
}

func (w *walker) children(n Node) {
	for c := range w.fn.Children(n) {
		w.walk(c)
	}
}

// block walks code with variables of its own.
func (w *walker) block(walk func()) {
	open := len(w.declared)

	walk()

	for i := len(w.declared) - 1; i >= open; i-- {
		w.state[w.declared[i].name] = w.declared[i].before
	}

	w.declared = w.declared[:open]
}

func (w *walker) walk(n Node) {
	switch n.Kind() {
	case "lambda_expression", "sizeof_expression", "alignof_expression", "offsetof_expression",
		"decltype", "type_descriptor", "static_assert_declaration":
		return
	case "compound_statement":
		w.block(func() { w.children(n) })
	case "if_statement":
		w.block(func() {
			w.condition(n.Field("condition"))
			w.branches(n.Field("consequence"), n.Field("alternative"))
		})
	case "preproc_if", "preproc_ifdef", "preproc_elif", "preproc_elifdef":
		w.branches(n, n.Field("alternative"))
	case "while_statement":
		w.block(func() {
			w.condition(n.Field("condition"))
			w.walk(n.Field("body"))
		})
	case "do_statement":
		w.walk(n.Field("body"))
		w.condition(n.Field("condition"))
	case "for_statement":
		w.block(func() {
			w.walk(n.Field("initializer"))
			w.condition(n.Field("condition"))
			w.walk(n.Field("body"))
			w.walk(n.Field("update"))
		})
	case "for_range_loop":
		w.block(func() {
			w.walk(n.Field("right"))
			w.declare(n.Field("declarator"), Node{})
			w.walk(n.Field("body"))
		})
	case "switch_statement":
		w.switchStatement(n)
	case "case_statement":
		w.caseStatement(n)
	case "declaration":
		w.declaration(n)
	default:
		w.expression(n)
	}
}

func (w *walker) expression(n Node) {
	switch n.Kind() {
	case "conditional_expression":
		w.condition(n.Field("condition"))
		w.walk(n.Field("consequence"))
		w.walk(n.Field("alternative"))
	case "binary_expression":
		w.binary(n)
	case "unary_expression":
		w.children(n)

		if op := n.Field("operator").Kind(); op == "!" || op == "not" {
			w.tested(n.Field("argument"))
		}
	case "assignment_expression":
		w.walk(n.Field("right"))
		w.walk(n.Field("left"))

		if left := strip(n.Field("left")); left.Kind() == "identifier" && n.Field("operator").Kind() == "=" {
			w.done(left.Text(), false)
			w.set(left, n.Field("right"))
		}
	case "pointer_expression":
		if n.Field("operator").Kind() == "&" {
			w.address(strip(n.Field("argument")))
			return
		}

		w.children(n)
		w.use(n.Field("argument"), false)
	case "field_expression":
		w.children(n)

		if n.Field("operator").Kind() == "->" {
			w.use(n.Field("argument"), false)
		}
	case "subscript_expression":
		w.children(n)
		w.use(n.Field("argument"), false)
	case "call_expression":
		w.call(n)
	default:
		w.children(n)
	}
}

func (w *walker) binary(n Node) {
	left, right := n.Field("left"), n.Field("right")

	w.walk(left)

	switch n.Field("operator").Kind() {
	case "&&", "||", "and", "or":
		w.tested(left)
		w.walk(right)
		w.tested(right)
	case "==", "!=", "not_eq":
		w.walk(right)
		w.tested(left)
		w.tested(right)
	case "<", ">", "<=", ">=":
		w.walk(right)

		// "p < end" says nothing about NULL, "check(p) < 0" may.
		for _, side := range []Node{left, right} {
			if strip(side).Kind() == "call_expression" {
				w.tested(side)
			}
		}
	default:
		w.walk(right)
	}
}

// address handles "&n".
func (w *walker) address(n Node) {
	switch n.Kind() {
	case "identifier":
		w.done(n.Text(), false) // it may be set through the address
	case "subscript_expression":
		w.children(n)
	case "pointer_expression":
		w.walk(n.Field("argument"))
	default:
		w.walk(n)
	}
}

// unevaluated are operators that the parser takes for functions.
var unevaluated = map[string]bool{
	"typeof": true, "__typeof__": true, "__typeof": true, "typeid": true, "noexcept": true,
	"offsetof": true, "__builtin_object_size": true, "__builtin_types_compatible_p": true,
}

// needsValid are functions of the C library that need valid pointers in all arguments.
var needsValid = func() map[string]bool {
	res := map[string]bool{}
	for name := range strings.FieldsSeq(`
		memcpy memmove memset memcmp memchr strcpy strncpy strcat strncat strcmp strncmp strlen
		strchr strrchr strstr strcspn strspn strpbrk strcasecmp strncasecmp stricmp strnicmp
		sprintf vsprintf sscanf atoi atol atof
		fread fwrite fgets fputs fprintf vfprintf fscanf fgetc getc fputc putc ungetc
		fseek ftell rewind fclose feof ferror fileno`) {
		res[name] = true
	}

	return res
}()

func (w *walker) call(n Node) {
	fn, args := n.Field("function"), n.Field("arguments")

	name := functionName(fn)
	if unevaluated[name] {
		return
	}

	// "(*p)()" is the call of a function, as "p()" is.
	if name == "" && strip(fn).Kind() != "pointer_expression" {
		w.walk(fn)
	}

	w.walk(args)

	if needsValid[name] {
		for arg := range w.fn.Children(args) {
			w.use(arg, true)
		}
	}
}

// functionName returns a plain name, or "". The C library is in std too.
func functionName(fn Node) string {
	if fn.Kind() == "identifier" || fn.Kind() == "qualified_identifier" {
		return strings.TrimPrefix(strings.TrimPrefix(fn.Text(), "::"), "std::")
	}

	return ""
}

func (w *walker) condition(n Node) {
	w.walk(n)
	w.tested(n)
}

// tested marks the pointers whose value decides what n is as checked.
func (w *walker) tested(n Node) {
	switch n = strip(n); n.Kind() {
	case "identifier":
		w.done(n.Text(), true)
	case "assignment_expression":
		w.tested(n.Field("left"))
		w.tested(n.Field("right"))
	case "declaration": // if (T *p = f())
		for _, d := range cdecl.All(n) {
			w.done(d.Name.Text(), true)
		}
	case "call_expression":
		if needsValid[functionName(n.Field("function"))] {
			return
		}

		for arg := range w.fn.Children(n.Field("arguments")) {
			if arg = strip(arg); arg.Kind() == "identifier" {
				w.done(arg.Text(), true)
			}
		}
	}
}

// strip removes what does not change the value of a pointer: parentheses and casts.
func strip(n Node) Node {
	for {
		var next Node

		switch n.Kind() {
		case "parenthesized_expression":
			for c := range n.Children() {
				if c.IsNamed() && c.Kind() != "comment" {
					next = c
				}
			}
		case "condition_clause", "cast_expression":
			next = n.Field("value")
		case "comma_expression":
			next = n.Field("right")
		case "call_expression":
			if fn := n.Field("function"); fn.Kind() == "template_function" && strings.HasSuffix(fn.Field("name").Text(), "_cast") {
				for c := range n.Field("arguments").Children() {
					if c.IsNamed() && c.Kind() != "comment" {
						next = c
					}
				}
			}
		}

		if next.IsZero() {
			return n
		}

		n = next
	}
}

// done stops looking at the value of a variable. With copies it is about the value, not the
// variable, and so also about the variable that the value was copied from.
func (w *walker) done(name string, copies bool) {
	if p := w.state[name]; p != nil && (copies || p.name == name) {
		p.done = true
	}
}

// use reports the variable that the address n is made from. With results, parameters are left out.
func (w *walker) use(n Node, results bool) {
	switch n = strip(n); n.Kind() {
	case "update_expression":
		w.use(n.Field("argument"), results)
	case "assignment_expression":
		w.use(n.Field("left"), results)
	case "binary_expression":
		switch n.Field("operator").Kind() {
		case "+":
			if right := strip(n.Field("right")); right.Kind() == "identifier" {
				w.use(right, results)
			}

			w.use(n.Field("left"), results)
		case "-":
			w.use(n.Field("left"), results)
		}
	case "identifier":
		w.useName(n.Text(), n.Pos(), results)
	}
}

func (w *walker) useName(name string, pos ccsyntax.Position, results bool) {
	p := w.state[name]
	if p == nil || p.done || p.name != name || results && p.fn == "" {
		return
	}

	p.done = true

	if slices.ContainsFunc(w.asserted[name], func(at int) bool { return p.since < at && at < pos.Offset }) {
		return
	}

	if p.fn == "" {
		w.pass.Reportf(pos, "parameter '%s' is used without a check for NULL", name)
	} else {
		w.pass.Reportf(pos, "result of '%s' in '%s' is used without a check for NULL", p.fn, name)
	}
}

// set gives a variable a new value.
func (w *walker) set(name, value Node) {
	value = strip(value)
	if value.Kind() == "assignment_expression" { // p = q = malloc(n)
		value = strip(value.Field("left"))
	}

	var p *pointer

	switch value.Kind() {
	case "call_expression":
		if fn := functionName(value.Field("function")); w.alloc[fn] {
			p = &pointer{name: name.Text(), fn: fn, since: value.End().Offset}
		}
	case "identifier":
		p = w.state[value.Text()]
	}

	w.state[name.Text()] = p
}

func (w *walker) declaration(n Node) {
	typ, value := n.Field("type"), n.Field("value")

	for c := range w.fn.Children(n) {
		if c == typ || c == value {
			continue
		}

		w.children(c) // sizes of arrays and values

		if c.Kind() == "init_declarator" {
			w.declare(c.Field("declarator"), c.Field("value"))
		} else {
			w.walk(value)
			w.declare(c, value)
		}
	}
}

func (w *walker) declare(declarator, value Node) {
	d, ok := cdecl.Parse(declarator)
	if !ok || d.Name.IsZero() {
		return
	}

	w.declared = append(w.declared, declared{d.Name.Text(), w.state[d.Name.Text()]})
	w.set(d.Name, value)
}

// branches walks two parts of which only one runs. The second one may be missing, or be a child
// of the first one.
func (w *walker) branches(first, second Node) {
	before := w.state
	w.state = clone(before)

	if strings.HasPrefix(first.Kind(), "preproc_") {
		for c := range w.fn.Children(first) {
			if c != second {
				w.walk(c)
			}
		}
	} else {
		w.walk(first)
	}

	after := w.state
	w.state = clone(before)

	w.walk(second)

	if w.lastJump(second) != "" {
		w.state = clone(before)
	}

	if w.lastJump(first) == "" {
		w.join(after)
	}
}

// join adds the new values of another branch.
func (w *walker) join(other map[string]*pointer) {
	for name, p := range other {
		if p != nil && !p.done && p.name == name {
			w.state[name] = p
		}
	}
}

func clone(state map[string]*pointer) map[string]*pointer {
	res := make(map[string]*pointer, len(state))
	for name, p := range state {
		res[name] = p
	}

	return res
}

func (w *walker) switchStatement(n Node) {
	w.condition(n.Field("condition"))

	outer, broken := w.outer, w.broken
	w.outer, w.broken = w.state, map[string]*pointer{}
	w.state = clone(w.state)

	w.walk(n.Field("body"))
	w.join(w.broken)

	w.outer, w.broken = outer, broken
}

func (w *walker) caseStatement(n Node) {
	w.children(n)

	jump := w.lastJump(n)
	if jump == "" || w.outer == nil {
		return // falls through
	}

	if jump == "break_statement" {
		for name, p := range w.state {
			if p != nil && w.outer[name] != p {
				w.broken[name] = p
			}
		}
	}

	w.state = clone(w.outer)
}

// lastJump returns the kind of the statement at the end of n if the code after n does not run
// next, or "".
func (w *walker) lastJump(n Node) string {
	switch n.Kind() {
	case "return_statement", "break_statement", "continue_statement", "goto_statement", "throw_statement":
		return n.Kind()
	case "compound_statement", "case_statement", "else_clause":
		var last Node

		for c := range n.Children() {
			if c.IsNamed() && c.Kind() != "comment" {
				last = c
			}
		}

		return w.lastJump(last)
	case "expression_statement":
		for c := range n.Children() {
			if w.noreturn.Has(functionName(c.Field("function"))) {
				return n.Kind()
			}
		}
	}

	return ""
}
