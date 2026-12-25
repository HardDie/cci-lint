// Package gotocleanup reports goto that is used for more than a jump to the cleanup at the end of a
// function.
//
// The label is judged at each goto. A jump goes back if its label stands before it; a label that is
// not in the function, for example because a macro has it, says nothing.
//
// A cleanup is the code from a label to the end of the function, if the label is not in a block and
// a goto before it uses it. A return in there is early if it is in an if, a loop or a switch, or in
// front of code that can't be reached, and what would run after it is a part of the cleanup. A
// return at the end of the code of one label is not early.
//
// A lambda has its own labels.
package gotocleanup

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "goto-cleanup"

// release matches the names of functions that give something back: "fclose", "Hunk_Free", not "closest".
var release = regexp.MustCompile(
	`(?i:free|close|release|destroy|unlock|delete|dispose|clean_?up|deinit|shutdown|unref|unmap|unlink)` +
		`(?:$|[^a-z]|dir|socket|addrinfo)`)

type node = ccsyntax.Node

// New creates the linter; nil settings mean the defaults.
func New(settings *config.GotoCleanupSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.GotoCleanup
	}

	var (
		c       = checker{forwardOnly: settings.ForwardOnly, earlyExit: settings.EarlyExit}
		err     error
		errOnce sync.Once
	)

	for _, label := range settings.Labels {
		re, reErr := regexp.Compile(label)
		if reErr != nil {
			err = fmt.Errorf("labels: %w", reErr)
			break
		}

		c.labels = append(c.labels, re)
	}

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Checks that goto only jumps forward to a cleanup at the end of a function.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			if err != nil {
				var once error

				errOnce.Do(func() { once = err }) // one error for the run, not one per file

				return once
			}

			for _, f := range cfunc.All(p.Tree) {
				c.check(p, f)
			}

			return nil
		},
	}
}

type checker struct {
	labels      []*regexp.Regexp
	forwardOnly bool
	earlyExit   bool
}

// allowed reports whether goto may use the label.
func (c *checker) allowed(label string) bool {
	return len(c.labels) == 0 ||
		slices.ContainsFunc(c.labels, func(re *regexp.Regexp) bool { return re.MatchString(label) })
}

// scope is a function or a lambda: goto can't leave it.
type scope struct {
	f                      *cfunc.Func
	body                   node
	gotos, labels, returns []node
	// cleanups are the labels that start a cleanup.
	cleanups []node
}

func (c *checker) check(p *ccanalysis.Pass, f *cfunc.Func) {
	body := f.Body
	if body.Kind() == "try_statement" {
		body = body.Field("body")
	}

	scopes := []*scope{{f: f, body: body}}

	var visit func(s *scope, n node)

	visit = func(s *scope, n node) {
		switch n.Kind() {
		case "lambda_expression":
			s = &scope{f: f, body: n.Field("body")}
			scopes = append(scopes, s)
		case "goto_statement":
			s.gotos = append(s.gotos, n)
		case "labeled_statement":
			s.labels = append(s.labels, n)
		case "return_statement":
			s.returns = append(s.returns, n)
		}

		for child := range f.Children(n) {
			visit(s, child)
		}
	}

	for _, n := range f.Code() {
		visit(scopes[0], n)
	}

	for _, s := range scopes {
		c.checkGotos(p, s)

		if c.earlyExit {
			c.checkReturns(p, s)
		}
	}
}

func (c *checker) checkGotos(p *ccanalysis.Pass, s *scope) {
	for _, g := range s.gotos {
		name := labelOf(g)

		if !c.allowed(name) {
			p.Reportf(g.Pos(), "goto to label '%s', which is not one of the allowed ones", name)
		}

		// A label may stand in several #if branches.
		before, after := false, false

		for _, l := range s.labels {
			if labelOf(l) == name {
				before = before || isBefore(l, g)
				after = after || isBefore(g, l)
			}
		}

		if c.forwardOnly && before && !after {
			p.Reportf(g.Pos(), "goto jumps back to '%s'", name)
		}
	}
}

// checkReturns looks at the code from the first cleanup label to the end of the function.
func (c *checker) checkReturns(p *ccanalysis.Pass, s *scope) {
	for _, l := range s.labels {
		if s.atTopLevel(l) && c.allowed(labelOf(l)) && slices.ContainsFunc(s.gotos, func(g node) bool {
			return labelOf(g) == labelOf(l) && isBefore(g, l)
		}) {
			s.cleanups = append(s.cleanups, l)
		}
	}

	for _, r := range s.returns {
		if isBefore(r, s.body) || r.Pos().Offset >= s.body.End().Offset {
			continue // in a constructor's initializers or in the handler of a function try block
		}

		label := ""

		for _, l := range s.cleanups {
			if isBefore(l, r) {
				label = labelOf(l)
			}
		}

		if label != "" && c.skipsWork(s, r) {
			p.Reportf(r.Pos(), "return in the cleanup after '%s' skips the rest of it", label)
		}
	}
}

// skipsWork reports whether the code would do something after r if r was not there.
func (c *checker) skipsWork(s *scope, r node) bool {
	nested := !s.atTopLevel(r)
	work := false

	for n := r; n != s.body; n = n.Parent() {
		if !nested && strings.HasPrefix(n.Parent().Kind(), "preproc_") {
			return false // r ends the code of its #if branch, what follows is for the other ones
		}

		// Other cases of a switch, and other branches, do not come after this one.
		if n.Kind() == "case_statement" || !isList(n.Parent()) {
			continue
		}

		for next := range s.f.Children(n.Parent()) {
			switch {
			case !isBefore(n, next) || isBranch(next):
				continue
			case !nested && next.Kind() == "labeled_statement":
				return false // r ends the block before that label
			case next.Kind() == "return_statement":
				return work
			}

			work = work || s.isJumpToCleanup(next) || c.works(s, next)
		}
	}

	return work && nested // code after the last return can't be reached and is not a cleanup
}

func (s *scope) isJumpToCleanup(n node) bool {
	return n.Kind() == "goto_statement" &&
		slices.ContainsFunc(s.cleanups, func(l node) bool { return labelOf(l) == labelOf(n) })
}

// works reports whether n does a part of the cleanup.
//
// Without a list of labels it is not known which of them start a cleanup, and a label is as often
// in the middle of ordinary code. So there only the release of something counts.
func (c *checker) works(s *scope, n node) bool {
	switch n.Kind() {
	case "delete_expression":
		return true
	case "call_expression":
		if len(c.labels) > 0 || release.MatchString(n.Field("function").Text()) {
			return true
		}
	case "return_statement", "lambda_expression":
		return false
	}

	for child := range s.f.Children(n) {
		if c.works(s, child) {
			return true
		}
	}

	return false
}

// atTopLevel reports whether only labels and #if are around n in the body.
func (s *scope) atTopLevel(n node) bool {
	for n = n.Parent(); n != s.body; n = n.Parent() {
		if !isList(n) || n.Kind() == "compound_statement" || n.Kind() == "case_statement" {
			return false
		}
	}

	return true
}

// isList reports whether the children of n are statements that run one after another.
func isList(n node) bool {
	switch n.Kind() {
	case "compound_statement", "case_statement", "labeled_statement", "preproc_if", "preproc_ifdef":
		return true
	default:
		return isBranch(n)
	}
}

func isBranch(n node) bool {
	switch n.Kind() {
	case "preproc_else", "preproc_elif", "preproc_elifdef":
		return true
	default:
		return false
	}
}

func isBefore(a, b node) bool { return a.Pos().Offset < b.Pos().Offset }

// labelOf returns the label of a goto or of a labeled statement.
func labelOf(n node) string { return n.Field("label").Text() }
