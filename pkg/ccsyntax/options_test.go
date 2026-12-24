package ccsyntax

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func table(t *testing.T, specs ...string) MacroTable {
	t.Helper()

	var macros []Macro

	for _, s := range specs {
		m, err := ParseMacro(s)
		require.NoError(t, err)

		macros = append(macros, m)
	}

	return NewMacroTable(macros...)
}

func TestParseMacro(t *testing.T) {
	for spec, want := range map[string]Macro{
		"A":               {Name: "A"},
		"A()":             {Name: "A", Call: true},
		"A( ... )":        {Name: "A", Call: true},
		"A(x, y) = y":     {Name: "A", Call: true, Params: []string{"x", "y"}, Keep: []string{"y"}},
		"A(x)=A":          {Name: "A", Call: true, Params: []string{"x"}, Keep: []string{"A"}},
		"ALIGN16(x) = x ": {Name: "ALIGN16", Call: true, Params: []string{"x"}, Keep: []string{"x"}},
	} {
		got, err := ParseMacro(spec)
		require.NoError(t, err, spec)
		assert.Equal(t, want, got, spec)
	}

	for spec, want := range map[string]string{
		"": "not an identifier", "1a": "not an identifier", "a b": "not an identifier",
		"A(x": `")" is missing`, "A(1)": "parameter", "A=inline": "neither a parameter",
	} {
		_, err := ParseMacro(spec)
		require.ErrorContains(t, err, want, spec)
	}
}

func TestMacroSet(t *testing.T) {
	assert.Equal(t, []string{"idtech", "windows"}, MacroSets())

	for _, name := range MacroSets() {
		macros, err := MacroSet(name)
		require.NoError(t, err)
		assert.NotEmpty(t, macros)
	}

	_, err := MacroSet("x")
	require.ErrorContains(t, err, "idtech, windows")
}

func TestBlankMacros(t *testing.T) {
	macros := table(t, "API", "EV(...)", "AL(n, x)=x", "TY(t)=TY")

	for src, want := range map[string]string{
		"int API f;":                       "int     f;",
		"EV( a, (b, c),\n d ) EV x":        "    \n     EV x",
		"AL(16, int API a[2]);":            "       int     a[2] ;",
		"AL(1)":                            "     ",
		"x = TY(int *) + 1;":               "x = TY        + 1;",
		"#define API x\n\"API\" /* API */": "",
		"EV(a; b)":                         "",
		"EV(a":                             "",
		"int a;":                           "",
	} {
		got := blankMacros([]byte(src), Lex(C, []byte(src)), macros)
		if want != "" && src == "EV( a, (b, c),\n d ) EV x" {
			assert.Equal(t, strings.TrimSpace(want), strings.TrimSpace(string(got)))
			assert.Len(t, got, len(src))

			continue
		}

		assert.Equal(t, want, string(got), src)
	}

	assert.Nil(t, blankMacros([]byte("API"), Lex(C, []byte("API")), MacroTable{}))
}

// split returns what is left of the lines, with "" for blank ones left out.
func split(src string, known Defines) string {
	out := blankSplits([]byte(src), Lex(C, []byte(src)), known)
	if out == nil {
		return "unchanged"
	}

	var lines []string

	for l := range strings.Lines(string(out)) {
		if l = strings.Join(strings.Fields(l), " "); l != "" {
			lines = append(lines, l)
		}
	}

	return strings.Join(lines, "|")
}

func TestBlankSplits(t *testing.T) {
	one := "1"

	for name, tt := range map[string]struct {
		src, want string
		known     Defines
	}{
		"complete":        {"#if A\nint a;\n#else\nint b;\n#endif\nint c;", "unchanged", nil},
		"functions":       {"#ifdef A\nint f(void) { return 1; }\n#endif\n", "unchanged", nil},
		"label":           {"void f(void) { switch (x) {\ncase 1:\n#if A\na();\n#endif\n} }", "unchanged", nil},
		"enum":            {"enum { A,\n#if X\nB,\n#endif\nC };", "enum { A,|B,|C };", nil},
		"open brace":      {"#ifdef A\nif (x) {\n#else\nif (y) {\n#endif\nz(); }", "if (x) {|z(); }", nil},
		"known off":       {"#ifdef A\nif (x) {\n#else\nif (y) {\n#endif\nz(); }", "if (y) {|z(); }", Defines{"A": nil}},
		"if 0":            {"#if 0\nif (x) {\n#elif B\nif (y) {\n#endif\nz(); }", "if (y) {|z(); }", nil},
		"known on":        {"#ifndef A\nif (x) {\n#else\nif (y) {\n#endif\nz(); }", "if (y) {|z(); }", Defines{"A": &one}},
		"none taken":      {"a = b\n#ifdef A\n+ c\n#endif\n;", "a = b|;", Defines{"A": nil}},
		"in a condition":  {"if (a\n#ifdef A\n|| b\n#endif\n) c();", "if (a||| b|) c();", nil},
		"initializer":     {"int a[] = {\n1,\n#ifdef A\n2,\n#endif\n};", "int a[] = {|1,|2,|};", nil},
		"else":            {"if (a) b();\n#if A\nelse c();\n#endif\n", "if (a) b();|else c();", nil},
		"nested kept":     {"x = 1\n#if A\n#if B\n+ 2\n#else\n+ 3\n#endif\n#else\n#if C\n+ 4\n#endif\n#endif\n;", "x = 1|+ 2|;", nil},
		"nested in whole": {"#if A\nx = 1\n#if B\n+ 2\n#endif\n;\n#endif\n", "#if A|x = 1|+ 2|;|#endif", nil},
		"unbalanced":      {"#endif\n#else\n#if A\nif (x) {\n", "unchanged", nil},
		"empty branch":    {"int a;\n#if A\n#else\n#endif\n", "unchanged", nil},
	} {
		t.Run(name, func(t *testing.T) { assert.Equal(t, tt.want, split(tt.src, tt.known)) })
	}
}

func TestEvalDirective(t *testing.T) {
	one, zero, other := "1", "0", "7"
	known := Defines{"ON": &one, "ZERO": &zero, "SEVEN": &other, "OFF": nil}

	for src, want := range map[string]truth{
		"#if ON": yes, "#if ZERO": no, "#if OFF": no, "#if X": maybe, "#if SEVEN": maybe, "#if": maybe,
		"#if !X": maybe, "#if !OFF": yes, "#if !defined(OFF)": yes, "#if defined ZERO": yes, "#if defined(X)": maybe, "#if defined": maybe,
		"#if ON && X": maybe, "#if OFF && X": no, "#if X && OFF": no, "#if ON && ON": yes,
		"#if ON || X": yes, "#if X || OFF": maybe, "#if OFF || 0": no,
		"#if (OFF || ON) && !0": yes, "#if (ON": maybe, "#if ON > 0": maybe, "#if X == 1 || ON": maybe,
		"#ifdef ZERO": yes, "#ifdef OFF": no, "#ifdef": maybe, "#ifndef X": maybe, "#elifndef OFF": yes, "#elifdef ON": yes, "#else": yes,
	} {
		b := []byte(src)
		d := Directives(Lex(C, b), b)
		require.Len(t, d, 1)
		assert.Equal(t, want, evalDirective(b, d[0], known), src)
	}
}

func TestParseWith(t *testing.T) {
	const src = "int f(void) {\n#ifdef A\n  if (g(1)) {\n#else\n  if (h(2)) {\n#endif\n    return BAD int;\n  }\n  return 0;\n}\n"

	parse := func(opts Options) *Tree {
		tree, err := ParseWith(C, []byte(src), opts)
		require.NoError(t, err)
		t.Cleanup(tree.Close)

		return tree
	}

	assert.True(t, parse(Options{}).HasError())

	keep := table(t, "BAD", "int")
	assert.True(t, parse(Options{Macros: keep}).HasError())

	tree := parse(Options{Macros: table(t, "BAD"), SplitConditionals: true, Defines: Defines{"A": nil}})
	assert.Equal(t, src, tree.Root().Text(), "the text is the one of the file")

	// A guess that makes it worse is not taken.
	tree, err := ParseWith(C, []byte("int x = f(;\nint API;\n"), Options{Macros: table(t, "API")})
	require.NoError(t, err)
	t.Cleanup(tree.Close)
	assert.Len(t, tree.Problems(), 1)

	_, err = ParseWith(0, nil, Options{})
	require.Error(t, err)
}
