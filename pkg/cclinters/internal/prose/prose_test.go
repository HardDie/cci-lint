package prose

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

func texts(src string) []string {
	var got []string

	Each([]byte(src), ccsyntax.Lex(ccsyntax.CPP, []byte(src)), func(_ ccsyntax.Token, text []byte) {
		got = append(got, string(text))
	})

	return got
}

func TestEach(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{name: "no text", src: "int a = 'b';"},
		{name: "line comment", src: "///< a/b", want: []string{"     a/b"}},
		{name: "block comment", src: "/** a\n * b */", want: []string{"    a\n * b   "}},
		{name: "unterminated comment", src: "/* a", want: []string{"   a"}},
		{name: "string", src: `x(L"a\tb")`, want: []string{"  a  b "}},
		{name: "backslash stays", src: `x("a\\b")`, want: []string{` a\\b `}},
		{name: "escapes that may be letters", src: `x("\x41g \101 \u00e9 \U0001F600")`, want: []string{" ____g ____ ______ __________ "}},
		{name: "continued string", src: "x(\"a\\\nb\")", want: []string{" a\x00\nb "}},
		{name: "raw string", src: `x(R"y(a\n)y")`, want: []string{`    a\n   `}},
		{name: "directives with text", src: "#define A \"a\"\n#error \"b\"\n# warning \"c\"", want: []string{" a ", " b ", " c "}},
		{name: "directives without", src: "#include \"a\"\n#pragma b(\"b\")\n#line 1 \"c\"\nx(\"d\")", want: []string{" d "}},
		{name: "comment in a directive", src: "#include \"a\" // b", want: []string{"   b"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, texts(tt.src)) })
	}
}

// Nothing moves: a text is as long as its token and has the same line breaks.
func TestEach_Random(t *testing.T) {
	rnd := rand.New(rand.NewPCG(3, 4))
	parts := []string{"\"", "\"", "\\", "\\", "\n", "\r\n", "R\"(", ")\"", "//", "/*", "*/", "#", "define ", "x", "u", "U", "1", "a", " ", "\xe9", "'"}

	for range 5000 {
		var b strings.Builder
		for range rnd.IntN(20) {
			b.WriteString(parts[rnd.IntN(len(parts))])
		}

		src := []byte(b.String())

		Each(src, ccsyntax.Lex(ccsyntax.CPP, src), func(tok ccsyntax.Token, text []byte) {
			was := src[tok.Pos.Offset:tok.End]
			require.Len(t, text, len(was), "%q", src)

			for i := range was {
				require.Equal(t, was[i] == '\n', text[i] == '\n', "%q", src)
			}
		})
	}
}
