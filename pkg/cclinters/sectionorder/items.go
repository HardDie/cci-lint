package sectionorder

import (
	"path"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cdecl"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// item is something at file level that belongs to a section.
type item struct {
	section string
	rank    int    // the index of the section in the settings
	name    string // "" if it has none
	pos     ccsyntax.Position
	// start and end are the offsets of the whole item.
	start, end int
}

func (it item) isDirective() bool {
	switch it.section {
	case config.SectionIncludes, config.SectionConstants, config.SectionMacros:
		return true
	default:
		return false
	}
}

// collector walks the file level of a tree.
type collector struct {
	src        []byte
	names      *uses
	directives map[int]ccsyntax.Directive // by the offset of the "#"
	guard      int                        // the offset of the #define of the include guard, or -1
	functions  map[ccsyntax.Node]*cfunc.Func
	items      []item
	// macros is the number of items at the end that are macros with nothing in between.
	macros int
	// setting is set after a macro that may be there for the next #include.
	setting bool
}

func collect(p *ccanalysis.Pass, names *uses) []item {
	c := &collector{
		src: p.Src, names: names, guard: -1,
		directives: map[int]ccsyntax.Directive{}, functions: map[ccsyntax.Node]*cfunc.Func{},
	}

	directives := ccsyntax.Directives(p.Tokens(), p.Src)
	for _, d := range directives {
		c.directives[d.Hash.Pos.Offset] = d
	}

	if len(directives) > 1 && isGuard(p.Src, directives[0], directives[1]) {
		c.guard = directives[1].Hash.Pos.Offset
	}

	for _, f := range cfunc.All(p.Tree) {
		c.functions[f.Body.Parent()] = f
	}

	c.walk(p.Tree.Root())

	return c.items
}

func isGuard(src []byte, first, second ccsyntax.Directive) bool {
	if first.Name != "ifndef" && first.Name != "if" || second.Name != "define" || len(second.Args) == 0 {
		return false
	}

	// #ifndef A, #if !defined A or #if !defined(A)
	for _, t := range first.Args {
		if t.Is(src, second.Args[0].Text(src)) {
			return true
		}
	}

	return false
}

func (c *collector) walk(n ccsyntax.Node) {
	name, condition := n.Field("name"), n.Field("condition")

	for child := range n.Children() {
		if !child.IsNamed() || child.Kind() == "comment" || child == name || child == condition {
			continue
		}

		switch child.Kind() {
		case "preproc_if", "preproc_ifdef", "preproc_else", "preproc_elif", "preproc_elifdef",
			"linkage_specification", "namespace_definition", "declaration_list", "template_declaration":
			c.walk(child)
			continue
		}

		if d, ok := c.directives[child.Pos().Offset]; ok {
			switch d.Name {
			case "define":
				c.define(d)
				continue
			case "include", "import":
				c.include(d)
			}
		} else if !child.HasProblem() {
			c.declaration(child)
		}

		c.macros, c.setting = 0, false
	}
}

func (c *collector) define(d ccsyntax.Directive) {
	if len(d.Args) == 0 || d.Hash.Pos.Offset == c.guard {
		return
	}

	name := d.Args[0].Text(c.src)
	if len(d.Args) == 1 || len(d.Args) == 2 && d.Args[1].Is(c.src, name) || c.names.undef[name] > d.Hash.Pos.Offset {
		c.setting = true
		return
	}

	section := config.SectionConstants
	// Only a "(" right after the name starts parameters.
	if d.Args[1].Is(c.src, "(") && d.Args[1].Pos.Offset == d.Args[0].End {
		section = config.SectionMacros
	}

	c.directive(section, name, d)
	c.macros++
}

func (c *collector) include(d ccsyntax.Directive) {
	if len(d.Args) == 0 || d.Args[0].Kind != ccsyntax.TokenHeaderName {
		return
	}

	var (
		first = len(c.items) - c.macros
		kept  = c.items[:first]
	)

	for _, it := range c.items[first:] {
		if c.names.used(it.name) {
			kept = append(kept, it)
		} else {
			c.setting = true
		}
	}

	c.items = kept

	file := strings.Trim(d.Args[0].Text(c.src), `<>"`)
	if !c.setting && isHeader(file) {
		c.directive(config.SectionIncludes, file, d)
	}
}

func isHeader(file string) bool {
	switch strings.ToLower(path.Ext(file)) {
	case "", ".h", ".hh", ".hpp", ".hxx", ".h++":
		return true
	default:
		return false
	}
}

func (c *collector) directive(section, name string, d ccsyntax.Directive) {
	c.items = append(c.items, item{
		section: section, name: name, pos: d.Args[0].Pos,
		start: d.Hash.Pos.Offset, end: d.Args[len(d.Args)-1].End,
	})
}

func (c *collector) declaration(n ccsyntax.Node) {
	switch n.Kind() {
	case "function_definition":
		if f := c.functions[n]; f != nil {
			c.add(config.SectionFunctions, n, f.Name, f.Pos)
		}
	case "struct_specifier", "union_specifier", "enum_specifier", "class_specifier", "alias_declaration":
		c.named(config.SectionTypes, n, n.Field("name"))
	case "type_definition":
		name := n.Field("type").Field("name")
		if all := cdecl.All(n); len(all) > 0 {
			name = all[0].Name
		}

		c.named(config.SectionTypes, n, name)
	case "declaration":
		c.variables(n)
	}
}

// variables adds a declaration of variables or functions.
func (c *collector) variables(n ccsyntax.Node) {
	all := cdecl.All(n)
	for _, d := range all {
		if c.names.hasParamsMacro(d.Name) {
			return
		}

		if !d.Is(cdecl.Function) {
			c.named(config.SectionGlobals, n, d.Name)
			return
		}
	}

	if len(all) > 0 {
		c.named(config.SectionPrototypes, n, all[0].Name)
		return
	}

	name := n.Field("declarator")
	if name.Kind() == "init_declarator" {
		name = name.Field("declarator")
	}

	if name.Kind() == "qualified_identifier" { // int A::b = 1;
		c.named(config.SectionGlobals, n, name)
	}
}

func (c *collector) named(section string, n, name ccsyntax.Node) {
	pos := n.Pos()
	if !name.IsZero() {
		pos = name.Pos()
	}

	c.add(section, n, strings.Join(strings.Fields(name.Text()), " "), pos)
}

func (c *collector) add(section string, n ccsyntax.Node, name string, pos ccsyntax.Position) {
	c.items = append(c.items, item{
		section: section, name: name, pos: pos, start: n.Pos().Offset, end: n.End().Offset,
	})
}
