// Package zeroinit is the zero-init linter: local variables that get their first value too late.
//
// "memset" reports memset(&x, 0, sizeof(x)) and bzero, if x is a local variable of the same block
// and nothing uses it in between. The size must be sizeof of the variable or of its type. A memset
// in an inner block, or after a label, may run at another time and is not reported.
//
// There is no fix. memset also clears the padding bytes and the longer members of a union in a
// struct, {0} does not have to. That matters if the bytes are compared, hashed or sent. For the
// same reason unions and arrays of them are not reported.
//
// "uninitialized" reports local arrays, structs and unions without an initializer, also if a loop
// or a call fills them later. Only one thing is as good as an initializer: the first use gives a
// value to the whole variable, as in "x = f();" or "memcpy(&x, p, sizeof(x));".
//
// A struct is known by its keyword, or by a typedef in the same file. In C++ it may have a
// constructor, and "= {}" calls it instead of filling the bytes with zero. So there only built-in
// types count, and structs whose definition is in the file and has nothing but such members.
//
// Not reported are arrays with a size that may be variable: they can't have an initializer. A name
// in lower case may be a variable. In C++, neither are variables that a goto or a case may jump
// over, because an initializer is an error there. The parser does not understand an attribute
// after the name, so functions with one are skipped.
package zeroinit

import (
	"slices"
	"sort"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cdecl"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "zero-init"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.ZeroInitSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.ZeroInit
	}

	s := *settings

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports memset for new variables, and arrays and structs without an initializer.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			run(p, s)
			return nil
		},
	}
}

type checker struct {
	*ccanalysis.Pass

	settings config.ZeroInitSettings
	types    types
	fn       *cfunc.Func
	// declared has the names of the variables and parameters of fn; nil until it is needed.
	declared map[string]bool
}

func run(p *ccanalysis.Pass, s config.ZeroInitSettings) {
	if !s.Memset && !s.Uninitialized {
		return
	}

	c := &checker{Pass: p, settings: s, types: newTypes(p)}

	for _, f := range cfunc.All(p.Tree) {
		c.fn, c.declared = f, nil
		c.walk(f.Body)
	}
}

func (c *checker) walk(n ccsyntax.Node) {
	if n.Kind() == "declaration" && c.isPlainLocal(n) {
		c.checkDeclaration(n)
	}

	for child := range c.fn.Children(n) {
		c.walk(child)
	}
}

// isPlainLocal reports whether n declares variables of a block that may have an initializer.
func (c *checker) isPlainLocal(n ccsyntax.Node) bool {
	switch parent := n.Parent().Kind(); {
	case parent == "compound_statement", strings.HasPrefix(parent, "preproc_"):
	case parent == "case_statement" && c.Lang == ccsyntax.C:
	default:
		return false
	}

	for child := range n.Children() {
		if child.Kind() == "storage_class_specifier" && child.Text() != "auto" && child.Text() != "register" {
			return false
		}
	}

	tokens := c.Tokens()
	start := c.tokenAt(n.Pos().Offset)

	// The parser may have skipped a macro in front, and that may be "static".
	for i := start - 1; i >= 0; i-- {
		if !tokens[i].IsComment() {
			if tokens[i].Kind == ccsyntax.TokenIdent && !tokens[i].Directive {
				return false
			}

			break
		}
	}

	if c.Lang == ccsyntax.CPP {
		for i := c.tokenAt(c.fn.Body.Pos().Offset); i < start; i++ {
			if tokens[i].Is(c.Src, "goto") {
				return false
			}
		}
	}

	return true
}

func (c *checker) checkDeclaration(n ccsyntax.Node) {
	typ := n.Field("type")

	for child := range n.Children() {
		if child.Pos().Offset < typ.End().Offset || child.Kind() == "init_declarator" {
			continue
		}

		d, ok := cdecl.Parse(child)
		if ok && d.Name.Kind() == "identifier" && c.endsAt(child.End().Offset) && c.hasFixedSize(d) {
			c.checkVariable(n, typ, d, child.End().Offset)
		}
	}
}

// endsAt reports whether a declarator is over at offset. A macro that the parser has skipped may
// be an initializer.
func (c *checker) endsAt(offset int) bool {
	tokens := c.Tokens()

	for i := c.tokenAt(offset); i < len(tokens); i++ {
		if !tokens[i].IsComment() {
			return tokens[i].Is(c.Src, ";") || tokens[i].Is(c.Src, ",")
		}
	}

	return false
}

// checkVariable checks the variable d of decl. Its declarator is over at end.
func (c *checker) checkVariable(decl, typ ccsyntax.Node, d cdecl.Declarator, end int) {
	name := d.Name.Text()
	keyword := c.types.keyword(typ)

	first, afterLabel := c.firstUse(decl, name, end)
	set := setterOf(first, name, typ, d)

	if set == setZero && c.settings.Memset && !afterLabel && keyword != "union" &&
		(c.Lang == ccsyntax.C || c.types.isPlain(typ, d)) {
		zero := "{0}"
		if c.Lang == ccsyntax.CPP {
			zero = "{}"
		}

		c.Reportf(first.Pos(), "initialize '%s' with %s instead of memset", name, zero)

		return
	}

	if set != setNothing || !c.settings.Uninitialized {
		return
	}

	switch {
	case d.Is(cdecl.Array):
		if c.Lang == ccsyntax.C || c.types.isPlain(typ, d) {
			c.Reportf(d.Name.Pos(), "array '%s' has no initializer", name)
		}
	case len(d.Layers) == 0 && keyword != "":
		c.Reportf(d.Name.Pos(), "%s '%s' has no initializer", keyword, name)
	}
}

// firstUse returns the statement with the first use of name after offset, if it stands in the
// block of decl, and whether a jump may lead to a place between them.
func (c *checker) firstUse(decl ccsyntax.Node, name string, offset int) (stmt ccsyntax.Node, afterLabel bool) {
	var (
		block  = decl.Parent()
		tokens = c.Tokens()
		end    = block.End().Offset
		i      = c.tokenAt(offset)
	)

	for ; i < len(tokens) && tokens[i].Pos.Offset < end; i++ {
		if tokens[i].Is(c.Src, name) && !tokens[i-1].Is(c.Src, ".") && !tokens[i-1].Is(c.Src, "->") {
			break
		}
	}

	if i == len(tokens) || tokens[i].Pos.Offset >= end {
		return ccsyntax.Node{}, false
	}

	use := tokens[i].Pos.Offset

	for n := range block.Children() {
		switch {
		case n.Pos().Offset < offset:
		case n.End().Offset > use:
			return n, afterLabel
		case n.Kind() == "labeled_statement":
			afterLabel = true
		}
	}

	return ccsyntax.Node{}, false
}

// tokenAt returns the index of the first token that starts at offset or later.
func (c *checker) tokenAt(offset int) int {
	tokens := c.Tokens()
	return sort.Search(len(tokens), func(i int) bool { return tokens[i].Pos.Offset >= offset })
}

// hasFixedSize reports whether d is surely no array of variable length.
func (c *checker) hasFixedSize(d cdecl.Declarator) bool {
	for _, l := range d.Layers {
		if l.Kind == cdecl.Array && !c.isConstant(l.Node.Field("size")) {
			return false
		}
	}

	return true
}

func (c *checker) isConstant(size ccsyntax.Node) bool {
	constant := !size.IsZero()

	size.Inspect(func(n ccsyntax.Node) bool {
		switch n.Kind() {
		case "sizeof_expression":
			// "sizeof(a) * b" may be read as sizeof of a cast.
			constant = constant && n.Field("value").Kind() != "cast_expression"
			return false
		case "field_identifier":
			constant = false
		case "identifier":
			constant = constant && n.Text() == strings.ToUpper(n.Text()) && !c.isDeclared(n.Text())
		}

		return constant
	})

	return constant
}

// isDeclared reports whether name is a variable or a parameter of the function.
func (c *checker) isDeclared(name string) bool {
	if c.declared == nil {
		c.declared = map[string]bool{}

		c.fn.Body.Parent().Inspect(func(n ccsyntax.Node) bool {
			switch n.Kind() {
			case "declaration":
				for _, d := range cdecl.All(n) {
					c.declared[d.Name.Text()] = true
				}
			case "parameter_declaration":
				if d, ok := cdecl.Parse(n.Field("declarator")); ok {
					c.declared[d.Name.Text()] = true
				}
			}

			return true
		})
	}

	return c.declared[name]
}

// setter is what a statement does to a variable.
type setter int

const (
	setNothing setter = iota
	// setAll gives a value to the whole variable.
	setAll
	// setZero is setAll with zero bytes.
	setZero
)

// setterOf looks for "x = ..." and calls such as memset(&x, 0, sizeof(x)).
func setterOf(stmt ccsyntax.Node, name string, typ ccsyntax.Node, d cdecl.Declarator) setter {
	if stmt.Kind() != "expression_statement" {
		return setNothing
	}

	n := unwrap(firstNamed(stmt))

	if n.Kind() == "assignment_expression" {
		if n.Field("operator").Kind() == "=" && n.Field("left").Text() == name && !uses(n.Field("right"), name) {
			return setAll
		}

		return setNothing
	}

	if n.Kind() != "call_expression" {
		return setNothing
	}

	var args []ccsyntax.Node

	for arg := range n.Field("arguments").Children() {
		if arg.IsNamed() && arg.Kind() != "comment" {
			args = append(args, unwrap(arg))
		}
	}

	if len(args) < 2 || !isWhole(args[0], args[len(args)-1], name, typ, d) {
		return setNothing
	}

	function := n.Field("function").Text()

	switch strings.TrimPrefix(strings.TrimPrefix(function, "std"), "::") {
	case "bzero":
		if len(args) == 2 {
			return setZero
		}
	case "memset":
		if len(args) == 3 && isZero(args[1].Text()) {
			return setZero
		}

		return setAll
	case "memcpy", "memmove":
		if !uses(args[1], name) {
			return setAll
		}
	}

	return setNothing
}

func isZero(text string) bool {
	return slices.Contains([]string{"0", "0x0", "0x00", "0u", "0U", `'\0'`}, text)
}

// isWhole reports whether target and size stand for the whole variable.
func isWhole(target, size ccsyntax.Node, name string, typ ccsyntax.Node, d cdecl.Declarator) bool {
	switch target.Kind() {
	case "pointer_expression":
		if target.Field("operator").Kind() != "&" || unwrap(target.Field("argument")).Text() != name {
			return false
		}
	case "identifier":
		// An array, maybe by a typedef. The target of a pointer is another variable.
		if target.Text() != name || d.Is(cdecl.Pointer) {
			return false
		}
	default:
		return false
	}

	if size.Kind() != "sizeof_expression" {
		return false
	}

	of := size.Field("type")
	if of.IsZero() {
		of = unwrap(size.Field("value"))
	}

	return of.Text() == name || len(d.Layers) == 0 && typeName(of) == typeName(typ)
}

// typeName returns the type as text, without the keyword and the body of a struct.
func typeName(n ccsyntax.Node) string {
	if n.Kind() == "type_descriptor" && n.Field("declarator").IsZero() {
		n = n.Field("type")
	}

	if name := n.Field("name"); isStruct(n) && !name.IsZero() {
		n = name
	}

	return strings.Join(strings.Fields(n.Text()), " ")
}

// unwrap removes casts and parentheses.
func unwrap(n ccsyntax.Node) ccsyntax.Node {
	for {
		switch n.Kind() {
		case "cast_expression":
			n = n.Field("value")
		case "parenthesized_expression":
			n = firstNamed(n)
		default:
			return n
		}
	}
}

func firstNamed(n ccsyntax.Node) ccsyntax.Node {
	for c := range n.Children() {
		if c.IsNamed() && c.Kind() != "comment" {
			return c
		}
	}

	return ccsyntax.Node{}
}

func uses(n ccsyntax.Node, name string) bool {
	found := false

	n.Inspect(func(n ccsyntax.Node) bool {
		found = found || n.Kind() == "identifier" && n.Text() == name
		return !found
	})

	return found
}
