// Package includeorder is the include-order linter: local, project and system headers stand in
// groups with blank lines in between, no header is included twice, local headers have quotes and
// project headers have <>.
//
// The first of these that fits tells the group of a header:
//   - "name.h" in name.c is local;
//   - a name that matches a pattern of the setting "local" is local, "" or <>;
//   - a name that matches one of "project" is a project header, "" or <>;
//   - with "detect", a header next to the file or in its module is local, see detect;
//   - a header of the standard library is a system header, "" or <>;
//   - with "detect", the other "" are project headers: the compiler finds them with -I only;
//   - of the others, "" are local and <> are system headers.
//
// Quotes around standard headers are the business of include-style.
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
	rules     rules
	overrides []override
	err       error
	errOnce   sync.Once
}

// rules are the settings for one file.
type rules struct {
	order          []string
	local, project []*regexp.Regexp
	detectLocal    bool
	moduleDirs     []string
	blankLines     bool
}

// override changes the rules of the files that match path.
type override struct {
	path  *regexp.Regexp
	apply func(r *rules)
}

// New creates the linter; nil settings mean the defaults.
func New(settings *config.IncludeOrderSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.IncludeOrder
	}

	c := newChecker(settings)

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Checks the groups and the quotes of local, project and system headers, and reports repeated includes.",
		Load: ccanalysis.LoadTokens,
		Run:  c.run,
	}
}

func newChecker(settings *config.IncludeOrderSettings) *checker {
	var errs []error

	compile := func(name string, patterns ...string) []*regexp.Regexp {
		res := make([]*regexp.Regexp, 0, len(patterns))

		for _, pattern := range patterns {
			re, err := regexp.Compile(pattern)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", name, err))
				continue
			}

			res = append(res, re)
		}

		return res
	}

	c := &checker{rules: rules{
		order: settings.Order, detectLocal: settings.Detect, moduleDirs: settings.ModuleDirs, blankLines: settings.BlankLines,
		local: compile("local", settings.Local...), project: compile("project", settings.Project...),
	}}

	for i, o := range settings.Overrides {
		name := fmt.Sprintf("overrides[%d].", i)
		local, project := compile(name+"local", o.Local...), compile(name+"project", o.Project...)

		path := compile(name+"path", o.Path)
		if len(path) == 0 {
			continue
		}

		c.overrides = append(c.overrides, override{path: path[0], apply: func(r *rules) {
			// An empty list is a value too: it replaces the one above.
			if o.Order != nil {
				r.order = o.Order
			}

			if o.Local != nil {
				r.local = local
			}

			if o.Project != nil {
				r.project = project
			}

			if o.Detect != nil {
				r.detectLocal = *o.Detect
			}

			if o.ModuleDirs != nil {
				r.moduleDirs = o.ModuleDirs
			}

			if o.BlankLines != nil {
				r.blankLines = *o.BlankLines
			}
		}})
	}

	c.err = errors.Join(errs...)

	return c
}

// rulesFor returns the rules of a file. All matching overrides apply in order.
func (c *checker) rulesFor(p *ccanalysis.Pass) rules {
	r := c.rules

	name := p.File
	if rel, err := filepath.Rel(p.BaseDir, p.File); err == nil {
		name = rel
	}

	name = filepath.ToSlash(name)

	for _, o := range c.overrides {
		if o.path.MatchString(name) {
			o.apply(&r)
		}
	}

	return r
}

func (c *checker) run(p *ccanalysis.Pass) error {
	r := c.rulesFor(p)
	includes := r.collect(p)

	// The sequences of includes that have an order, by their place, and the places from the top.
	sequences, places := map[place][]*include{}, []place{}

	for i := range includes {
		inc := &includes[i]

		if inc.brackets != "" {
			p.Reportf(inc.pos, "%s", inc.brackets)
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
		r.checkOrder(p, sequences[at])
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

func (r *rules) checkOrder(p *ccanalysis.Pass, seq []*include) {
	ranks := make([]int, len(seq))
	for i, inc := range seq {
		ranks[i] = inc.rank
	}

	keep := ordering.Keep(ranks, len(r.order))
	reported := -1 // the group of the run that has a report

	for i, inc := range seq {
		if i > 0 && (keep[i-1] || ranks[i-1] != inc.rank) {
			reported = -1
		}

		if keep[i] {
			if i > 0 && keep[i-1] && ranks[i-1] != inc.rank && r.blankLines && joined(p.Src, seq[i-1], inc) {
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
	// brackets is the text of the issue if "" should be <> or the other way round.
	brackets string
	rank     int // the index of the group in the settings, or -1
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

func (r *rules) collect(p *ccanalysis.Pass) []include {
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
			inc.group, inc.brackets = r.group(p, inc)
			inc.rank = slices.Index(r.order, inc.group)
			inc.special = !isHeader(inc.name) || isSetting(p.Src, directives[:i])

			res = append(res, inc)
		}
	}

	return res
}

// group returns the group of a header and the text of the issue if its delimiters are wrong.
func (r *rules) group(p *ccanalysis.Pass, inc include) (group, brackets string) {
	matches := func(re *regexp.Regexp) bool { return re.MatchString(inc.name) }

	switch {
	case inc.quoted && stem(path.Base(inc.name)) == stem(filepath.Base(p.File)):
		return config.IncludeLocal, ""
	case slices.ContainsFunc(r.local, matches):
		if !inc.quoted {
			brackets = fmt.Sprintf("local header %s should be included with quotes", inc.text)
		}

		return config.IncludeLocal, brackets
	case slices.ContainsFunc(r.project, matches):
		if inc.quoted {
			brackets = fmt.Sprintf("project header %s should be included with <>", inc.text)
		}

		return config.IncludeProject, brackets
	}

	if r.detectLocal {
		if group, brackets = r.detect(p, inc); group != "" {
			return group, brackets
		}
	}

	if inc.quoted && !stdheaders.Has(p.Lang, inc.name) {
		return config.IncludeLocal, ""
	}

	return config.IncludeSystem, ""
}

// detect tells the group of a header from its place, or returns "" if that says nothing.
//
// Compilers look for "name" next to the file first, and then where they look for <name>. So a header
// in quotes that is neither next to the file nor in its module comes from elsewhere with -I.
//
// <name> in the module of a source is a local header too, but not in all cases. <dir/name> may mean
// a file in another directory that has the same dir, such as <asm/page.h>. And headers in a directory
// of -I include each other with <>, so nothing is said about <> in headers.
func (r *rules) detect(p *ccanalysis.Pass, inc include) (group, brackets string) {
	switch standard := stdheaders.Has(p.Lang, inc.name); {
	case inc.quoted && p.FileExists(inc.name):
		return config.IncludeLocal, ""
	case standard:
		return "", ""
	case inc.quoted && r.inModule(p, inc.name):
		return config.IncludeLocal, ""
	case inc.quoted:
		return config.IncludeProject, fmt.Sprintf("header %s is not in this module, it should be included with <>", inc.text)
	case !isHeader(p.File) && !strings.Contains(inc.name, "/") && (p.FileExists(inc.name) || r.inModule(p, inc.name)):
		return config.IncludeLocal, fmt.Sprintf("header %s is in this module, it should be included with quotes", inc.text)
	default:
		return "", ""
	}
}

// inModule looks for a header in the directories of the module of a file, such as "inc" and "src".
// The nearest one of them around the file tells where the module is: that of apps/dhcp/src/net/a.c
// is apps/dhcp. For a file in none of them it is the directory of the file.
func (r *rules) inModule(p *ccanalysis.Pass, name string) bool {
	module := filepath.Dir(p.File)

	// Directories above the config are not a part of the project.
	for dir := module; ; dir = filepath.Dir(dir) {
		rel, err := filepath.Rel(p.BaseDir, dir)
		if err != nil || rel == "." || !filepath.IsLocal(rel) {
			break
		}

		if slices.Contains(r.moduleDirs, filepath.Base(dir)) {
			module = filepath.Dir(dir)
			break
		}
	}

	return slices.ContainsFunc(r.moduleDirs, func(dir string) bool {
		return p.FileExists(filepath.Join(module, dir, name))
	})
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
