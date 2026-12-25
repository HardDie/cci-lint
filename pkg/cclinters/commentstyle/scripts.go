package commentstyle

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// scripts are the alphabets that a comment may use.
type scripts struct {
	// names is the list for messages.
	names  string
	tables []*unicode.RangeTable
}

// newScripts returns nil if all scripts are allowed, or if a name is wrong.
func newScripts(names []string) (*scripts, error) {
	if len(names) == 0 {
		return nil, nil
	}

	// Letters of no script in particular, such as the micro sign, are always fine.
	s := &scripts{names: strings.Join(names, ", "), tables: []*unicode.RangeTable{unicode.Common, unicode.Inherited}}

	var errs []error

	for _, name := range names {
		table := unicode.Scripts[name]
		if table == nil {
			errs = append(errs, fmt.Errorf("scripts: unknown Unicode script %q", name))
			continue
		}

		s.tables = append(s.tables, table)
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	return s, nil
}

// check reports the first letter of another script. A comment in another encoding than UTF-8 is
// skipped: nobody can say which letters it has.
func (s *scripts) check(p *ccanalysis.Pass, comment []ccsyntax.Token) {
	for _, t := range comment {
		pos, text := t.Pos, t.Text(p.Src)
		if !utf8.ValidString(text) {
			continue
		}

		for i, r := range text {
			switch {
			case r == '\n':
				pos.Line++
				pos.Column = -i // so that the next byte has column 1
			case unicode.IsLetter(r) && !unicode.In(r, s.tables...):
				pos.Column += i
				p.Reportf(pos, "comment has %s letters, only %s ones are allowed", scriptOf(r), s.names)

				return
			}
		}
	}
}

func scriptOf(r rune) string {
	for name, table := range unicode.Scripts {
		if unicode.Is(table, r) {
			return name
		}
	}

	return "unknown"
}
