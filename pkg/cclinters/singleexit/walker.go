package singleexit

import (
	"maps"
	"slices"

	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cdecl"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
)

// resource is what one call has returned.
type resource struct {
	function string
	// call is the offset of the call.
	call int
	// names are the variables that tell whether there is a resource, and that release it.
	names []string
}

// state has the resources that may exist at some point of a function. The value is false for one
// that was just released. A nil state means that the code can't be reached.
type state map[*resource]bool

// held returns s without what is released.
func (s state) held() state {
	if s == nil {
		return nil
	}

	res := state{}

	for r, held := range s {
		if held {
			res[r] = true
		}
	}

	return res
}

// without returns s after the calls of the resources in failed have failed.
func (s state) without(failed []*resource) state {
	res := s.held()
	for _, r := range failed {
		delete(res, r)
	}

	return res
}

// merge returns what may exist after any of the states.
func merge(states ...state) state {
	var res state

	for _, s := range states {
		if s != nil && res == nil {
			res = state{}
		}

		for r, held := range s {
			res[r] = res[r] || held
		}
	}

	return res
}

// walker follows the statements of one function in source order. Loops run once.
type walker struct {
	f                          *cfunc.Func
	functions, methods, locals map[string]bool
	cpp                        bool

	state state
	calls map[int]*resource
	// labels have the states at the gotos before the label.
	labels map[string]state
	// breaks and continues have the states at these statements in the innermost loop or switch.
	breaks, continues state
	// cases is the state before the innermost switch, hasDefault tells that it has a default.
	cases      state
	hasDefault bool

	// returns are the numbers of returns after which a resource may be left.
	returns map[*resource]int
}

// worst returns the resource with the most returns, the first one of several.
func (w *walker) worst() (worst *resource, count int) {
	for r, n := range w.returns {
		if n > count || n == count && r.call < worst.call {
			worst, count = r, n
		}
	}

	return worst, count
}

func (w *walker) walkChildren(n Node) {
	for c := range w.f.Children(n) {
		w.walk(c)
	}
}

func (w *walker) walk(n Node) {
	switch n.Kind() {
	case "lambda_expression", "function_definition", "class_specifier", "struct_specifier", "union_specifier":
	case "return_statement", "co_return_statement":
		w.leave()
	case "throw_statement":
		w.state = nil
	case "goto_statement":
		label := n.Field("label").Text()
		w.labels[label] = merge(w.labels[label], w.state.held())
		w.state = nil
	case "labeled_statement":
		w.state = merge(w.state, w.labels[n.Field("label").Text()])
		w.walkChildren(n)
	case "break_statement":
		w.breaks = merge(w.breaks, w.state.held())
		w.state = nil
	case "continue_statement":
		w.continues = merge(w.continues, w.state.held())
		w.state = nil
	case "compound_statement":
		w.walkChildren(n)
		w.endScope(n)
	case "if_statement":
		w.walkIf(n)
	case "while_statement", "for_statement", "do_statement", "for_range_loop":
		w.walkLoop(n)
	case "switch_statement":
		w.walkSwitch(n)
	case "case_statement":
		w.hasDefault = w.hasDefault || n.Field("value").IsZero()
		w.state = merge(w.state.held(), w.cases)
		w.walkChildren(n)
	case "try_statement":
		w.walkTry(n)
	case "preproc_if", "preproc_ifdef":
		w.walkPreproc(n)
	default:
		w.walkChildren(n)
		w.apply(n)
	}
}

// leave is a return.
func (w *walker) leave() {
	for r := range w.state {
		w.returns[r]++
	}

	w.state = nil
}

// endScope forgets what is only in variables of the block n.
func (w *walker) endScope(n Node) {
	declared := map[string]bool{}

	for c := range w.f.Children(n) {
		if c.Kind() == "declaration" {
			for _, d := range cdecl.All(c) {
				declared[d.Name.Text()] = true
			}
		}
	}

	if len(declared) == 0 {
		return
	}

	isGone := func(r *resource, _ bool) bool {
		return within(r.call, n) && !slices.ContainsFunc(r.names, func(name string) bool { return !declared[name] })
	}

	for _, s := range []state{w.state, w.breaks, w.continues} {
		maps.DeleteFunc(s, isGone)
	}

	for _, s := range w.labels {
		maps.DeleteFunc(s, isGone)
	}
}

// nested walks a statement that may be skipped, and returns the state after it.
func (w *walker) nested(n Node, before state) state {
	w.state = before.held()
	w.walk(n)

	return w.state.held()
}

// join sets the state after a statement with nested ones. What was released before it still is.
func (w *walker) join(before state, after ...state) {
	w.state = merge(after...)
	if w.state == nil {
		return
	}

	for r, held := range before {
		if _, ok := w.state[r]; !ok && !held {
			w.state[r] = false
		}
	}
}

func (w *walker) walkIf(n Node) {
	w.walk(n.Field("condition"))

	before := w.state
	whenTrue, whenFalse := w.failed(n.Field("condition"))
	yes := w.nested(n.Field("consequence"), before.without(whenTrue))
	no := before.without(whenFalse)

	if alternative := n.Field("alternative"); !alternative.IsZero() {
		no = w.nested(alternative, no)
	}

	w.join(before, yes, no)
}

func (w *walker) walkLoop(n Node) {
	breaks, continues := w.breaks, w.continues
	w.breaks, w.continues = nil, nil

	condition, body := n.Field("condition"), n.Field("body")

	for c := range w.f.Children(n) {
		if c != body && c != n.Field("update") && (c != condition || n.Kind() != "do_statement") {
			w.walk(c)
		}
	}

	before := w.state
	whenTrue, whenFalse := w.failed(condition)
	after := merge(w.nested(body, before.without(whenTrue)), w.continues)

	if n.Kind() == "do_statement" {
		w.state = after
		w.walk(condition)

		_, whenFalse = w.failed(condition)
		after = w.state
	} else {
		after = merge(before, after)
	}

	w.join(before, after.without(whenFalse), w.breaks)
	w.breaks, w.continues = breaks, continues
}

func (w *walker) walkSwitch(n Node) {
	w.walk(n.Field("condition"))

	before := w.state
	breaks, cases, hasDefault := w.breaks, w.cases, w.hasDefault
	w.breaks, w.cases, w.hasDefault = nil, before.held(), false

	w.state = nil
	w.walk(n.Field("body"))

	after := merge(w.state.held(), w.breaks)
	if !w.hasDefault {
		after = merge(after, before.held())
	}

	w.join(before, after)
	w.breaks, w.cases, w.hasDefault = breaks, cases, hasDefault
}

func (w *walker) walkTry(n Node) {
	before := w.state
	after := w.nested(n.Field("body"), before)
	thrown := merge(before.held(), after)

	for c := range w.f.Children(n) {
		if c.Kind() == "catch_clause" {
			after = merge(after, w.nested(c.Field("body"), thrown))
		}
	}

	w.join(before, after)
}

// walkPreproc takes the branches of an #if as alternatives.
func (w *walker) walkPreproc(n Node) {
	var (
		before, returns = w.state, w.returns
		after           state
		hasElse, open   bool
		// others and exits have the returns of the branches; exits is for those that end with one.
		others, exits []map[*resource]int
	)

	for branch := n; !branch.IsZero(); branch = branch.Field("alternative") {
		if branch.Field("condition").Text() == "0" { // code that is turned off
			continue
		}

		w.state, w.returns = merge(before), maps.Clone(returns)

		var last Node

		for c := range w.f.Children(branch) {
			if c != branch.Field("alternative") {
				w.walk(c)
				last = c
			}
		}

		if last.Kind() == "return_statement" {
			exits = append(exits, w.returns)
		} else {
			open = true
			others = append(others, w.returns)
		}

		after = merge(after, w.state)
		hasElse = branch.Kind() == "preproc_else"
	}

	if !hasElse {
		open = true
		after = merge(after, before)
	}

	most := maps.Clone(returns)

	for _, counts := range others {
		for r, count := range counts {
			most[r] = max(most[r], count)
		}
	}

	for _, counts := range exits {
		for r, count := range counts {
			// The last return is there instead of the one after the #endif.
			if open {
				count--
			}

			most[r] = max(most[r], count)
		}
	}

	w.state, w.returns = after, most
}

// apply changes the state for an expression or a declaration whose parts are done.
func (w *walker) apply(n Node) {
	if w.state == nil {
		return
	}

	switch n.Kind() {
	case "call_expression":
		arguments := n.Field("arguments")

		switch function := w.acquires(n); {
		case function != "":
			w.acquire(n, function)
		case release.MatchString(calledName(n)):
			w.release(arguments)
		case adopt.MatchString(calledName(n)):
			w.forget(arguments)
		}
	case "new_expression": // new file(handle)
		w.forget(n.Field("arguments"))
	case "delete_expression":
		w.release(n)
	case "assignment_expression":
		w.assign(n)
	case "declaration":
		if w.cpp {
			w.construct(n)
		}
	}
}

func (w *walker) acquire(call Node, function string) {
	r := &resource{function: function, call: call.Pos().Offset}

	if to := target(call); to.Kind() == "identifier" && w.locals[to.Text()] {
		r.names = append(r.names, to.Text())
	}

	for a := range w.f.Children(call.Field("arguments")) {
		if a.Kind() != "pointer_expression" && a.Kind() != "cast_expression" {
			continue
		}

		if v := strip(a); v.Kind() == "identifier" && v.Parent().Kind() == "pointer_expression" && w.locals[v.Text()] {
			r.names = append(r.names, v.Text())
		}
	}

	if len(r.names) == 0 {
		return
	}

	for _, name := range r.names {
		for _, old := range w.find(name) {
			delete(w.state, old)
		}
	}

	w.state[r], w.calls[r.call] = true, r
}

// find returns the resources in a variable.
func (w *walker) find(name string) []*resource {
	var res []*resource

	for r := range w.state {
		if slices.Contains(r.names, name) {
			res = append(res, r)
		}
	}

	return res
}

func (w *walker) release(arguments Node) {
	for a := range w.f.Children(arguments) {
		for _, r := range w.find(strip(a).Text()) {
			w.state[r] = false
		}
	}
}

// forget is for resources that an object owns from now on.
func (w *walker) forget(arguments Node) {
	for a := range w.f.Children(arguments) {
		for _, r := range w.find(strip(a).Text()) {
			delete(w.state, r)
		}
	}
}

// assign forgets the old value of a variable, except in "p = next(p)", and what gets another owner.
func (w *walker) assign(n Node) {
	if n.Field("operator").Kind() != "=" {
		return
	}

	var (
		left, right = n.Field("left"), n.Field("right")
		value       = w.find(strip(right).Text())
	)

	// A member of a local struct is still local.
	if left.Field("operator").Kind() == "." && w.locals[left.Field("argument").Text()] {
		return
	}

	if left.Kind() != "identifier" || !w.locals[left.Text()] {
		for _, r := range value {
			delete(w.state, r)
		}

		return
	}

	old := w.find(left.Text())
	for _, r := range old {
		if !within(r.call, n) && !mentions(right, left.Text()) {
			delete(w.state, r)
		}
	}

	// "p = bigger" after "bigger = realloc(p, n)"
	if len(old) > 0 {
		for _, r := range value {
			r.names = append(r.names, left.Text())
		}
	}
}

// within reports whether offset is in n.
func within(offset int, n Node) bool { return offset >= n.Pos().Offset && offset < n.End().Offset }

func mentions(n Node, name string) bool {
	found := false

	n.Inspect(func(c Node) bool {
		found = found || c.Kind() == "identifier" && c.Text() == name
		return !found
	})

	return found
}

// construct finds the resources that a new object gets: "closer c(file)". That also looks like the
// declaration of a function.
func (w *walker) construct(n Node) {
	for c := range w.f.Children(n) {
		switch c.Kind() {
		case "init_declarator":
			if v := c.Field("value"); v.Kind() == "argument_list" || v.Kind() == "initializer_list" {
				w.forget(v)
			}
		case "function_declarator":
			w.forget(c.Field("parameters"))
		}
	}
}
