package nolint

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

func TestScan(t *testing.T) {
	names := func(n ...string) []string { return n }

	tests := []struct {
		src  string
		want *Directive // nil: not a directive
		text string
	}{
		{"// nolint", &Directive{All: true}, "// nolint"},
		{"//nolint  ", &Directive{All: true}, "// nolint"},
		{"// nolint // why", &Directive{All: true, Reason: "why"}, "// nolint"},
		{"// nolint//why", &Directive{All: true, Reason: "why"}, "// nolint"},
		{"/* nolint */", &Directive{Block: true, All: true}, "/* nolint */"},
		{"/* nolint", &Directive{Block: true, All: true}, "/* nolint */"},
		{"// nolint:all", &Directive{All: true}, "// nolint"},
		{"// nolint:foo,ALL,nolintlint", &Directive{All: true, Names: names(LinterName)}, "// nolint"},
		{"// nolint:a", &Directive{Names: names("a")}, "// nolint:a"},
		{"// nolint: a-b , C,a-B,, // why // so", &Directive{Names: names("a-b", "C"), Reason: "why // so"}, "// nolint:a-b,C"},
		{"// nolint:a//why", &Directive{Names: names("a"), Reason: "why"}, "// nolint:a"},
		{"// nolint:a //", &Directive{Names: names("a")}, "// nolint:a"},
		{"// nolint:a why", &Directive{Names: names("a"), Reason: "why", BareReason: true}, "// nolint:a"},
		{"// nolint:a, \\\n b // why", &Directive{Names: names("a", "b"), Reason: "why"}, "// nolint:a,b"},
		{"/* nolint:a,b why */", &Directive{Block: true, Names: names("a", "b"), Reason: "why"}, "/* nolint:a,b */"},
		{"/* nolint:a // why */", &Directive{Block: true, Names: names("a"), Reason: "why"}, "/* nolint:a */"},
		{"/*\r\n nolint:a,\r\n b\r\n */", &Directive{Block: true, Names: names("a", "b")}, "/* nolint:a,b */"},
		{"// nolint:", &Directive{}, "// nolint:"},
		{"// nolint: , // why", &Directive{Reason: "why"}, "// nolint:"},
		{"// nolint foo", &Directive{Suspect: names("foo")}, "// nolint foo"},
		{"// nolint a, b // why", &Directive{Suspect: names("a", "b")}, "// nolint a,b"},
		{"// nolint(a,b)", &Directive{Suspect: names("a", "b")}, "// nolint a,b"},
		{"// nolint (a) // why", &Directive{Suspect: names("a")}, "// nolint a"},
		{"// nolint : a", &Directive{Suspect: names("a")}, "// nolint a"},
		{"// nolint=a", &Directive{Suspect: names("a")}, "// nolint a"},

		{"// nolint is a word", nil, ""},
		{"// nolint(a) is a form", nil, ""},
		{"// nolint()", nil, ""},
		{"// nolintlint", nil, ""},
		{"// nolint, a", nil, ""},
		{"// nolint.", nil, ""},
		{"// see nolint:a", nil, ""},
		{"/// nolint:a", nil, ""},
		{"/** nolint:a */", nil, ""},
		{"// NOLINT", nil, ""},
		{"// NOLINT(a)", nil, ""},
		{"// NOLINTNEXTLINE", nil, ""},
		{"// Nolint:a", nil, ""},
		{`char *s = "// nolint";`, nil, ""},
		{"int nolint;", nil, ""},
	}

	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			src := []byte(tt.src)
			got := Scan(ccsyntax.Lex(ccsyntax.C, src), src)

			if tt.want == nil {
				assert.Empty(t, got)
				return
			}

			require.Len(t, got, 1)
			assert.Equal(t, tt.text, got[0].String())
			assert.Equal(t, ccsyntax.Position{Line: 1, Column: 1}, got[0].Pos)

			got[0].Pos = ccsyntax.Position{}
			assert.Equal(t, *tt.want, got[0])
			assert.Equal(t, strings.HasSuffix(tt.text, ":"), got[0].Empty())
		})
	}
}

func TestCovers(t *testing.T) {
	all := Directive{All: true, From: 2, To: 3}
	named := Directive{Names: []string{"Naming", LinterName}, From: 2, To: 3}

	assert.True(t, all.Covers("naming", 2))
	assert.True(t, all.Covers("naming", 3))
	assert.False(t, all.Covers("naming", 1))
	assert.False(t, all.Covers("naming", 4))
	assert.False(t, all.Covers("naming", 0))
	assert.False(t, all.Covers(LinterName, 2))
	assert.True(t, named.Covers("naming", 2))
	assert.True(t, named.Covers(LinterName, 2))
	assert.False(t, named.Covers("name", 2))
}

func TestParse(t *testing.T) {
	const understood, conditional = true, true

	type want struct {
		from, to                int
		understood, conditional bool
	}

	yes := func(from, to int) want { return want{from, to, understood, !conditional} }

	tests := []struct {
		name string
		cpp  bool
		src  string
		want []want
	}{
		{name: "no directive", src: "int a;"},
		{name: "prose only", src: "// about nolint\nint a;"},
		{name: "line", src: "int z;\nint a; // nolint:x\nint b;", want: []want{yes(2, 2)}},
		{name: "function", src: "int z;\nint f(void) { // nolint:x\n  return 1;\n}\nint b;", want: []want{yes(2, 4)}},
		{name: "brace on the next line", src: "int z;\nint f(void) // nolint:x\n{\n  return 1;\n}\nint b;", want: []want{yes(2, 5)}},
		{name: "body only", src: "int f(void)\n{ // nolint:x\n  return 1;\n}\nint b;", want: []want{yes(2, 4)}},
		{name: "end of a body", src: "int f(void) {\n  return 1;\n} // nolint:x\nint b;", want: []want{yes(3, 3)}},
		{name: "long call", src: "void f(void) {\n  g(1, // nolint:x\n    2,\n    3);\n  h();\n}", want: []want{yes(2, 4)}},
		{name: "argument", src: "void f(void) {\n  g(1,\n    2, // nolint:x\n    3);\n}", want: []want{yes(3, 3)}},
		{name: "in a line", src: "int z;\nint /* nolint:x */ a,\n  b;", want: []want{yes(2, 3)}},
		{name: "if with else", src: "void f(int a) {\n  if (a) { // nolint:x\n    g();\n  } else {\n    h();\n  }\n}", want: []want{yes(2, 6)}},
		{name: "else", src: "void f(int a) {\n  if (a) {\n    g();\n  } else { // nolint:x\n    h();\n  }\n}", want: []want{yes(4, 6)}},

		{name: "above a function", src: "int z;\n// nolint:x\n/* doc */\nint f(void)\n{\n  return 1;\n}\nint b;", want: []want{yes(2, 7)}},
		{name: "several", src: "int z;\n// nolint:x\n\n// nolint:y\nint f(void) {\n}\n", want: []want{yes(2, 6), yes(4, 6)}},
		{name: "above a statement", src: "void f(void) {\n  // nolint:x\n  while (1) {\n    g();\n  }\n  h();\n}", want: []want{yes(2, 5)}},
		{name: "before a function on the same line", src: "int z;\n/* nolint:x */ int f(void) {\n}\nint b;", want: []want{yes(2, 3)}},
		{name: "last in a block", src: "void f(int a) {\n  if (a) {\n    g();\n    // nolint:x\n  } else {\n    h();\n  }\n}", want: []want{yes(4, 5)}},
		{name: "last in the file", src: "int a;\n// nolint:x\n", want: []want{yes(2, 2)}},
		{name: "top", src: "// license\n\n// nolint:x\nint a;\nint b;", want: []want{yes(1, 4)}},
		{name: "first line of code", src: "// license\nint a; // nolint:x\nint b;", want: []want{yes(1, 2)}},
		{name: "only comments", src: "// a\n// nolint:x", want: []want{yes(1, 2)}},
		{name: "crlf", src: "int z;\r\n// nolint:x\r\nint f(void) {\r\n}\r\nint b;", want: []want{yes(2, 4)}},
		{name: "block of lines", src: "int z;\n/* nolint:x\n   why */\nint a;\n", want: []want{yes(2, 4)}},
		{name: "no effect", src: "int z;\n// nolint:\nint a;\n// nolint x\nint b;", want: []want{{from: 2, to: 2}, {from: 4, to: 4}}},

		{name: "class", cpp: true, src: "int z;\n// nolint:x\ntemplate <class T>\nclass A {\n  T a;\n};\nint b;", want: []want{yes(2, 6)}},
		{name: "namespace", cpp: true, src: "int z;\n// nolint:x\nnamespace a {\nint b;\n}\nnamespace c { // nolint:x\nint d;\n}", want: []want{yes(2, 3), yes(6, 6)}},
		{name: "extern C", cpp: true, src: "int z;\nextern \"C\" { // nolint:x\nint d;\n}", want: []want{yes(2, 2)}},

		{name: "macro", src: "int z;\n// nolint:x\n#define F(a) \\\n  do { \\\n  } while (0)\nint b;", want: []want{yes(2, 5)}},
		{name: "in a macro", src: "int z;\n#define F(a) \\\n  do { /* nolint:x */ \\\n  } while (0)\n#define G 1\nint b;", want: []want{{2, 4, false, false}}},
		{name: "after an include", src: "int z;\n#include <a.h> // nolint:x\n#include <b.h>\n", want: []want{yes(2, 2)}},
		{name: "include guard", src: "// nolint:x\n#ifndef A\n#define A\nint a; // nolint:x\n#endif\nint b;\nint c; // nolint:x", want: []want{
			{1, 2, understood, conditional}, {4, 4, understood, conditional}, yes(7, 7),
		}},
		{name: "function with a conditional", src: "// nolint:x\nint f(void) {\n#if A\n#if B\n  g();\n#endif\n#endif\n}", want: []want{{1, 8, understood, conditional}}},
		{name: "unterminated conditional", src: "int z;\n#if A\nint a; // nolint:x\n", want: []want{{3, 3, false, conditional}}},

		{name: "problem in the function", src: "int z;\n// nolint:x\nint f(void) {\n  a b c d ( ;\n}\n", want: []want{{2, 3, false, false}}},
		{name: "problem elsewhere", src: "int f(void) {\n  a b c d ( ;\n}\n// nolint:x\nint g(void) {\n  return 1; // nolint:x\n}\nint a; // nolint:x\n", want: []want{
			yes(4, 7), yes(6, 6), {8, 8, false, false},
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lang := ccsyntax.C
			if tt.cpp {
				lang = ccsyntax.CPP
			}

			var got []want
			for _, d := range Parse(lang, []byte(tt.src), ccsyntax.Options{}) {
				got = append(got, want{d.From, d.To, d.Understood, d.Conditional})
			}

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseOptions(t *testing.T) {
	src := []byte("int z;\n// nolint:x\nEXPORT(int) f(void)\n{\n  return 1;\n}\n")

	m, err := ccsyntax.ParseMacro("EXPORT(t)=t")
	require.NoError(t, err)

	ds := Parse(ccsyntax.C, src, ccsyntax.Options{Macros: ccsyntax.NewMacroTable(m)})
	require.Len(t, ds, 1)
	assert.Equal(t, 6, ds[0].To)
	assert.True(t, ds[0].Understood)
}
