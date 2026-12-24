package ccsyntax

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var kindNames = map[TokenKind]string{
	TokenIdent: "id", TokenNumber: "num", TokenString: "str", TokenChar: "chr", TokenPunct: "op",
	TokenLineComment: "line", TokenBlockComment: "block", TokenHeaderName: "hdr", TokenOther: "other",
}

func lexed(lang Language, src string) string {
	var res []string

	for _, t := range Lex(lang, []byte(src)) {
		res = append(res, kindNames[t.Kind]+"`"+t.Text([]byte(src))+"`")
	}

	return strings.Join(res, " ")
}

func TestLex(t *testing.T) {
	for name, tt := range map[string]struct {
		lang      Language
		src, want string
	}{
		"empty":            {C, "", ""},
		"blank":            {C, " \t\r\n\v\f", ""},
		"code":             {C, "a->b+=1;", "id`a` op`->` id`b` op`+=` num`1` op`;`"},
		"numbers":          {C, "1e+5 0x1p-3 .5f 1.2.3 1+2", "num`1e+5` num`0x1p-3` num`.5f` num`1.2.3` num`1` op`+` num`2`"},
		"separator":        {CPP, "1'000 'a'", "num`1'000` chr`'a'`"},
		"no separator":     {C, "1'0'", "num`1` chr`'0'`"},
		"strings":          {C, `L"a\"b" u8"" '\'' "//"`, "str`L\"a\\\"b\"` str`u8\"\"` chr`'\\''` str`\"//\"`"},
		"open string":      {C, "\"ab\nc", "str`\"ab` id`c`"},
		"open string crlf": {C, "\"ab\r\nc", "str`\"ab` id`c`"},
		"open at the end":  {C, `"a\`, "str`\"a\\`"},
		"raw":              {CPP, "R\"x(a)\"\n\")x\" b", "str`R\"x(a)\"\n\")x\"` id`b`"},
		"raw in c":         {C, `R"(a)"`, "id`R` str`\"(a)\"`"},
		"open raw":         {CPP, "R\"(a\nb", "str`R\"(a\nb`"},
		"bad raw":          {CPP, "R\"a b(\"", "id`R` str`\"a b(\"`"},
		"line comment":     {C, "a // b \r\nc", "id`a` line`// b ` id`c`"},
		"continued":        {C, "// a \\\n b\nc", "line`// a \\\n b` id`c`"},
		"block comment":    {C, "a/* * /\n**/b", "id`a` block`/* * /\n**/` id`b`"},
		"open comment":     {C, "/* a", "block`/* a`"},
		"splice":           {C, "ab\\\ncd \\\n + \"x\\\ny\"", "id`ab\\\ncd` op`+` str`\"x\\\ny\"`"},
		"include":          {C, "#include <a//b.h> // c", "op`#` id`include` hdr`<a//b.h>` line`// c`"},
		"include quoted":   {C, "# /**/ include \"a\\b.h\"", "op`#` block`/**/` id`include` hdr`\"a\\b.h\"`"},
		"include macro":    {C, "#include A\n<b>", "op`#` id`include` id`A` op`<` id`b` op`>`"},
		"broken include":   {C, "#include <a\n>", "op`#` id`include` op`<` id`a` op`>`"},
		"not an include":   {C, "include <a>", "id`include` op`<` id`a` op`>`"},
		"cpp operators":    {CPP, "a::b->*c<=>d", "id`a` op`::` id`b` op`->*` id`c` op`<=>` id`d`"},
		"c operators":      {C, "a::b...", "id`a` op`:` op`:` id`b` op`...`"},
		"other":            {C, "@ \\ `", "other`@` other`\\` other```"},
		"utf-8":            {C, "\xef\xbb\xbfint é;", "id`int` id`é` op`;`"},
	} {
		t.Run(name, func(t *testing.T) { assert.Equal(t, tt.want, lexed(tt.lang, tt.src)) })
	}
}

func TestLex_Positions(t *testing.T) {
	src := "int a;\n  /* x\n */ #define A \\\n  1 // c\n b"

	type pos struct {
		text       string
		line, col  int
		dir, first bool
	}

	var got []pos
	for _, tok := range Lex(C, []byte(src)) {
		got = append(got, pos{tok.Text([]byte(src)), tok.Pos.Line, tok.Pos.Column, tok.Directive, tok.FirstOnLine})
	}

	assert.Equal(t, []pos{
		{"int", 1, 1, false, true}, {"a", 1, 5, false, false}, {";", 1, 6, false, false},
		{"/* x\n */", 2, 3, false, true},
		{"#", 3, 5, true, true}, {"define", 3, 6, true, false}, {"A", 3, 13, true, false},
		{"1", 4, 3, true, false}, {"// c", 4, 5, true, false},
		{"b", 5, 2, false, true},
	}, got)
}

func TestDirectives(t *testing.T) {
	src := []byte("#\n#ifdef A /* c */\n#define F(x) #x \\\n # y\n# 12\nint a;\n#endif // A\n")

	var got []string

	for _, d := range Directives(Lex(C, src), src) {
		s := d.Name + ":"
		for _, a := range d.Args {
			s += " " + a.Text(src)
		}

		got = append(got, s)
	}

	assert.Equal(t, []string{":", "ifdef: A", "define: F ( x ) # x # y", ": 12", "endif:"}, got)
}

// Tokens must be in order, not overlap, and leave only white space and continuations between them.
func checkCoverage(t *testing.T, src []byte, tokens []Token) {
	t.Helper()

	var (
		text            = string(src)
		end             = 0
		line, lineStart = 1, 0
	)

	if strings.HasPrefix(text, "\xef\xbb\xbf") {
		end = 3
	}

	gap := func(from, to int) {
		s := strings.NewReplacer("\\\r\n", "", "\\\n", "").Replace(text[from:to])
		require.Empty(t, strings.Trim(s, " \t\r\n\v\f"), "lost text at %d", from)
	}

	seen := 0
	advance := func(to int) {
		if i := strings.LastIndexByte(text[seen:to], '\n'); i >= 0 {
			line += strings.Count(text[seen:to], "\n")
			lineStart = seen + i + 1
		}

		seen = to
	}

	for _, tok := range tokens {
		require.LessOrEqual(t, end, tok.Pos.Offset)
		require.Less(t, tok.Pos.Offset, tok.End)
		gap(end, tok.Pos.Offset)
		advance(tok.Pos.Offset)
		require.Equal(t, Position{Offset: seen, Line: line, Column: seen - lineStart + 1}, tok.Pos)
		end = tok.End
	}

	gap(end, len(src))
}

func FuzzLex(f *testing.F) {
	files, err := filepath.Glob("testdata/*")
	require.NoError(f, err)

	for _, name := range files {
		if data, err := os.ReadFile(name); err == nil {
			f.Add(data)
		}
	}

	f.Add([]byte("R\"x(\\\n)x\" '\\\r\n#include <\n\"\\"))

	f.Fuzz(func(t *testing.T, src []byte) {
		checkCoverage(t, src, Lex(C, src))
		checkCoverage(t, src, Lex(CPP, src))
	})
}
