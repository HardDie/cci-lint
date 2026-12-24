package ccsyntax

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func parsed(t *testing.T, src string) *Tree {
	t.Helper()

	tree, err := Parse(C, []byte(src))
	require.NoError(t, err)
	t.Cleanup(tree.Close)

	return tree
}

func TestNode(t *testing.T) {
	tree := parsed(t, "/* c */\nint f(int a) {\n  return a;\n}\n")

	var fn Node
	for c := range tree.Root().Children() {
		fn = c
	}

	assert.Equal(t, "function_definition", fn.Kind())
	assert.True(t, fn.IsNamed())
	assert.Equal(t, Position{Offset: 8, Line: 2, Column: 1}, fn.Pos())
	assert.Equal(t, Position{Offset: 36, Line: 4, Column: 2}, fn.End())
	assert.Equal(t, "{\n  return a;\n}", fn.Field("body").Text())
	assert.Equal(t, "translation_unit", fn.Parent().Kind())
	assert.True(t, fn.Parent().Parent().IsZero())

	none := fn.Field("nothing")
	assert.True(t, none.IsZero())
	assert.Empty(t, none.Kind())
	assert.Empty(t, none.Text())
	assert.False(t, none.HasProblem())
	assert.True(t, none.Field("x").IsZero())

	for range none.Children() {
		t.Error("no children")
	}

	none.Inspect(func(Node) bool {
		t.Error("no nodes")
		return true
	})

	// Inspect stays below its node.
	var kinds []string

	fn.Field("body").Inspect(func(n Node) bool {
		kinds = append(kinds, n.Kind())
		return n.Kind() != "return_statement"
	})
	assert.Equal(t, []string{"compound_statement", "{", "return_statement", "}"}, kinds)
}

func functions(tree *Tree) []string {
	var res []string

	tree.Reliable(func(n Node) { res = append(res, n.Field("declarator").Text()) }, functionKind)

	return res
}

func TestTree_Reliable(t *testing.T) {
	tree := parsed(t, "int a(void) { return 1; }\nint b(void) { return +; }\nint c(void) { return g(3) @ h(4); }\n")
	assert.Equal(t, []string{"a(void)"}, functions(tree))

	// Good parts of a bad function are still there, but not what is in the ERROR node.
	n := 0

	tree.Reliable(func(Node) { n++ })
	assert.Positive(t, n)

	// Here the ERROR is the root.
	tree = parsed(t, "void f( {\nint good(void) { return 1; }\n")
	require.True(t, tree.HasError())
	assert.Equal(t, []string{"good(void)"}, functions(tree))
}

// The copy must be the same tree as the one of tree-sitter.
func TestTree_Copy(t *testing.T) {
	for _, src := range []string{
		"", "int", "/* a */\r\nint f(int a) {\r\n\tif (a) return \"é\"[0];\r\n}\r\n#define X 1\nint b;",
		"int f( { return 1; }\nstruct s { int x };", "void f(void) { a = ; g(1, }",
	} {
		tree := parsed(t, src)
		tree.Root()

		c := tree.ts.RootNode().Walk()
		defer c.Close()

		for i := range tree.nodes {
			want, got := c.Node(), Node{tree: tree, i: int32(i)}
			start, end := want.StartPosition(), want.EndPosition()

			assert.Equal(t, want.Kind(), got.Kind())
			assert.Equal(t, want.IsNamed(), got.IsNamed())
			assert.Equal(t, want.HasError(), got.HasProblem(), got.Kind())
			assert.Equal(t, Position{Offset: int(want.StartByte()), Line: int(start.Row) + 1, Column: int(start.Column) + 1}, got.Pos())
			assert.Equal(t, Position{Offset: int(want.EndByte()), Line: int(end.Row) + 1, Column: int(end.Column) + 1}, got.End())

			if p := want.Parent(); p != nil {
				assert.Equal(t, p.Kind(), got.Parent().Kind())
			}

			if name := c.FieldName(); name != "" {
				assert.False(t, got.Parent().Field(name).IsZero())
			}

			for next := c.GotoFirstChild(); !next; {
				if next = c.GotoNextSibling(); !next && !c.GotoParent() {
					assert.Equal(t, len(tree.nodes)-1, i)
					break
				}
			}
		}
	}
}
