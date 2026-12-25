// Package bannedapi reports calls of functions, includes of headers and uses of names that the
// project does not want.
//
// The setting "identifiers" looks at every identifier and keyword of a file, also in macros and in all
// #if branches. Comments, literals, names of headers and of directives, and the texts of #error,
// #warning and #pragma do not count.
package bannedapi

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// New returns the banned-api linter; nil settings mean the default ones.
func New(settings *config.BannedAPISettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.BannedAPI
	}

	c := newChecker(settings)

	return &ccanalysis.Analyzer{
		Name: "banned-api",
		Doc:  "Reports calls of unsafe or unwanted functions, includes of unwanted headers and uses of unwanted names.",
		Load: ccanalysis.LoadSyntax,
		Run:  c.run,
	}
}

type include struct {
	path    *regexp.Regexp
	message string
}

type checker struct {
	// functions maps names without a leading "::" to messages.
	functions map[string]string
	// last has the last parts of the names in functions: "rand" for "std::rand".
	last        map[string]bool
	includes    []include
	identifiers []identifier
	err         error
	errOnce     sync.Once
}

func newChecker(settings *config.BannedAPISettings) *checker {
	c := &checker{functions: map[string]string{}, last: map[string]bool{}}

	add := func(functions []config.BannedFunction) {
		for _, f := range functions {
			name := strings.TrimPrefix(strings.Join(strings.Fields(f.Name), ""), "::")
			if name == "" {
				continue
			}

			// An entry without a message keeps the built-in one.
			if f.Message != "" || c.functions[name] == "" {
				c.functions[name] = f.Message
			}

			c.last[lastPart(name)] = true
		}
	}

	if settings.UseDefault {
		add(DefaultFunctions)
	}

	add(settings.Functions)

	var errs []error

	for _, i := range settings.Includes {
		re, err := regexp.Compile(i.Path)
		if err != nil {
			errs = append(errs, fmt.Errorf("includes: %w", err))
			continue
		}

		c.includes = append(c.includes, include{path: re, message: i.Message})
	}

	for _, i := range settings.Identifiers {
		re, err := regexp.Compile(i.Pattern)
		if err != nil {
			errs = append(errs, fmt.Errorf("identifiers: %w", err))
			continue
		}

		c.identifiers = append(c.identifiers, identifier{pattern: re, message: i.Message})
	}

	c.err = errors.Join(errs...)

	return c
}

func lastPart(name string) string { return name[strings.LastIndexByte(name, ':')+1:] }

// lookup finds the entry for a name as called.
func (c *checker) lookup(name string) (message string, ok bool) {
	name = strings.TrimPrefix(name, "::")

	if message, ok = c.functions[name]; ok {
		return message, true
	}

	// The C library is in std too.
	if plain, isStd := strings.CutPrefix(name, "std::"); isStd && !strings.Contains(plain, "::") {
		message, ok = c.functions[plain]
	}

	return message, ok
}

type call struct {
	pos ccsyntax.Position
	// last is the offset of the last part of the name.
	last int
	name string
}

func (c *checker) run(p *ccanalysis.Pass) error {
	var (
		tokens     = p.Tokens()
		directives = ccsyntax.Directives(tokens, p.Src)
		own        = map[string]bool{}
		calls      []call
		reported   = map[int]bool{}
	)

	for _, d := range directives {
		switch d.Name {
		case "include", "include_next", "import":
			c.checkInclude(p, d)
		case "define":
			if len(d.Args) > 0 {
				own[d.Args[0].Text(p.Src)] = true
			}

			calls = append(calls, c.macroCalls(p.Src, d)...)
		}
	}

	// Most files have none of the names, and need no walk over the tree.
	if c.mentioned(p.Src, tokens) {
		calls = append(calls, c.treeCalls(p.Tree)...)
	}

	if len(calls) > 0 {
		addOwnFunctions(p.Tree, c.last, own)
	}

	for _, call := range calls {
		message, ok := c.lookup(call.name)
		if !ok || own[strings.TrimPrefix(call.name, "::")] {
			continue
		}

		p.Reportf(call.pos, "call of banned function '%s'%s", call.name, suffix(message))

		reported[call.pos.Offset], reported[call.last] = true, true
	}

	if len(c.identifiers) > 0 {
		c.checkIdentifiers(p, tokens, reported)
	}

	var err error

	c.errOnce.Do(func() { err = c.err })

	return err
}

func suffix(message string) string {
	if message == "" {
		return ""
	}

	return ": " + message
}

func (c *checker) checkInclude(p *ccanalysis.Pass, d ccsyntax.Directive) {
	if len(d.Args) == 0 || d.Args[0].Kind != ccsyntax.TokenHeaderName {
		return
	}

	name := d.Args[0].Text(p.Src)
	name = name[1 : len(name)-1]

	for _, i := range c.includes {
		if i.path.MatchString(name) {
			p.Reportf(d.Args[0].Pos, "include of banned header '%s'%s", name, suffix(i.message))
			return
		}
	}
}

func (c *checker) mentioned(src []byte, tokens []ccsyntax.Token) bool {
	for _, t := range tokens {
		if t.Kind == ccsyntax.TokenIdent && !t.Directive && c.last[string(src[t.Pos.Offset:t.End])] {
			return true
		}
	}

	return false
}

func (c *checker) treeCalls(tree *ccsyntax.Tree) []call {
	var (
		calls []call
		over  overloads
	)

	tree.Reliable(func(n ccsyntax.Node) {
		fn := n.Field("function")

		name := nodeName(fn)
		if !c.last[lastPart(name)] || n.Parent().Field("condition") == n && strings.HasPrefix(n.Parent().Kind(), "preproc_") {
			return
		}

		// C++ in a file read as C: "a::gets()" is an error and then a call of gets.
		before := strings.TrimRight(string(tree.Source()[max(0, fn.Pos().Offset-16):fn.Pos().Offset]), " \t\r\n")
		if strings.HasSuffix(before, "::") {
			return
		}

		if tree.Language() == ccsyntax.CPP && over.isCall(n) {
			return
		}

		calls = append(calls, call{pos: fn.Pos(), last: lastOffset(fn), name: name})
	}, "call_expression")

	return calls
}

// nodeName returns the name of a function with its scopes and without template arguments,
// or "" for anything but a plain or qualified name.
func nodeName(n ccsyntax.Node) string {
	switch n.Kind() {
	case "identifier", "namespace_identifier", "field_identifier", "type_identifier":
		return n.Text()
	case "template_function", "template_type":
		return nodeName(n.Field("name"))
	case "qualified_identifier":
		return nodeName(n.Field("scope")) + "::" + nodeName(n.Field("name"))
	default:
		return ""
	}
}

// lastOffset returns where the last part of a name that nodeName knows starts.
func lastOffset(n ccsyntax.Node) int {
	for {
		switch n.Kind() {
		case "template_function", "template_type", "qualified_identifier":
			n = n.Field("name")
		default:
			return n.Pos().Offset
		}
	}
}

// addOwnFunctions adds the functions that the file defines and the methods that it declares.
// Their unqualified calls may be meant, so they are not calls of the library.
func addOwnFunctions(tree *ccsyntax.Tree, names, own map[string]bool) {
	tree.Root().Inspect(func(n ccsyntax.Node) bool {
		if n.Kind() != "function_declarator" {
			return true
		}

		declarator := n.Field("declarator")

		name := lastPart(nodeName(declarator))
		if !names[name] {
			return true
		}

		up := n.Parent()
		for strings.HasSuffix(up.Kind(), "_declarator") {
			up = up.Parent()
		}

		if declarator.Kind() == "field_identifier" || up.Kind() == "function_definition" || up.Kind() == "ERROR" {
			own[name] = true
		}

		return true
	})
}

// macroCalls finds "name(" in the body of a #define, which the parser keeps as text.
func (c *checker) macroCalls(src []byte, d ccsyntax.Directive) []call {
	var calls []call

	for i := 1; i+1 < len(d.Args); i++ {
		t := d.Args[i]
		if t.Kind != ccsyntax.TokenIdent || !c.last[string(src[t.Pos.Offset:t.End])] || !d.Args[i+1].Is(src, "(") {
			continue
		}

		// The C lexer gives "::" as two tokens; such a name is left out.
		first, name := i, t.Text(src)
		for first > 1 && d.Args[first-1].Is(src, "::") {
			name, first = "::"+name, first-1

			if prev := d.Args[first-1]; first > 1 && prev.Kind == ccsyntax.TokenIdent && !isStatementKeyword(prev.Text(src)) {
				name, first = prev.Text(src)+name, first-1
			}
		}

		if first == 1 || mayPrecedeCall(src, d.Args, first-1) {
			calls = append(calls, call{pos: d.Args[first].Pos, last: t.Pos.Offset, name: name})
		}
	}

	return calls
}

// mayPrecedeCall tells a call from a member, a declaration and a pasted name.
func mayPrecedeCall(src []byte, args []ccsyntax.Token, i int) bool {
	t := args[i]

	switch t.Kind {
	case ccsyntax.TokenIdent:
		// "#define COPY strcpy(a, b)" and "return strcpy(a, b)"
		return i == 0 || isStatementKeyword(t.Text(src))
	case ccsyntax.TokenPunct:
		switch t.Text(src) {
		case ".", "->", "*", "&", ">", ":", "#", "##", "~":
			return false
		}

		return true
	default:
		return false
	}
}

func isStatementKeyword(s string) bool {
	return s == "return" || s == "else" || s == "do"
}
