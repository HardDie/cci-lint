package cdecl

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

func describe(d Declarator) string {
	s := d.Name.Text() + ":"
	for _, l := range d.Layers {
		s += map[LayerKind]string{Pointer: "*", Reference: "&", Array: "[", Function: "("}[l.Kind]
	}

	return s
}

func TestAll(t *testing.T) {
	const both = -1

	tests := []struct {
		lang ccsyntax.Language
		src  string
		want string
	}{
		{both, "int a, *b, **c;", "a: b:* c:**"},
		{both, "int a = 1, b[2] = {0}, *c = &a;", "a: b:[ c:*"},
		{both, "int a[N], *b[2][M], (*c)[3];", "a:[ b:[[* c:*["},
		{both, "int f(int x), *g(void), (*h)(int), *(*i)(int), (*j[4])(void);", "f:( g:(* h:*( i:*(* j:[*("},
		{ccsyntax.C, "int (((a)));", "a:"},
		{both, "const struct s { int m; } *const a, b;", "a:* b:"},
		{both, "typedef struct s const a, *b;", "a: b:*"},
		{both, "typedef void (__stdcall *cb)(int);", "cb:*("},
		{both, "typedef unsigned int size_t;", "size_t:"},
		{both, "struct s { int m; };", ""},
		{ccsyntax.CPP, "int &a = b, &&c = d();", "a:& c:&"},
		{ccsyntax.CPP, "int A::*a; int (A::B::*f)(int);", "a:* f:*("},
		{ccsyntax.CPP, "const auto &[a, b] = c;", "[a, b]:&"},
		{ccsyntax.CPP, "T a(1), b{2}, c [[x]] = 3;", "a: b: c:"},
	}

	for _, tt := range tests {
		langs := []ccsyntax.Language{tt.lang}
		if tt.lang == both {
			langs = []ccsyntax.Language{ccsyntax.C, ccsyntax.CPP}
		}

		for _, lang := range langs {
			tree, err := ccsyntax.Parse(lang, []byte(tt.src))
			require.NoError(t, err)

			var got []string

			tree.Reliable(func(n Node) {
				if n.Parent() != tree.Root() {
					return
				}

				for _, d := range All(n) {
					got = append(got, describe(d))
				}
			}, "declaration", "type_definition")

			assert.Equal(t, tt.want, strings.Join(got, " "), "%v: %s", lang, tt.src)
			tree.Close()
		}
	}
}

func TestParse_NoName(t *testing.T) {
	for src, want := range map[string]string{
		"int *":           ":*",
		"int *const *":    ":**",
		"int (*)(int)":    ":*(",
		"int (*)[N]":      ":*[",
		"int *[N]":        ":[*",
		"int &":           ":&",
		"int *(*)(int *)": ":*(*",
	} {
		tree, err := ccsyntax.Parse(ccsyntax.CPP, []byte("using T = "+src+";"))
		require.NoError(t, err)

		tree.Reliable(func(n Node) {
			d, ok := Parse(n.Field("declarator"))
			assert.True(t, ok, src)
			assert.Equal(t, want, describe(d), src)
			assert.True(t, d.Name.IsZero())
		}, "type_descriptor")
		tree.Close()
	}

	_, ok := Parse(Node{})
	assert.False(t, ok)
}

func TestIsHas(t *testing.T) {
	d := Declarator{Layers: []Layer{{Kind: Pointer}, {Kind: Function}}}

	assert.True(t, d.Is(Pointer))
	assert.False(t, d.Is(Function))
	assert.True(t, d.Has(Function))
	assert.False(t, d.Has(Array))
	assert.False(t, Declarator{}.Is(Pointer))
}
