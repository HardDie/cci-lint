package clangtidy

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"

	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
)

// exportedDiagnostic is an entry of the file from --export-fixes. Its notes have fixes too, but
// those are alternatives to choose from, and "clang-tidy --fix" does not make them either.
type exportedDiagnostic struct {
	Name    string          `yaml:"DiagnosticName"`
	Message exportedMessage `yaml:"DiagnosticMessage"`
}

type exportedMessage struct {
	Text         string        `yaml:"Message"`
	File         string        `yaml:"FilePath"`
	Offset       int           `yaml:"FileOffset"`
	Replacements []replacement `yaml:"Replacements"`
}

type replacement struct {
	File   string `yaml:"FilePath"`
	Offset int    `yaml:"Offset"`
	Length int    `yaml:"Length"`
	Text   string `yaml:"ReplacementText"`
}

// planExport gives each job a file for its fixes.
func planExport(jobs []*job) (remove func(), err error) {
	dir, err := os.MkdirTemp("", "cci-lint-fixes-")
	if err != nil {
		return nil, err
	}

	for i, j := range jobs {
		j.export = filepath.Join(dir, fmt.Sprintf("%d.yaml", i))
	}

	return func() { _ = os.RemoveAll(dir) }, nil
}

// readExport returns the diagnostics that have fixes. Relative paths are relative to dir.
func readExport(path, dir string) ([]exportedDiagnostic, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil // nothing was found
	}

	if err != nil {
		return nil, err
	}

	var doc struct {
		Diagnostics []exportedDiagnostic `yaml:"Diagnostics"`
	}

	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}

	abs := func(p string) string {
		if p = filepath.FromSlash(p); !filepath.IsAbs(p) {
			p = filepath.Join(dir, p)
		}

		return filepath.Clean(p)
	}

	res := slices.DeleteFunc(doc.Diagnostics, func(d exportedDiagnostic) bool { return len(d.Message.Replacements) == 0 })
	for i := range res {
		m := &res[i].Message
		m.File = abs(m.File)

		for k := range m.Replacements {
			m.Replacements[k].File = abs(m.Replacements[k].File)
		}
	}

	shareIncludes(res)

	return res, nil
}

// shareIncludes adds new includes to all fixes of a check in a file. The check has a new include
// in one of its fixes only, but that one may be excluded.
func shareIncludes(diagnostics []exportedDiagnostic) {
	type owner struct{ check, file string }

	includes := map[owner][]replacement{}

	for _, d := range diagnostics {
		for _, r := range d.Message.Replacements {
			if o := (owner{d.Name, r.File}); isInclude(r.Text) && !slices.Contains(includes[o], r) {
				includes[o] = append(includes[o], r)
			}
		}
	}

	for i := range diagnostics {
		m := &diagnostics[i].Message

		for _, r := range includes[owner{diagnostics[i].Name, m.File}] {
			if !slices.Contains(m.Replacements, r) {
				m.Replacements = append(m.Replacements, r)
			}
		}
	}
}

func isInclude(text string) bool {
	return strings.HasPrefix(strings.TrimSpace(text), "#include")
}

// issueKey is what makes an issue the same one for several main files.
type issueKey struct {
	pos  result.Position
	text string
}

// addFixes sets the fixes of issues from what the jobs exported.
//
// A header is checked once per source, and only a fix that all of them agree on is right for all.
func addFixes(issues []result.Issue, jobs []*job) {
	var (
		srcs  = sources{}
		fixes = map[issueKey]*result.Fix{}
	)

	for _, j := range jobs {
		if j.export == "" {
			continue
		}

		// After errors the tool knows only a part of the code; "clang-tidy --fix" refuses too.
		var exported map[result.Position][]*exportedDiagnostic
		if !j.hasErrors() {
			exported = srcs.byPosition(j.fixes)
		}

		for _, issue := range j.report.issues {
			if issue.FromLinter != linterName {
				continue
			}

			key := issueKey{issue.Pos, issue.Text}
			fix := srcs.fixFor(&issue, exported[issue.Pos])

			if old, ok := fixes[key]; ok && !equalFixes(old, fix) {
				fix = nil
			}

			fixes[key] = fix
		}
	}

	for i := range issues {
		if issues[i].FromLinter == linterName {
			issues[i].Fix = fixes[issueKey{issues[i].Pos, issues[i].Text}]
		}
	}
}

func (j *job) hasErrors() bool {
	return j.err != nil ||
		slices.ContainsFunc(j.report.issues, func(i result.Issue) bool { return i.FromLinter == linter.Typecheck }) ||
		// Such as a wrong -std. Unknown optimization flags of gcc do not matter.
		slices.ContainsFunc(j.report.ignoredFlags, func(m string) bool { return !strings.HasPrefix(m, unknownArgument) })
}

func equalFixes(a, b *result.Fix) bool {
	return a != nil && b != nil && slices.Equal(a.Edits, b.Edits)
}

// renameEdits gives the edits the file names that Reportable gave the issues. The fixes are in
// the file of the issue only.
func renameEdits(issues []result.Issue) {
	for i := range issues {
		if issues[i].Fix == nil {
			continue
		}

		fix := &result.Fix{Edits: slices.Clone(issues[i].Fix.Edits)}
		for k := range fix.Edits {
			fix.Edits[k].Filename = issues[i].Pos.Filename
		}

		issues[i].Fix = fix
	}
}

// source is a file with the offsets of its lines.
type source struct {
	text  []byte
	lines []int
}

// sources has the files by path, nil for those that can't be read.
type sources map[string]*source

func (s sources) get(path string) *source {
	if src, ok := s[path]; ok {
		return src
	}

	s[path] = nil

	if text, err := os.ReadFile(path); err == nil {
		s[path] = &source{text: text, lines: lineStarts(text)}
	}

	return s[path]
}

// lineStarts counts lines as clang does: a lone "\r" ends one too.
func lineStarts(text []byte) []int {
	res := []int{0}

	for i, c := range text {
		if c == '\n' || c == '\r' && (i+1 == len(text) || text[i+1] != '\n') {
			res = append(res, i+1)
		}
	}

	return res
}

func (s sources) byPosition(diagnostics []exportedDiagnostic) map[result.Position][]*exportedDiagnostic {
	res := map[result.Position][]*exportedDiagnostic{}

	for i := range diagnostics {
		m := &diagnostics[i].Message

		src := s.get(m.File)
		if src == nil || m.Offset < 0 || m.Offset > len(src.text) {
			continue
		}

		line, found := slices.BinarySearch(src.lines, m.Offset)
		if found {
			line++
		}

		pos := result.Position{Filename: m.File, Line: line, Column: m.Offset - src.lines[line-1] + 1}
		res[pos] = append(res[pos], &diagnostics[i])
	}

	return res
}

// renameCheck gives things new names. Files that are not linted, or that declare them again, would
// keep the old ones, and nothing here knows about those files.
const renameCheck = "readability-identifier-naming"

// fixFor returns the fix of issue from the diagnostics at its position, or nil if there is none,
// or none that is surely right.
func (s sources) fixFor(issue *result.Issue, at []*exportedDiagnostic) *result.Fix {
	var fix *result.Fix

	for _, d := range at {
		if !matches(issue.Text, d) {
			continue
		}

		if d.Name == renameCheck {
			return nil
		}

		next := s.convert(issue.Pos.Filename, d.Message.Replacements)
		if next == nil || fix != nil && !equalFixes(fix, next) {
			return nil
		}

		fix = next
	}

	return fix
}

// matches compares with the text from toIssue, which has the names of all aliases of the check.
func matches(text string, d *exportedDiagnostic) bool {
	names, ok := strings.CutPrefix(text, d.Message.Text+" (")
	return ok && slices.Contains(strings.Split(strings.TrimSuffix(names, ")"), ","), d.Name)
}

// convert returns nil for a fix that must not be made alone or as it is.
func (s sources) convert(file string, replacements []replacement) *result.Fix {
	src := s.get(file)
	if src == nil {
		return nil
	}

	fix := &result.Fix{}

	for _, r := range replacements {
		// A new name for a declaration in a header, for example: other sources use it too.
		if r.File != file {
			return nil
		}

		end := r.Offset + r.Length
		if r.Offset < 0 || end < r.Offset || end > len(src.text) {
			return nil
		}

		// What was not UTF-8 is lost.
		if strings.ContainsRune(r.Text, utf8.RuneError) || src.leavesSeparator(r.Offset, end, r.Text) {
			return nil
		}

		fix.Edits = append(fix.Edits, result.Edit{Filename: file, Start: r.Offset, End: end, NewText: src.lineBreaks(r.Text)})
	}

	slices.SortStableFunc(fix.Edits, func(a, b result.Edit) int { return a.Start - b.Start })

	return fix
}

// lineBreaks puts the line breaks of the file into text, which clang-tidy writes with "\n".
func (s *source) lineBreaks(text string) string {
	if i := bytes.IndexByte(s.text, '\n'); i <= 0 || s.text[i-1] != '\r' {
		return text
	}

	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n")
}

// leavesSeparator reports whether removing text[start:end] leaves a comma or colon without its
// other side, as in "A() : , b()". "clang-tidy --fix" cleans that up after it made all fixes.
func (s *source) leavesSeparator(start, end int, text string) bool {
	const space = " \t\r\n"

	if start == end || strings.TrimSpace(text) != "" {
		return false
	}

	before := bytes.TrimRight(s.text[:start], space)
	after := bytes.TrimLeft(s.text[end:], space)

	if len(before) == 0 || len(after) == 0 {
		return false
	}

	switch before[len(before)-1] {
	case ',':
		return bytes.IndexByte([]byte(",){"), after[0]) >= 0
	case ':':
		return bytes.IndexByte([]byte(",{="), after[0]) >= 0
	case '(':
		return after[0] == ','
	default:
		return false
	}
}
