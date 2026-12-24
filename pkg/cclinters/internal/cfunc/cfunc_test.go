package cfunc

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

func parse(t *testing.T, lang ccsyntax.Language, src string) *ccsyntax.Tree {
	t.Helper()

	tree, err := ccsyntax.Parse(lang, []byte(src))
	require.NoError(t, err)
	t.Cleanup(tree.Close)

	return tree
}

func TestNames(t *testing.T) {
	tests := []struct {
		lang ccsyntax.Language
		src  string
		want string // names, "|" between them
		base string // of the first function
	}{
		{ccsyntax.C, "int f(void) { return 0; }", "f", "f"},
		{ccsyntax.C, "static struct s **f(void) { return 0; }", "f", "f"},
		{ccsyntax.C, "int old(a, b) int a; char *b; { return a; }", "old", "old"},
		{ccsyntax.C, "int (*f(int a))(void) { return 0; }", "f", "f"},
		{ccsyntax.C, "int (__stdcall *f(int a))(void) { return 0; }", "f", "f"},
		{ccsyntax.C, "int (f)(int a) { return 0; }", "f", "f"},
		{ccsyntax.C, "EXPORT(int) f(int a) { return 0; }", "f", "f"},
		{ccsyntax.C, "int f(void);", "", ""},
		{ccsyntax.C, "struct x foo { a(); }", "", ""},
		{ccsyntax.C, "void f(void) { int g(int x) { return x; } g(1); }", "f|g", "f"},
		{ccsyntax.C, "void bad(void) { int = ; }\nvoid good(void) { }", "good", "good"},

		{ccsyntax.CPP, "struct S { S() : a(1), b{2} { } ~S() { } int m() const { return 1; } };", "S|~S|m", ""},
		{ccsyntax.CPP, "struct S { S() = default; S(int) = delete; virtual void f() = 0; };", "", ""},
		{ccsyntax.CPP, "struct S { friend void f(S a) { } template <class U> operator U() { } };", "f|operator U", "f"},
		{ccsyntax.CPP, "A::B::B(int x) : a(x) { }", "A::B::B", ""},
		{ccsyntax.CPP, "A::~A() { }", "A::~A", ""},
		{ccsyntax.CPP, "int A::\n  f(int x) const { return 1; }", "A:: f", "f"},
		{ccsyntax.CPP, "void ::A::f() { }", "::A::f", "f"},
		{ccsyntax.CPP, "template <class T> T *N<T>::get() { return 0; }", "N<T>::get", "get"},
		{ccsyntax.CPP, "template <> int foo<int>(int a) { return 0; }", "foo<int>", "foo"},
		{ccsyntax.CPP, "const S &S::operator=(const S &o) { return *this; }", "S::operator=", ""},
		{ccsyntax.CPP, "bool operator&&(A a, B b) { return 1; }", "operator&&", ""},
		{ccsyntax.CPP, "int S::operator()(int a) { return 1; }", "S::operator()", ""},
		{ccsyntax.CPP, "S::operator const char *() const { return 0; }", "S::operator const char *", ""},
		{ccsyntax.CPP, "struct S { operator const T &() const { return t; } };", "operator const T &", ""},
		{ccsyntax.CPP, "int S::*f() { return 0; }", "f", "f"},
		{ccsyntax.CPP, "int (S::*f(int a))(int) { return 0; }", "f", "f"},
		{ccsyntax.CPP, "[[nodiscard]] int f [[x]] () { return 0; }", "f", "f"},
		{ccsyntax.CPP, "int f() try { return 1; } catch (...) { return 3; }", "f", "f"},
		{ccsyntax.CPP, "S::S() try : a(1) { x(); } catch (...) { y(); }", "S::S", ""},
		{ccsyntax.CPP, "auto f() -> int { auto l = [](int a) { return a; }; return l(1); }", "f", "f"},
		{ccsyntax.CPP, "auto l = [](int a) { return a; };", "", ""},
		{ccsyntax.CPP, "void f() { struct L { L() { } int m() { return 1; } }; }", "f|L|m", "f"},
		{ccsyntax.CPP, "TEST(Foo, Bar) { x(); }", "TEST", ""},
		// Statements that the grammar takes for functions.
		{ccsyntax.CPP, "void f() { foreach (a, b) { x(); } }", "f", "f"},
		{ccsyntax.CPP, "void f() { else if (a) { x(); } }", "f", "f"},
	}

	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			var names []string

			funcs := All(parse(t, tt.lang, tt.src))
			for _, f := range funcs {
				names = append(names, f.Name)
			}

			assert.Equal(t, tt.want, strings.Join(names, "|"))

			if len(funcs) > 0 {
				assert.Equal(t, tt.base, funcs[0].BaseName)
			}
		})
	}
}

func TestInner(t *testing.T) {
	funcs := All(parse(t, ccsyntax.CPP, `void f() {
	struct A { void g() { struct B { void h() { } }; } void i() { } };
}
void j() { }`))

	require.Len(t, funcs, 5)
	assert.Equal(t, 6, funcs[0].Pos.Column)

	inner := func(i int) (names []string) {
		for _, f := range funcs[i].Inner {
			names = append(names, f.Name)
		}

		return names
	}

	assert.Equal(t, []string{"g", "i"}, inner(0))
	assert.Equal(t, []string{"h"}, inner(1))
	assert.Empty(t, inner(4))
}

// calls returns the names of the called functions in the code of f.
func calls(f *Func) string {
	var (
		names []string
		walk  func(n Node)
	)

	walk = func(n Node) {
		if n.Kind() == "call_expression" {
			names = append(names, n.Field("function").Text())
		}

		for c := range f.Children(n) {
			walk(c)
		}
	}

	for _, n := range f.Code() {
		walk(n)
	}

	return strings.Join(names, " ")
}

func TestCode(t *testing.T) {
	tests := []struct {
		name, src string
		want      []string // the calls of each function
	}{
		{"initializers", "S::S() : a(x()) { y(); }", []string{"x y"}},
		{"try initializers", "S::S() try : a(x()) { y(); } catch (...) { z(); }", []string{"x y z"}},
		{"local class", "void f() { a(); struct L { L() { b(); } }; c(); }", []string{"a c", "b"}},
		{"lambda", "void f() { a([] { b(); }); }", []string{"a b"}},
		{"macro loop", "void f() { foreach (a, b) { c(); } d(); }", []string{"c d"}},
		{
			"conditions of #if",
			"void f() {\n#if A(1) && B(2)\n a();\n#elif C(1)\n b();\n#else\n c();\n#endif\n}\n",
			[]string{"a b c"},
		},
		{"comments", "void f() { /* x(); */ a(); // y();\n }", []string{"a"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, f := range All(parse(t, ccsyntax.CPP, tt.src)) {
				got = append(got, calls(f))
			}

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestLogicalOp(t *testing.T) {
	for op, want := range map[string]string{"&&": "&&", "and": "&&", "||": "||", "or": "||", "+": "", "&": ""} {
		f := All(parse(t, ccsyntax.CPP, "int f() { return a "+op+" b; }"))[0]

		got := "none"

		f.Body.Inspect(func(n Node) bool {
			if n.Kind() == "binary_expression" {
				got = LogicalOp(n)
			}

			return true
		})
		assert.Equal(t, want, got, op)
	}

	assert.Empty(t, LogicalOp(Node{}))
}
