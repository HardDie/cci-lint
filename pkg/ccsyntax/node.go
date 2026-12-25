package ccsyntax

import (
	"iter"
	"sort"
	"sync"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

// Node is a node of a Tree. It is a small value; the zero Node means "no node".
type Node struct {
	tree *Tree
	i    int32
}

// flatNode is a node copied out of tree-sitter. Each question to tree-sitter is a cgo call,
// so the tree is copied once and all linters walk the copy.
type flatNode struct {
	start, end int32
	parent     int32
	// next is the index after the last node of the subtree; the first child is at i+1.
	next  int32
	kind  uint16
	field uint16
	// problem is set for ERROR and MISSING nodes and everything around them.
	problem bool
	// inError is set in an ERROR node, but not in a function that is in there.
	inError bool
}

const errorKindID = 0xffff // ts_builtin_sym_error

// kindTable has what the grammar knows about node kinds and fields, by id.
type kindTable struct {
	names  []string
	named  []bool
	fields map[string]uint16
	// function is the id of functionKind.
	function uint16
}

func newKindTable(l *sitter.Language) *kindTable {
	t := &kindTable{fields: map[string]uint16{}, function: l.IdForNodeKind(functionKind, true)}

	for id := range l.NodeKindCount() {
		t.names = append(t.names, l.NodeKindForId(uint16(id)))
		t.named = append(t.named, l.NodeKindIsNamed(uint16(id)))
	}

	for id := 1; id <= int(l.FieldCount()); id++ {
		t.fields[l.FieldNameForId(uint16(id))] = uint16(id)
	}

	return t
}

var (
	kindsC   = sync.OnceValue(func() *kindTable { return newKindTable(langC) })
	kindsCPP = sync.OnceValue(func() *kindTable { return newKindTable(langCPP) })
)

func (t *Tree) kindTable() *kindTable {
	if t.lang == CPP {
		return kindsCPP()
	}

	return kindsC()
}

// flatten copies the tree, parents first.
func (t *Tree) flatten() []flatNode {
	c := t.ts.RootNode().Walk()
	defer c.Close()

	var (
		nodes = make([]flatNode, 0, len(t.src)/2)
		cur   = int32(-1) // the parent of the next node
	)

	for {
		n := c.Node()
		f := flatNode{
			start: int32(n.StartByte()), end: int32(n.EndByte()), parent: cur,
			kind: n.KindId(), field: c.FieldId(),
		}
		// A MISSING node is empty.
		f.problem = f.kind == errorKindID || f.start == f.end && n.IsMissing()

		if cur >= 0 {
			outer := &nodes[cur]
			f.inError = (outer.inError || outer.kind == errorKindID) && f.kind != t.kinds.function
		}

		i := int32(len(nodes))
		nodes = append(nodes, f)

		if c.GotoFirstChild() {
			cur = i
			continue
		}

		nodes[i].next = i + 1

		// The node is complete, and with it all parents that it is the last child of.
		for {
			if nodes[i].problem && cur >= 0 {
				nodes[cur].problem = true
			}

			if c.GotoNextSibling() {
				break
			}

			if !c.GotoParent() {
				return nodes
			}

			i = cur
			nodes[i].next = int32(len(nodes))
			cur = nodes[i].parent
		}
	}
}

// Root returns the root node, usually "translation_unit". The first call copies the tree.
// The tree must not be used by several goroutines before that.
func (t *Tree) Root() Node {
	if t.nodes == nil {
		t.kinds = t.kindTable()
		t.nodes = t.flatten()

		t.lines = append(t.lines, 0)

		for i, b := range t.src {
			if b == '\n' {
				t.lines = append(t.lines, i+1)
			}
		}
	}

	return Node{tree: t}
}

func (n Node) flat() *flatNode { return &n.tree.nodes[n.i] }

// IsZero reports whether there is no node.
func (n Node) IsZero() bool { return n.tree == nil }

// Kind returns the grammar's name of the node, such as "if_statement", or its text for
// punctuation and keywords. It is "" for the zero Node.
func (n Node) Kind() string {
	if n.IsZero() {
		return ""
	}

	id := n.flat().kind
	if id == errorKindID {
		return "ERROR"
	}

	return n.tree.kinds.names[id]
}

// IsNamed reports whether the node is more than punctuation or a keyword.
func (n Node) IsNamed() bool {
	if n.IsZero() {
		return false
	}

	id := n.flat().kind

	return id == errorKindID || n.tree.kinds.named[id]
}

// Pos returns the position of the first byte.
func (n Node) Pos() Position { return n.tree.position(int(n.flat().start)) }

// End returns the position after the last byte.
func (n Node) End() Position { return n.tree.position(int(n.flat().end)) }

func (t *Tree) position(offset int) Position {
	line := sort.SearchInts(t.lines, offset+1)
	return Position{Offset: offset, Line: line, Column: offset - t.lines[line-1] + 1}
}

// Text returns the source of the node as written in the file.
func (n Node) Text() string {
	if n.IsZero() {
		return ""
	}

	f := n.flat()

	return string(n.tree.src[f.start:f.end])
}

// Parent returns the parent, or the zero Node for the root.
func (n Node) Parent() Node {
	if n.IsZero() || n.flat().parent < 0 {
		return Node{}
	}

	return Node{tree: n.tree, i: n.flat().parent}
}

// Field returns the first child with that field name of the grammar, such as "body".
func (n Node) Field(name string) Node {
	if n.IsZero() {
		return Node{}
	}

	id, ok := n.tree.kinds.fields[name]
	if !ok {
		return Node{}
	}

	for c := range n.Children() {
		if c.flat().field == id {
			return c
		}
	}

	return Node{}
}

// Children returns all children, punctuation and comments included.
func (n Node) Children() iter.Seq[Node] {
	return func(yield func(Node) bool) {
		if n.IsZero() {
			return
		}

		nodes := n.tree.nodes
		for i, end := n.i+1, nodes[n.i].next; i < end; i = nodes[i].next {
			if !yield(Node{tree: n.tree, i: i}) {
				return
			}
		}
	}
}

// HasProblem reports whether the node is, or has inside, an ERROR or MISSING node.
func (n Node) HasProblem() bool { return !n.IsZero() && n.flat().problem }

// Inspect calls fn for n and everything below it, parents first.
// If fn returns false, the children of that node are skipped.
func (n Node) Inspect(fn func(Node) bool) {
	if n.IsZero() {
		return
	}

	nodes := n.tree.nodes
	for i, end := n.i, nodes[n.i].next; i < end; {
		if fn(Node{tree: n.tree, i: i}) {
			i++
		} else {
			i = nodes[i].next
		}
	}
}

// Reliable calls fn for the nodes of the tree that the parser has understood, parents first.
// If kinds are given, only for nodes of these kinds.
//
// Left out are nodes with a problem inside, and nodes in an ERROR node: linters must stay quiet
// about them (ADR 002). A function is judged by itself, because one ERROR may wrap a file of good
// functions: what is around it does not matter.
func (t *Tree) Reliable(fn func(Node), kinds ...string) {
	t.Root()

	want := make([]bool, len(t.kinds.names))
	for id, name := range t.kinds.names {
		want[id] = len(kinds) == 0

		for _, k := range kinds {
			want[id] = want[id] || k == name
		}
	}

	for i := range t.nodes {
		if f := &t.nodes[i]; !f.problem && !f.inError && want[f.kind] {
			fn(Node{tree: t, i: int32(i)})
		}
	}
}

// Functions returns the number of function definitions, and the positions of those that Reliable
// leaves out. Code that does not even look like a function to the parser is not counted.
func (t *Tree) Functions() (total int, unread []Position) {
	t.Root()

	for i := range t.nodes {
		n := Node{tree: t, i: int32(i)}
		if n.Kind() != "function_definition" {
			continue
		}

		total++

		if f := n.flat(); f.problem || f.inError {
			unread = append(unread, n.Pos())
		}
	}

	return total, unread
}
