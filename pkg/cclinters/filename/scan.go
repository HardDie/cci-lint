package filename

import (
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// file is what stands at the top level of a file, in namespaces and extern "C" too.
type file struct {
	// complete is false if the braces do not match, for example because of #if branches.
	complete bool
	// classes are defined here with the keyword class.
	classes []*class
	// owners are the classes with methods defined outside of the class.
	owners []*class
	// others are the names of structs, unions, enums, namespaces, aliases and macros.
	others []string
	// functions counts the definitions of functions that are no methods.
	functions int
	// hasMain is set if the program starts here.
	hasMain bool
	// size is the number of tokens of code.
	size int
}

// class returns the class with that name that is defined here, or nil.
func (f *file) class(name string) *class { return find(f.classes, name) }

// owner returns the class with that name that has methods here, or nil.
func (f *file) owner(name string) *class { return find(f.owners, name) }

func find(classes []*class, name string) *class {
	for _, c := range classes {
		if c.name == name {
			return c
		}
	}

	return nil
}

type class struct {
	// name is without template arguments; "A::B" if it is written like that.
	name string
	// pos is where the class is defined, or its first method.
	pos     ccsyntax.Position
	methods int
	// size is the number of tokens of the class or of the methods.
	size int
	// proven means that it can't be a namespace.
	proven bool
}

// scanner splits the code into what stands before each ";" or block of the top level.
type scanner struct {
	src  []byte
	code []ccsyntax.Token
	file file
}

func scan(src []byte, tokens []ccsyntax.Token) *file {
	s := &scanner{src: src}

	for i, t := range tokens {
		if !t.IsComment() {
			s.file.size++ // directives too: a list of #include lines is content
		}

		switch {
		case t.Directive:
			if i >= 2 && tokens[i-1].Is(src, "define") && tokens[i-2].Is(src, "#") {
				s.file.others = append(s.file.others, t.Text(src))
			}
		case !t.IsComment():
			s.code = append(s.code, t)
		}
	}

	namespaces := 0
	start := 0

	for i := 0; i < len(s.code); i++ {
		switch s.text(i) {
		case ";":
			s.alias(start, i)
			start = i + 1
		case "(", "[":
			i = s.skip(i)
		case "}":
			if namespaces == 0 {
				return &s.file
			}

			namespaces--
			start = i + 1
		case "{":
			if s.namespace(start, i) {
				namespaces++
				start = i + 1

				continue
			}

			end := s.skip(i)
			if end == len(s.code) {
				return &s.file
			}

			s.block(start, i, end)

			i, start = end, end+1
		}
	}

	s.file.complete = namespaces == 0
	s.nestOwners()

	return &s.file
}

func (s *scanner) text(i int) string {
	if i < 0 || i >= len(s.code) {
		return ""
	}

	return s.code[i].Text(s.src)
}

func (s *scanner) isIdent(i int) bool {
	return i >= 0 && i < len(s.code) && s.code[i].Kind == ccsyntax.TokenIdent
}

// skip returns the index of the bracket that closes the one at i, or len(code).
func (s *scanner) skip(i int) int {
	depth := 0

	for ; i < len(s.code); i++ {
		switch s.text(i) {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			if depth--; depth == 0 {
				return i
			}
		}
	}

	return len(s.code)
}

// skipAngles returns the index after the template arguments that start at i, or i if there are none.
func (s *scanner) skipAngles(i, end int) int {
	if s.text(i) != "<" {
		return i
	}

	for depth, j := 0, i; j < end; j++ {
		switch s.text(j) {
		case "<":
			depth++
		case ">":
			depth--
		case ">>":
			depth -= 2
		case "(", "[", "{":
			j = s.skip(j)
		}

		if depth <= 0 {
			return j + 1
		}
	}

	return i
}

// namespace reports whether the brace at open belongs to a namespace or extern "C".
func (s *scanner) namespace(start, open int) bool {
	if open-start >= 2 && s.text(open-2) == "extern" && s.code[open-1].Kind == ccsyntax.TokenString {
		return true
	}

	for i := start; i < open; i++ {
		switch s.text(i) {
		case "namespace":
			for j := i + 1; j < open; j++ {
				if s.isIdent(j) {
					s.file.others = append(s.file.others, s.text(j))
				}
			}

			return true
		case "(", "=":
			return false
		}
	}

	return false
}

// alias adds the name of "typedef ... name;" or "using name = ...;".
func (s *scanner) alias(start, end int) {
	switch {
	case s.text(start) == "typedef" && s.isIdent(end-1):
		s.file.others = append(s.file.others, s.text(end-1))
	case s.text(start) == "using" && s.text(start+2) == "=":
		s.file.others = append(s.file.others, s.text(start+1))
	}
}

// block looks at the tokens from start up to the block from open to end.
func (s *scanner) block(start, open, end int) {
	name := "" // of a function without a scope

	for i := start; i < open; i++ {
		switch s.text(i) {
		case "template":
			if next := s.skipAngles(i+1, open); next > i+1 {
				i = next - 1
			}
		case "class", "struct", "union", "enum":
			if s.typeDefinition(start, i, open, end) {
				return
			}
		case "=":
			return // an initializer
		case "operator":
			if s.text(i+1) == "(" {
				i += 2 // operator()
			}

			for i+1 < open && s.text(i+1) != "(" {
				i++
			}
		case "[":
			i = s.skip(i)
		case "(":
			// The first name with a scope is the function: macros may stand before it, and the
			// initializers of a constructor after it.
			if s.method(start, i, open, end) {
				return
			}

			name = s.text(i - 1)
			i = s.skip(i)
		}
	}

	if name != "" {
		s.file.functions++
	}

	switch name {
	case "main", "wmain", "WinMain", "wWinMain", "DllMain":
		s.file.hasMain = true
	}
}

// typeDefinition adds the type if the keyword at i starts a definition, not just names a type.
func (s *scanner) typeDefinition(start, i, open, end int) bool {
	var (
		keyword = s.text(i)
		name    string
		pos     ccsyntax.Position
	)

	if keyword == "enum" && (s.text(i+1) == "class" || s.text(i+1) == "struct") {
		i++
	}

	for i++; i < open && s.text(i) != ":"; i++ { // after ":" are the base classes
		switch text := s.text(i); {
		case text == "final" && name != "":
		case text == "(" || text == "[":
			i = s.skip(i) // alignas( 16 ), [[attribute]]

			if i+1 >= open || s.text(i+1) == ":" {
				return false // a function with "class X" as its type
			}
		case text == "<":
			next := s.skipAngles(i, open)
			if next == i {
				return false
			}

			i = next - 1
		case text == "::":
			name += "::"
		case !s.isIdent(i):
			return false
		case strings.HasSuffix(name, "::"):
			name += text
		default: // the last one is the name; macros stand before it
			name, pos = text, s.code[i].Pos
		}
	}

	switch {
	case name == "":
	case keyword != "class":
		s.file.others = append(s.file.others, name)
	default:
		add(&s.file.classes, name, pos).size += end - start
	}

	return true
}

// method adds the function with parameters at paren and a body from open to end, if its name has
// a scope.
func (s *scanner) method(start, paren, open, end int) bool {
	first, scope := s.scope(start, paren)
	if len(scope) == 0 {
		return false
	}

	c := add(&s.file.owners, strings.Join(scope, "::"), s.code[first].Pos)
	c.methods++
	c.size += end - start

	// Constructors, destructors and const methods.
	last := scope[len(scope)-1]
	c.proven = c.proven || s.text(paren-1) == last || s.text(paren-2) == "~" || s.text(s.skip(paren)+1) == "const"

	for i := open; i < end && !c.proven; i++ {
		c.proven = s.text(i) == "this"
	}

	return true
}

// scope returns the names before the last "::" of the function name that ends before paren, without
// template arguments, and the index of the first one.
func (s *scanner) scope(start, paren int) (first int, scope []string) {
	i := paren - 1

	// To the start of the last part: a name, "~A" or "operator ...".
	for j := i; j >= start; j-- {
		if s.text(j) == "operator" {
			i = j
			break
		}
	}

	if s.text(i-1) == "~" {
		i--
	}

	for i-2 >= start && s.text(i-1) == "::" {
		i = s.beforeAngles(i-2, start)
		if !s.isIdent(i) {
			break
		}

		scope = append(scope, s.text(i))
		first = i
	}

	slices.Reverse(scope)

	return first, scope
}

// beforeAngles returns the index before the template arguments that end at i, or i.
func (s *scanner) beforeAngles(i, start int) int {
	depth := 0

	for j := i; j >= start; j-- {
		switch s.text(j) {
		case ">":
			depth++
		case ">>":
			depth += 2
		case "<":
			depth--
		}

		if depth <= 0 {
			if j == i {
				return i
			}

			return j - 1
		}
	}

	return i
}

// nestOwners gives the methods of A::B to A if A has methods too.
func (s *scanner) nestOwners() {
	owners := s.file.owners

	s.file.owners = slices.DeleteFunc(slices.Clone(owners), func(c *class) bool {
		for _, outer := range owners {
			if outer != c && strings.HasPrefix(c.name, outer.name+"::") {
				outer.methods += c.methods
				outer.size += c.size
				return true
			}
		}

		return false
	})
}

func add(classes *[]*class, name string, pos ccsyntax.Position) *class {
	if c := find(*classes, name); c != nil {
		return c
	}

	c := &class{name: name, pos: pos}
	*classes = append(*classes, c)

	return c
}
