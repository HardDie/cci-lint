package cppcheck

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/fsutils"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

// Some rules are about the whole project, such as a macro that no file uses. The addon checks
// them for the files of one process, and here that is always one file. So its reports about them are
// dropped, and this file does the same with the summaries of all processes. The other way, one more
// process for all files, would do the work twice and one file after the other.
//
// The logic is that of analyse_ctu_info in misra.py, with these changes:
//   - 5.9: the same static function of a header, seen from two sources, is not two functions;
//   - 8.6: several main functions are several programs;
//   - 8.7: a name that a file uses twice is still used in one file.

// projectRules are the rules that need all files.
var projectRules = map[string]bool{
	"2.3": true, "2.4": true, "2.5": true, "5.6": true, "5.7": true,
	"5.8": true, "5.9": true, "8.5": true, "8.6": true, "8.7": true,
}

// absenceRules are the ones that say that something is not there. They need really all files.
var absenceRules = map[string]bool{"2.3": true, "2.4": true, "2.5": true, "8.7": true}

// name is an entry of a summary.
type name struct {
	Name   string `json:"name"`
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Used   bool   `json:"used"`
	Decl   bool   `json:"decl"`
}

func (n *name) sameLine(o *name) bool { return n.File == o.File && n.Line == o.Line }

// place is a report about a rule.
type place struct {
	rule string
	name name
}

// projectNames has the summaries of all files.
type projectNames struct {
	typedefs, tags                map[string][]*name
	macros                        map[string]*name
	declared, defined, own, local map[string]*name
	usedIn                        map[string]map[string]bool

	seen   map[string]bool
	places []place
}

func newProjectNames() *projectNames {
	return &projectNames{
		typedefs: map[string][]*name{}, tags: map[string][]*name{}, macros: map[string]*name{},
		declared: map[string]*name{}, defined: map[string]*name{}, own: map[string]*name{}, local: map[string]*name{},
		usedIn: map[string]map[string]bool{}, seen: map[string]bool{},
	}
}

func (p *projectNames) report(rule string, names ...*name) {
	for _, n := range names {
		key := fmt.Sprintf("%s %s:%d:%d", rule, n.File, n.Line, n.Column)
		if !p.seen[key] {
			p.seen[key] = true
			p.places = append(p.places, place{rule: rule, name: *n})
		}
	}
}

// add reads the summary of one file: a JSON object per line.
func (p *projectNames) add(summary []byte) error {
	const longest = 256 << 20

	lines := bufio.NewScanner(bytes.NewReader(summary))
	lines.Buffer(nil, longest)

	for lines.Scan() {
		if len(bytes.TrimSpace(lines.Bytes())) == 0 {
			continue
		}

		var s struct {
			Summary string          `json:"summary"`
			Data    json.RawMessage `json:"data"`
		}

		if err := json.Unmarshal(lines.Bytes(), &s); err != nil {
			return err
		}

		if !strings.HasPrefix(s.Summary, "Misra") {
			continue
		}

		var names []*name
		if err := json.Unmarshal(s.Data, &names); err != nil {
			return fmt.Errorf("%s: %w", s.Summary, err)
		}

		p.addNames(s.Summary, names)
	}

	return lines.Err()
}

func (p *projectNames) addNames(kind string, names []*name) {
	for _, n := range names {
		switch kind {
		case "MisraTypedefInfo":
			p.addUnique(p.typedefs, n, "5.6")
		case "MisraTagName":
			p.addUnique(p.tags, n, "5.7")
		case "MisraMacro":
			if old := p.macros[n.Name]; old != nil {
				old.Used = old.Used || n.Used
			} else {
				p.macros[n.Name] = n
			}
		case "MisraExternalIdentifiers":
			p.addExternal(n)
		case "MisraInternalIdentifiers":
			if old := p.own[n.Name]; old != nil && !old.sameLine(n) {
				p.report("5.9", old, n)
			}

			p.own[n.Name] = n
		case "MisraLocalIdentifiers":
			p.local[n.Name] = n
		case "MisraUsage":
			if p.usedIn[n.Name] == nil {
				p.usedIn[n.Name] = map[string]bool{}
			}

			p.usedIn[n.Name][n.File] = true
		}
	}
}

func (p *projectNames) addUnique(all map[string][]*name, n *name, rule string) {
	for _, old := range all[n.Name] {
		if old.sameLine(n) {
			old.Used = old.Used || n.Used
			return
		}
	}

	if len(all[n.Name]) > 0 {
		p.report(rule, all[n.Name][0], n)
	}

	all[n.Name] = append(all[n.Name], n)
}

func (p *projectNames) addExternal(n *name) {
	if n.Decl {
		if old := p.declared[n.Name]; old != nil && !old.sameLine(n) {
			p.report("8.5", old, n)
		}

		p.declared[n.Name] = n

		return
	}

	if old := p.defined[n.Name]; old != nil && old.File != n.File && n.Name != "main" {
		p.report("8.6", old, n)
	}

	p.defined[n.Name] = n
}

// finish returns the reports, in the order of the files.
func (p *projectNames) finish() []place {
	for rule, all := range map[string]map[string][]*name{"2.3": p.typedefs, "2.4": p.tags} {
		for _, names := range all {
			for _, n := range names {
				if !n.Used {
					p.report(rule, n)
				}
			}
		}
	}

	for _, n := range p.macros {
		if !n.Used {
			p.report("2.5", n)
		}
	}

	external := maps.Clone(p.declared)
	maps.Copy(external, p.defined)

	for id, n := range external {
		for _, other := range []*name{p.own[id], p.local[id]} {
			if other != nil {
				p.report("5.8", other, n)
			}
		}
	}

	for id, n := range p.defined {
		if len(p.usedIn[id]) == 1 && p.usedIn[id][n.File] {
			p.report("8.7", n)
		}
	}

	slices.SortFunc(p.places, func(a, b place) int {
		return cmp.Or(strings.Compare(a.name.File, b.name.File), a.name.Line-b.name.Line,
			a.name.Column-b.name.Column, strings.Compare(a.rule, b.rule))
	})

	return p.places
}

// checkProject checks the rules about all files with the summaries of the requests.
func (l *Linter) checkProject(lc *linter.Context, m *misra, requests []*request, skipped *skipped) ([]result.Issue, error) {
	var (
		names  = newProjectNames()
		failed int
	)

	for _, r := range requests {
		if len(r.summary) == 0 {
			failed++
			continue
		}

		if err := names.add(r.summary); err != nil {
			return nil, fmt.Errorf("%s: can't read the summary of the MISRA addon: %w", r.call.file, err)
		}
	}

	partial := failed > 0 || skipped.any()
	if partial {
		lc.Log.Warnf("MISRA rules 2.3, 2.4, 2.5 and 8.7 are skipped: they need all files of the project, and not all could be checked")
	}

	// In diff mode only some sources are read, and a header alone says nothing about its users.
	partial = partial || lc.Mains != nil || fsutils.IsHeader(requests[0].call.file)

	var issues []result.Issue

	for _, p := range names.finish() {
		if partial && absenceRules[p.rule] || l.suppresses(misraPrefix+p.rule) {
			continue
		}

		file := filepath.FromSlash(p.name.File)
		if abs, err := filepath.Abs(file); err == nil {
			file = abs
		}

		issues = append(issues, result.Issue{
			FromLinter: linterName, Text: m.text(p.rule), Severity: toolrun.SeverityWarning,
			Pos: result.Position{Filename: file, Line: p.name.Line, Column: p.name.Column},
		})
	}

	return issues, nil
}

// suppresses is for reports that do not come from cppcheck, which applies the setting itself.
func (l *Linter) suppresses(id string) bool {
	return slices.ContainsFunc(l.suppress, func(pattern string) bool {
		ok, err := path.Match(pattern, id)
		return err == nil && ok
	})
}
