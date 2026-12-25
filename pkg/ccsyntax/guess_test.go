package ccsyntax

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGuessMacros(t *testing.T) {
	tests := []struct {
		name, src string
		// want has "__" for what is blank; how many blanks does not matter.
		want string
		lang Language
	}{
		{name: "after a parameter", src: "int f(int argc UNUSED, char **argv UNUSED) { return 0; }", want: "int f(int argc ______, char **argv ______) { return 0; }"},
		{name: "after a type", src: "long f(void __user *buf, struct s __user *p) { return 0; }", want: "long f(void ______ *buf, struct s ______ *p) { return 0; }"},
		{name: "before the type", src: "static NORETURN void f(void) { }", want: "static ________ void f(void) { }"},
		{name: "in any case", src: "static noinline int f(void) { return 0; }", want: "static ________ int f(void) { return 0; }"},
		{name: "before the name", src: "static int __init f(void) { return 0; }", want: "static int ______ f(void) { return 0; }"},
		{name: "calling convention", src: "static BOOL WINAPI f(HWND w) { return 0; }", want: "static BOOL ______ f(HWND w) { return 0; }"},
		{name: "with arguments", src: "static __printf(1, 2) void f(void) { }", want: "static ____________ void f(void) { }"},
		{name: "after the function", src: "void f(void)\n\t__acquires(&a[i].b)\n{ }", want: "void f(void)\n\t___________________\n{ }"},
		{name: "after an array", src: "void f(void) { u8 a[16] __aligned(8); }", want: "void f(void) { u8 a[16] ____________; }"},
		{name: "after a struct", src: "void f(void) { struct { int a; } __packed x = { 1 }; }", want: "void f(void) { struct { int a; } ________ x = { 1 }; }"},
		{name: "in a list", src: "void f(void) { int a UNINIT, b UNINIT; }", want: "void f(void) { int a ______, b ______; }"},
		{name: "cast", src: "int f(int a) { return (__force int)a; }", want: "int f(int a) { return (_______ int)a; }"},
		{name: "loop", src: "void f(void) { for_each_item (i, list) { g(i); } }", want: "void f(void) { while         (i, list) { g(i); } }"},
		{name: "loop without braces", src: "void f(void) { if (a) for_each_item(i, list) g(i); }", want: "void f(void) { if (a) while        (i, list) g(i); }"},
		{name: "scope", src: "void f(void) { scoped_guard(irq, l) { g(); } }", want: "void f(void) { ____________________ { g(); } }"},
		{name: "type as argument", src: "void f(void) { p = container_of(q, const struct item, node); }", want: "void f(void) { p = container_of(q, TTTTT ______ ____, node); }"},
		{name: "offsetof", src: "int f(void) { return offsetof(typeof(*p), a.b[1]); }", want: "int f(void) { return offsetof(TTTTTT____, a_____); }"},
		{name: "case range", src: "void f(int a) { switch (a) { case 1 ... 5: g(); } }", want: "void f(int a) { switch (a) { case 1 _____: g(); } }"},
		{name: "last label", src: "void f(void) { goto out; out: }", want: "void f(void) { goto out; ____ }"},
		{name: "definition by macro", src: "void f(void) { static DEFINE_MUTEX(a, b); }", want: "void f(void) { ______ DEFINE_MUTEX(a, b); }"},
		{name: "MFC map", lang: CPP, src: "BEGIN_MAP(A, B)\n\tON_CLICK()\nEND_MAP()\nBOOL A::f() { return 1; }", want: "_______________\n\t__________\n_________\nBOOL A::f() { return 1; }"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lang := tt.lang
			if lang == 0 {
				lang = C
			}

			plain, err := Parse(lang, []byte(tt.src))
			require.NoError(t, err)

			defer plain.Close()

			require.True(t, plain.HasError(), "the case tests nothing")

			got := string(guessMacros([]byte(tt.src), lang, Lex(lang, []byte(tt.src)), plain.Problems()))
			require.Len(t, got, len(tt.src))

			blank := regexp.MustCompile(`_{2,}`).ReplaceAllString(tt.want, " ")
			assert.Equal(t, strings.Fields(blank), strings.Fields(got))

			tree, err := ParseWith(lang, []byte(tt.src), Options{GuessMacros: true})
			require.NoError(t, err)

			defer tree.Close()

			assert.False(t, tree.HasError(), tree.String())
			assert.Equal(t, 1, tree.goodFunctions())
			assert.True(t, strings.HasSuffix(tt.src, tree.Root().Text()), "texts are those of the file")
		})
	}
}

// More understood functions count more than fewer problems.
func TestGuess_KeepsFunctions(t *testing.T) {
	const src = "int good(void) { return 1; }\n@@@ ??? \nint also(void) { return 2; }\n"

	tree, err := ParseWith(C, []byte(src), Options{GuessMacros: true})
	require.NoError(t, err)

	defer tree.Close()

	assert.Equal(t, 2, tree.goodFunctions())
}

// Code that parses is never changed, whatever its names look like.
func TestGuess_ValidCode(t *testing.T) {
	src := []byte("FOO BAR;\nstruct __foo *x;\nstatic __u32 f(FOO a, BAR *b) { for_each(a, b); LOOP(x); return A * B; }\n")

	plain, err := Parse(C, src)
	require.NoError(t, err)

	defer plain.Close()

	guessed, err := ParseWith(C, src, Options{GuessMacros: true})
	require.NoError(t, err)

	defer guessed.Close()

	assert.Equal(t, plain.String(), guessed.String())
}

func TestInParens(t *testing.T) {
	src := []byte("a) ( b, (c), d) e")
	g := &guesser{src: src, code: codeTokens(Lex(C, src))}

	for start := range g.code {
		for i := start; i <= len(g.code); i++ {
			depth := 0

			for k := start; k < i; k++ {
				if g.is(k, "(") {
					depth++
				} else if g.is(k, ")") {
					depth--
				}
			}

			assert.Equal(t, depth > 0, g.inParens(start, i), "%d to %d", start, i)
		}
	}
}
