// Package magicnumbers is the magic-numbers linter: numbers in functions whose meaning has no name
// (golangci-lint analog: mnd).
//
// A number has a name if it is all that a variable gets when it is declared: "int limit = 50;".
// Everything in the value of a constant has one too: "const int day = 24 * 60 * 60;". Only the
// arguments of calls there count: "const int n = read(32);" says nothing about 32.
//
// Not looked at are tables in braces, enums, bit-fields, attributes, assembly, static assertions,
// preprocessor lines and code outside of functions.
package magicnumbers

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/cfunc"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "magic-numbers"

// Places that are never reported, besides those of the settings.
const (
	// placeNone is where a number has a name, or where it is not known what it does.
	placeNone = ""
	// placeConstant is the value of a constant: all operations in it have a name too.
	placeConstant = "constant"
)

type node = ccsyntax.Node

// New creates the linter; nil settings mean the defaults.
func New(settings *config.MagicNumbersSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.MagicNumbers
	}

	s := *settings

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports numbers in functions that should be a named constant.",
		Load: ccanalysis.LoadSyntax,
		Run: func(p *ccanalysis.Pass) error {
			for _, f := range cfunc.All(p.Tree) {
				w := &walker{pass: p, settings: &s, fn: f}
				for _, code := range f.Code() {
					w.walk(code, placeNone)
				}
			}

			return nil
		},
	}
}

type walker struct {
	pass     *ccanalysis.Pass
	settings *config.MagicNumbersSettings
	fn       *cfunc.Func
}

// walk looks for numbers in n. place says what is done with the value of n.
func (w *walker) walk(n node, place string) {
	switch n.Kind() {
	case "number_literal":
		w.number(n, place)
	case "initializer_list", "enum_specifier", "bitfield_clause", "attribute_specifier", "attribute_declaration",
		"ms_declspec_modifier", "alignas_qualifier", "gnu_asm_expression", "static_assert_declaration",
		"user_defined_literal", "preproc_def", "preproc_function_def", "preproc_call":
	case "parenthesized_expression", "unary_expression", "cast_expression", "conditional_expression",
		"comma_expression", "condition_clause":
		w.children(n, place)
	case "binary_expression":
		w.children(n, inOperation(n, place))
	case "assignment_expression":
		w.assignment(n)
	case "argument_list", "template_argument_list":
		w.children(n, config.MagicArgument)
	case "return_statement", "co_return_statement":
		w.children(n, config.MagicReturn)
	case "declaration", "field_declaration":
		w.declaration(n)
	case "field_initializer": // A() : size(50) {}
		for c := range w.fn.Children(n) {
			w.value(c, placeNone)
		}
	case "call_expression":
		w.call(n, place)
	case "case_statement":
		w.fields(n, config.MagicCase, "value")
	case "subscript_expression":
		w.fields(n, config.MagicArray, "index") // C++ has a subscript_argument_list
	case "array_declarator", "abstract_array_declarator", "new_declarator":
		w.fields(n, config.MagicArray, "size", "length")
	case "subscript_argument_list":
		w.children(n, config.MagicArray)
	case "if_statement", "while_statement", "do_statement", "for_statement":
		w.fields(n, config.MagicCondition, "condition")
	default:
		w.children(n, placeNone)
	}
}

func (w *walker) children(n node, place string) {
	for c := range w.fn.Children(n) {
		w.walk(c, place)
	}
}

func inOperation(n node, place string) string {
	if place == placeConstant {
		return place
	}

	switch n.Field("operator").Kind() {
	case "==", "!=", "<", ">", "<=", ">=", "<=>", "&&", "||", "and", "or", "not_eq":
		return config.MagicCondition
	default:
		return config.MagicOperation
	}
}

// fields walks the children of n. Those with one of the names are at place.
func (w *walker) fields(n node, place string, names ...string) {
	for c := range w.fn.Children(n) {
		if slices.ContainsFunc(names, func(name string) bool { return n.Field(name) == c }) {
			w.walk(c, place)
		} else {
			w.walk(c, placeNone)
		}
	}
}

func (w *walker) assignment(n node) {
	place := config.MagicAssign
	if n.Field("operator").Kind() != "=" { // a += 50
		place = config.MagicOperation
	}

	w.fields(n, place, "right")
}

// declaration walks a declaration of variables. A number that is the whole value has a name.
func (w *walker) declaration(n node) {
	place := placeNone

	for q := range n.Children() {
		if text := q.Text(); q.Kind() == "type_qualifier" && (text == "const" || text == "constexpr") {
			place = placeConstant
		}
	}

	for c := range w.fn.Children(n) {
		if c.Kind() != "init_declarator" {
			w.walk(c, placeNone)
			continue
		}

		value := c.Field("value")

		for part := range w.fn.Children(c) {
			if part == value {
				w.value(part, place)
			} else {
				w.walk(part, placeNone)
			}
		}
	}
}

// value walks what a variable gets when it is declared: "= 50" or "(50)".
func (w *walker) value(n node, place string) {
	if n.Kind() == "argument_list" {
		w.children(n, place)
	} else {
		w.walk(n, place)
	}
}

// call walks a call. A cast such as float(50) or static_cast<int>(50) is only a detail of the number.
func (w *walker) call(n node, place string) {
	function := n.Field("function")

	isCast := function.Kind() == "primitive_type" ||
		function.Kind() == "template_function" && strings.HasSuffix(function.Field("name").Text(), "_cast")
	if !isCast {
		w.children(n, placeNone)
		return
	}

	w.children(n.Field("arguments"), place)
}

// where is the text for a place.
var where = map[string]string{
	config.MagicArgument:  "an argument",
	config.MagicArray:     "an array size or index",
	config.MagicAssign:    "an assignment",
	config.MagicCase:      "a case",
	config.MagicCondition: "a condition",
	config.MagicOperation: "an operation",
	config.MagicReturn:    "a return",
}

func (w *walker) number(n node, place string) {
	if place == placeNone || place == placeConstant || !slices.Contains(w.settings.Checks, place) {
		return
	}

	text := n.Text()

	value, ok := parse(text)
	if !ok || slices.Contains(w.settings.IgnoreNumbers, value) {
		return
	}

	w.pass.Reportf(n.Pos(), "magic number %s in %s, make it a constant", text, where[place])
}

var (
	separators    = strings.NewReplacer("'", "")
	integerSuffix = regexp.MustCompile(`(?i)(?:[ulz]+|u?i(?:8|16|32|64))$`)
	floatSuffix   = regexp.MustCompile(`[fFlL]$`)
)

// parse returns the value of a literal; false means that it is not known.
func parse(text string) (float64, bool) {
	text = strings.TrimLeft(separators.Replace(text), "+-")

	if n, err := strconv.ParseUint(integerSuffix.ReplaceAllString(text, ""), 0, 64); err == nil {
		return float64(n), true
	}

	f, err := strconv.ParseFloat(floatSuffix.ReplaceAllString(text, ""), 64)

	return f, err == nil
}
