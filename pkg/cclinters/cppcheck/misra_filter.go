package cppcheck

import (
	"bytes"
	"os"
	"sync"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
)

// implicitFunction is the rule about calls of undeclared functions. cppcheck does not read system
// headers, so for the addon every function from one that is not in the C standard is undeclared.
// The compiler knows better, and -Wall has a warning about it.
const implicitFunction = "17.3"

// misraFilter finds reports of the addon that are wrong for sure:
//   - 7.3, the suffix of a number: names such as "al" and "pl" look like numbers to the addon;
//   - 12.3, the comma operator: the comma in "int a, b;" is none;
//   - 19.2, unions: a use of a typedef or a member with a union type is one more report.
type misraFilter struct {
	mu    sync.Mutex
	files map[string]*misraSource
}

// misraSource is a file with reports. Many sources share a header.
type misraSource struct {
	lines [][]byte
	// commas are the ones between declared names.
	commas func() map[[2]int]bool
}

func (m *misraFilter) wrong(lc *linter.Context, rule string, pos result.Position) bool {
	switch rule {
	case implicitFunction:
		return true
	case "7.3":
		text := m.source(lc, pos.Filename).at(pos)

		return len(text) > 0 && text[0] != '.' && (text[0] < '0' || text[0] > '9')
	case "19.2":
		text := m.source(lc, pos.Filename).at(pos)

		return len(text) > 0 && !bytes.HasPrefix(text, []byte("union"))
	case "12.3":
		return m.source(lc, pos.Filename).commas()[[2]int{pos.Line, pos.Column}]
	default:
		return false
	}
}

func (m *misraFilter) source(lc *linter.Context, path string) *misraSource {
	m.mu.Lock()
	defer m.mu.Unlock()

	if s := m.files[path]; s != nil {
		return s
	}

	src, err := os.ReadFile(path)
	if err != nil {
		src = nil // then no report is known to be wrong
	}

	s := &misraSource{
		lines:  bytes.Split(src, []byte("\n")),
		commas: sync.OnceValue(func() map[[2]int]bool { return declarationCommas(src, lc.Syntax) }),
	}

	if m.files == nil {
		m.files = map[string]*misraSource{}
	}

	m.files[path] = s

	return s
}

// at returns the rest of the line from pos on, or nil if there is no such place.
func (s *misraSource) at(pos result.Position) []byte {
	if pos.Line < 1 || pos.Line > len(s.lines) || pos.Column < 1 || pos.Column > len(s.lines[pos.Line-1]) {
		return nil
	}

	return s.lines[pos.Line-1][pos.Column-1:]
}

func declarationCommas(src []byte, opts ccsyntax.Options) map[[2]int]bool {
	tree, err := ccsyntax.ParseWith(ccsyntax.C, src, opts)
	if err != nil {
		return nil
	}
	defer tree.Close()

	res := map[[2]int]bool{}

	tree.Root().Inspect(func(n ccsyntax.Node) bool {
		if n.Kind() == "," {
			switch n.Parent().Kind() {
			case "declaration", "field_declaration", "type_definition":
				res[[2]int{n.Pos().Line, n.Pos().Column}] = true
			}
		}

		return true
	})

	return res
}
