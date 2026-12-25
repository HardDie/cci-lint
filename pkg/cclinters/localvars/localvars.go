// Package localvars is the local-vars linter: functions with too many local variables.
//
// Each name declared in the body counts, at any depth: also static ones, those in the head of a
// for or an if, those in lambdas, and each name of a structured binding. The same name in two
// blocks, or in two branches of an #if, is two variables.
//
// Not counted are parameters, also those of lambdas and catch, captures, extern declarations,
// functions and types. Variables that a macro declares can't be seen.
//
// Functions of local classes are measured by themselves and not as a part of the function around.
package localvars

import (
	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cdecl"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "local-vars"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.LocalVarsSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.LocalVars
	}

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports functions with too many local variables.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			for _, f := range cfunc.All(p.Tree) {
				if n := variables(f, p.Lang); n > settings.Max {
					p.Reportf(f.Pos, "function '%s' has %d local variables, max is %d", f.Name, n, settings.Max)
				}
			}

			return nil
		},
	}
}

func variables(f *cfunc.Func, lang ccsyntax.Language) int {
	total := 0

	var walk func(n cfunc.Node)

	walk = func(n cfunc.Node) {
		switch n.Kind() {
		case "declaration":
			if !isExtern(n) {
				for _, d := range cdecl.All(n) {
					total += names(d, lang)
				}
			}
		case "for_range_loop":
			if d, ok := cdecl.Parse(n.Field("declarator")); ok {
				total += names(d, lang)
			}
		}

		for c := range f.Children(n) {
			walk(c)
		}
	}

	for _, n := range f.Code() {
		walk(n)
	}

	return total
}

// names returns how many variables d declares.
func names(d cdecl.Declarator, lang ccsyntax.Language) int {
	if d.Is(cdecl.Function) {
		if lang == ccsyntax.CPP && maybeArguments(d.Layers[0].Node.Field("parameters")) {
			return 1
		}

		return 0
	}

	if d.Name.Kind() != "structured_binding_declarator" {
		return 1
	}

	count := 0

	for c := range d.Name.Children() {
		if c.Kind() == "identifier" {
			count++
		}
	}

	return count
}

// maybeArguments reports whether the parameters of a function can be the arguments of a
// constructor: "T a(b, c);". In a function body they nearly always are.
func maybeArguments(params ccsyntax.Node) bool {
	found := false

	for c := range params.Children() {
		if !c.IsNamed() || c.Kind() == "comment" {
			continue
		}

		if c.Kind() != "parameter_declaration" {
			return false
		}

		for part := range c.Children() {
			if kind := part.Kind(); kind != "type_identifier" && kind != "qualified_identifier" {
				return false // "int", "const T", "T *", "T name"
			}
		}

		found = true
	}

	return found
}

func isExtern(n ccsyntax.Node) bool {
	for c := range n.Children() {
		if c.Kind() == "storage_class_specifier" && c.Text() == "extern" {
			return true
		}
	}

	return false
}
