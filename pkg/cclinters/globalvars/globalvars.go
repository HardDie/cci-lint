// Package globalvars is the global-vars linter: variables at file level that the program can change
// (golangci-lint analog: gochecknoglobals).
//
// What counts is what stands at file level, also in extern "C", in a namespace and in #if, and the
// definitions of static members outside of their class. "const char *p" can change, "char *const p"
// can't. A reference is only another name, so it does not count.
//
// A name in upper case after the body of a struct is taken for a macro, as in "struct a { ... } PACKED;".
//
// Not reported are extern declarations, because the definition is, and types that are const
// through a typedef of the same file. Static variables in functions are not global.
package globalvars

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cdecl"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "global-vars"

type node = ccsyntax.Node

// New creates the linter; nil settings mean the defaults.
func New(settings *config.GlobalVarsSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.GlobalVars
	}

	var (
		once        sync.Once
		errs        []error
		ignore      []*regexp.Regexp
		allowStatic = settings.AllowStatic
	)

	for _, i := range settings.Ignore {
		re, err := regexp.Compile(i)
		if err != nil {
			errs = append(errs, fmt.Errorf("ignore: %w", err))
			continue
		}

		ignore = append(ignore, re)
	}

	badSettings := errors.Join(errs...)

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports global variables that are not const.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			if badSettings != nil {
				var err error

				once.Do(func() { err = badSettings }) // not again for every file

				return err
			}

			c := &checker{pass: p, allowStatic: allowStatic, ignore: ignore, seen: map[string]bool{}, consts: map[string]bool{}}
			c.walk(p.Tree.Root(), false)

			return nil
		},
	}
}

type checker struct {
	pass        *ccanalysis.Pass
	allowStatic bool
	ignore      []*regexp.Regexp
	// seen has the reported names: "int a;" may be repeated in C.
	seen map[string]bool
	// consts are the typedefs of const types so far.
	consts map[string]bool
}

// walk looks at the children of n, which is at file level. local means that they are in an
// unnamed namespace, which is like static.
func (c *checker) walk(n node, local bool) {
	name, condition := n.Field("name"), n.Field("condition")

	for child := range n.Children() {
		if !child.IsNamed() || child == name || child == condition {
			continue
		}

		switch child.Kind() {
		case "preproc_if", "preproc_ifdef", "preproc_else", "preproc_elif", "preproc_elifdef",
			"linkage_specification", "declaration_list", "template_declaration":
			c.walk(child, local)
		case "namespace_definition":
			c.walk(child, local || child.Field("name").IsZero())
		case "type_definition", "alias_declaration":
			c.typedef(child)
		case "declaration":
			if !child.HasProblem() {
				c.declaration(child, local)
			}
		}
	}
}

func (c *checker) typedef(n node) {
	if n.Kind() == "alias_declaration" { // using T = const int;
		typ := n.Field("type")
		if d := typ.Field("declarator"); d.IsZero() && c.isConst(typ) {
			c.consts[n.Field("name").Text()] = true
		}

		return
	}

	for _, d := range cdecl.All(n) {
		if c.isConstant(n, d) {
			c.consts[d.Name.Text()] = true
		}
	}
}

func (c *checker) declaration(n node, local bool) {
	var isExtern, isStatic bool

	for s := range n.Children() {
		if s.Kind() == "storage_class_specifier" {
			isExtern = isExtern || s.Text() == "extern"
			isStatic = isStatic || s.Text() == "static"
		}
	}

	if (isStatic || local) && c.allowStatic {
		return
	}

	// extern "C" int a; is a declaration too.
	if parent := n.Parent(); parent.Kind() == "linkage_specification" {
		isExtern = true
	}

	for child := range n.Children() {
		hasValue := child.Kind() == "init_declarator"

		d, ok := cdecl.Parse(child)
		if child == n.Field("type") {
			continue
		}

		if !ok {
			d, ok = member(child)
		}

		if !ok || d.Name.IsZero() || isExtern && !hasValue || d.Is(cdecl.Function) || d.Is(cdecl.Reference) ||
			c.isConstant(n, d) || c.isPrototype(d.Name) || isAttribute(n, child) {
			continue
		}

		c.report(d)
	}
}

// member reads the declarator of "int A::b = 1;".
func member(n node) (cdecl.Declarator, bool) {
	var layers []cdecl.Layer

	for {
		switch n.Kind() {
		case "init_declarator":
			n = n.Field("declarator")
		case "pointer_declarator":
			layers = append([]cdecl.Layer{{Kind: cdecl.Pointer, Node: n}}, layers...)
			n = n.Field("declarator")
		case "array_declarator":
			layers = append([]cdecl.Layer{{Kind: cdecl.Array, Node: n}}, layers...)
			n = n.Field("declarator")
		case "qualified_identifier":
			return cdecl.Declarator{Name: n, Layers: layers}, true
		default:
			return cdecl.Declarator{}, false
		}
	}
}

// isConstant reports whether the variable itself is const. For an array, that is its items.
func (c *checker) isConstant(n node, d cdecl.Declarator) bool {
	if hasQualifier(n, "constexpr") {
		return true
	}

	for _, l := range d.Layers {
		if l.Kind != cdecl.Array {
			return hasQualifier(l.Node, "const")
		}
	}

	return c.isConst(n)
}

// isConst reports whether the type of n, a declaration or a type_descriptor, is const.
func (c *checker) isConst(n node) bool {
	return hasQualifier(n, "const") || c.consts[n.Field("type").Text()]
}

func hasQualifier(n node, qualifier string) bool {
	for q := range n.Children() {
		if q.Kind() == "type_qualifier" && q.Text() == qualifier {
			return true
		}
	}

	return false
}

// isPrototype finds functions that look like variables to the parser: "int f PROTO((int a));", where
// the name may also be PROTO, and in C++ "int f(void (*g)());".
func (c *checker) isPrototype(name node) bool {
	src, end := c.pass.Src, name.End().Offset
	rest := strings.TrimLeft(string(src[end:min(end+maxMacro, len(src))]), " \t\r\n")

	return prototype.MatchString(rest) && !strings.HasPrefix(rest, "__attribute")
}

// isAttribute finds a macro after a definition, as in "struct a { ... } PACKED;".
func isAttribute(declaration, declarator node) bool {
	const minLength = 3 // "} A;" is more likely a variable

	return declarator.Kind() == "identifier" && !declaration.Field("type").Field("body").IsZero() &&
		len(declarator.Text()) >= minLength && attribute.MatchString(declarator.Text())
}

var attribute = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)

// maxMacro is the number of bytes to look at after a name.
const maxMacro = 80

var prototype = regexp.MustCompile(`^(?:[A-Za-z_]\w*\s*)?\(\s*\(|` +
	`^\(\s*(?:void|bool|char|short|int|long|float|double|unsigned|signed)\s*(?:\(\s*\*|[*&,)]|\s[A-Za-z_])`)

func (c *checker) report(d cdecl.Declarator) {
	name := strings.Join(strings.Fields(d.Name.Text()), "")
	if c.seen[name] {
		return
	}

	for _, re := range c.ignore {
		if re.MatchString(name) {
			return
		}
	}

	c.seen[name] = true

	c.pass.Reportf(d.Name.Pos(), "global variable '%s' is not const", name)
}
