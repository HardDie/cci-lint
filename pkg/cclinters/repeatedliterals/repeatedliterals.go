// Package repeatedliterals is the repeated-literals linter: literals that are repeated in a file
// and should be a named constant (golangci-lint analog: goconst).
//
// Few false reports matter more than finding all, so these do not count: preprocessor lines,
// brace initializers and enums, attributes, assembly, messages of assertions, translated text,
// formats, messages for people and strings that are joined with a macro.
package repeatedliterals

import (
	"errors"
	"fmt"
	"regexp"
	"sync"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "repeated-literals"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.RepeatedLiteralsSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.RepeatedLiterals
	}

	var once sync.Once

	c, badSettings := newChecker(settings)

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports literals that are repeated in a file and should be a named constant.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			if badSettings != nil {
				var err error

				once.Do(func() { err = badSettings }) // not again for every file

				return err
			}

			c.run(p)

			return nil
		},
	}
}

type checker struct {
	minLength      int
	minOccurrences int
	numbers        bool
	ignore         []*regexp.Regexp
}

func newChecker(s *config.RepeatedLiteralsSettings) (*checker, error) {
	c := &checker{minLength: s.MinLength, minOccurrences: s.MinOccurrences, numbers: s.Numbers}

	var errs []error

	for _, i := range s.Ignore {
		re, err := regexp.Compile(i)
		if err != nil {
			errs = append(errs, fmt.Errorf("ignore: %w", err))
			continue
		}

		c.ignore = append(c.ignore, re)
	}

	return c, errors.Join(errs...)
}

func (c *checker) ignored(content string) bool {
	for _, re := range c.ignore {
		if re.MatchString(content) {
			return true
		}
	}

	return false
}

// wanted reports whether a constant for the literal makes sense.
func (c *checker) wanted(l literal) bool {
	if l.number {
		return c.numbers && !isTrivial(l.content) && !c.ignored(l.content)
	}

	return l.length() >= c.minLength && l.isName() && !l.isFormat() && !c.ignored(l.content)
}

// repeated is a literal with its uses in the file.
type repeated struct {
	literal

	pos   ccsyntax.Position
	count int
}

func (c *checker) run(p *ccanalysis.Pass) {
	s := newScanner(p, c.numbers)
	s.defines(p)
	s.scan()

	var (
		all   []*repeated
		known = map[string]*repeated{}
	)

	for _, u := range s.uses {
		key := u.key()

		r, ok := known[key]
		if !ok {
			// An unwanted one is known as nil.
			if c.wanted(u.literal) {
				r = &repeated{literal: u.literal, pos: u.pos}
				all = append(all, r)
			}

			known[key] = r
		}

		if r != nil {
			r.count++
		}
	}

	for _, r := range all {
		if r.count < c.minOccurrences {
			continue
		}

		constant := s.constant(r.key())

		switch {
		case constant == "":
			p.Reportf(r.pos, "%s has %d occurrences, make it a constant", r, r.count)
		case r.number: // it may be the same value by chance
			p.Reportf(r.pos, "%s has %d occurrences, make it a constant; %s has the same value", r, r.count, constant)
		default:
			p.Reportf(r.pos, "%s has %d occurrences, use %s", r, r.count, constant)
		}
	}
}
