// Package includeorder is the include-order linter: local, project and system headers stand in
// groups with blank lines in between, no header is included twice, and project headers have <>.
//
// The group of a header comes from its name alone:
//   - "name.h" in name.c is local;
//   - a name that matches one of the patterns in the settings is a project header, "" or <>;
//   - a header of the standard library is a system header, "" or <>;
//   - of the others, "" are local and <> are system headers.
//
// The linter does not look for the files, because cached results must depend on nothing but the
// file and the settings. Quotes around standard headers are the business of include-style.
//
// Each branch of #if has an order of its own, and code between two includes starts a new one.
// A second include is a duplicate only if the first one is always there when the second one is.
//
// Some includes have no order and may be repeated: those right after a #define or #undef, which
// may be a setting of the header, and files that are no headers, such as "list.def".
// assert.h may be repeated too: that is how NDEBUG gets a new meaning.
//
// There is no fix: a header may need the ones above it.
package includeorder

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/ordering"
	"github.com/HardDie/cci-lint/pkg/cclinters/internal/stdheaders"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "include-order"

type checker struct {
	order      []string
	project    []*regexp.Regexp
	blankLines bool
	err        error
	errOnce    sync.Once
}

// New creates the linter; nil settings mean the defaults.
func New(settings *config.IncludeOrderSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.IncludeOrder
	}

	c := &checker{order: settings.Order, blankLines: settings.BlankLines}

	var errs []error

	for _, pattern := range settings.Project {
		re, err := regexp.Compile(pattern)
		if err != nil {
			errs = append(errs, fmt.Errorf("project: %w", err))
			continue
		}

		c.project = append(c.project, re)
	}

	c.err = errors.Join(errs...)

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Checks the groups of local, project and system headers, and reports repeated includes.",
		Load: ccanalysis.LoadTokens,
		Run:  c.run,
	}
}

func (c *checker) run(p *ccanalysis.Pass) error {
	includes := c.collect(p)

	// The sequences of includes that have an order, by their place, and the places from the top.
	sequences, places := map[place][]*include{}, []place{}

	for i := range includes {
		inc := &includes[i]

		if inc.group == config.IncludeProject && inc.quoted {
			p.Reportf(inc.pos, `project header "%s" should be included with <>`, inc.name)
		}

		if inc.special {
			continue
		}

		if first := firstOf(includes[:i], inc); first != nil {
			p.Reportf(inc.pos, "header %s is already included on line %d", inc.text, first.pos.Line)
			continue
		}

		if inc.rank >= 0 {
			if sequences[inc.place] == nil {
				places = append(places, inc.place)
			}

			sequences[inc.place] = append(sequences[inc.place], inc)
		}
	}

	for _, at := range places {
		c.checkOrder(p, sequences[at])
	}

	var err error

	c.errOnce.Do(func() { err = c.err })

	return err
}

// firstOf returns an earlier include of the same header that is there whenever inc is, or nil.
func firstOf(earlier []include, inc *include) *include {
	switch inc.name {
	case "assert.h", "cassert":
		return nil
	}

	for i := range earlier {
		e := &earlier[i]
		if !e.special && e.group == inc.group && e.name == inc.name && slices.Contains(inc.branches, e.place.branch) {
			return e
		}
	}

	return nil
}

func (c *checker) checkOrder(p *ccanalysis.Pass, seq []*include) {
	ranks := make([]int, len(seq))
	for i, inc := range seq {
		ranks[i] = inc.rank
	}

	keep := ordering.Keep(ranks, len(c.order))
	reported := -1 // the group of the run that has a report

	for i, inc := range seq {
		if i > 0 && (keep[i-1] || ranks[i-1] != inc.rank) {
			reported = -1
		}

		if keep[i] {
			if i > 0 && keep[i-1] && ranks[i-1] != inc.rank && c.blankLines && joined(p.Src, seq[i-1], inc) {
				p.Reportf(inc.pos, "%s headers should have a blank line before them", inc.group)
			}

			continue
		}

		if reported == inc.rank {
			continue
		}

		reported = inc.rank

		where, other := "before", ordering.FirstAbove(ranks[:i], keep, inc.rank)
		if other < 0 {
			where, other = "after", ordering.LastBelow(ranks, keep, inc.rank)
		}

		p.Reportf(inc.pos, "%s header %s should stand %s the %s headers", inc.group, inc.text, where, seq[other].group)
	}
}

// joined reports whether b is the next directive after a with no blank line in between.
func joined(src []byte, a, b *include) bool {
	if b.index != a.index+1 {
		return false
	}

	lines := bytes.Split(src[a.end:b.start], []byte("\n"))

	// The first and the last one belong to the lines of the includes.
	for _, line := range lines[1:max(1, len(lines)-1)] {
		if len(bytes.TrimSpace(line)) == 0 {
			return false
		}
	}

	return true
}

// place is where includes are compared: a branch of #if and a part of it without code.
type place struct {
	branch int
	// code is the number of tokens outside of directives above the include.
	code int
}

type include struct {
	pos ccsyntax.Position
	// text is the name as written, with its delimiters. The name has "/" only.
	text, name string
	quoted     bool
	group      string
	rank       int // the index of the group in the settings, or -1
	// special includes have no order and may be repeated.
	special bool
	place   place
	// branches are the branches of #if around the include, from 0 for the whole file.
	branches []int
	// index is the number of the directive in the file.
	index int
	// start and end are the offsets of the "#" and after the name.
	start, end int
}

func (c *checker) collect(p *ccanalysis.Pass) []include {
	var (
		res        []include
		directives = ccsyntax.Directives(p.Tokens(), p.Src)
		branches   = []int{0}
		lastBranch int
		tokens     = p.Tokens()
		code, next int
	)

	for i, d := range directives {
		for ; next < len(tokens) && tokens[next].Pos.Offset < d.Hash.Pos.Offset; next++ {
			if !tokens[next].Directive && !tokens[next].IsComment() {
				code++
			}
		}

		switch d.Name {
		case "if", "ifdef", "ifndef":
			lastBranch++
			branches = append(slices.Clone(branches), lastBranch)
		case "elif", "elifdef", "elifndef", "else":
			if len(branches) > 1 {
				lastBranch++
				branches = append(slices.Clone(branches[:len(branches)-1]), lastBranch)
			}
		case "endif":
			if len(branches) > 1 {
				branches = branches[:len(branches)-1]
			}
		case "include", "import":
			if len(d.Args) == 0 || d.Args[0].Kind != ccsyntax.TokenHeaderName {
				continue
			}

			text := d.Args[0].Text(p.Src)
			inc := include{
				pos: d.Args[0].Pos, text: text, quoted: text[0] == '"',
				name:  strings.ReplaceAll(text[1:len(text)-1], `\`, "/"),
				place: place{branch: branches[len(branches)-1], code: code}, branches: branches,
				index: i, start: d.Hash.Pos.Offset, end: d.Args[0].End,
			}
			inc.group = c.group(p, inc)
			inc.rank = slices.Index(c.order, inc.group)
			inc.special = !isHeader(inc.name) || isSetting(p.Src, directives[:i])

			res = append(res, inc)
		}
	}

	return res
}

func (c *checker) group(p *ccanalysis.Pass, inc include) string {
	file := filepath.Base(p.File)

	switch {
	case inc.quoted && stem(path.Base(inc.name)) == stem(file):
		return config.IncludeLocal
	case slices.ContainsFunc(c.project, func(re *regexp.Regexp) bool { return re.MatchString(inc.name) }):
		return config.IncludeProject
	case inc.quoted && !stdheaders.Has(p.Lang, inc.name):
		return config.IncludeLocal
	default:
		return config.IncludeSystem
	}
}

func stem(name string) string { return strings.TrimSuffix(name, path.Ext(name)) }

// isHeader tells headers from other files, such as lists of macros and parts of code.
func isHeader(name string) bool {
	ext := strings.ToLower(path.Ext(name))
	return ext == "" || strings.HasPrefix(ext, ".h")
}

// isSetting reports whether the last directive defines or removes a macro that the next #include
// may use. An include guard is no such macro.
func isSetting(src []byte, above []ccsyntax.Directive) bool {
	if len(above) == 0 {
		return false
	}

	switch d := above[len(above)-1]; d.Name {
	case "undef":
		return true
	case "define":
		return len(above) != 2 || len(d.Args) == 0 || !strings.HasPrefix(above[0].Name, "if") ||
			!slices.ContainsFunc(above[0].Args, func(t ccsyntax.Token) bool { return t.Is(src, d.Args[0].Text(src)) })
	default:
		return false
	}
}
