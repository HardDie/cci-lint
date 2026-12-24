// Package analysistest tests native linters on source files with expectations, like the package
// of the same name for go/analysis (see ADR 009).
//
// A comment expects issues on its line, one per string, each a regexp for the text:
//
//	int f(int a); // want "first" "second"
//	int g(int a); /* want `with "quotes"` */
//
// "want:-1" or "want:+2" moves the line, for issues where no comment can stand.
package analysistest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
)

// Run checks the named files of dir, or all of its C and C++ files, against their want comments.
// It returns the issues for tests of columns and the like; file names are relative to dir.
func Run(t *testing.T, dir string, a *ccanalysis.Analyzer, names ...string) []result.Issue {
	t.Helper()

	if len(names) == 0 {
		entries, err := os.ReadDir(dir)
		require.NoError(t, err)

		for _, e := range entries {
			if _, ok := ccsyntax.LanguageForPath(e.Name()); ok && !e.IsDir() {
				names = append(names, e.Name())
			}
		}

		require.NotEmpty(t, names, "no C or C++ files in %s", dir)
	}

	abs, err := filepath.Abs(dir)
	require.NoError(t, err)

	var all []result.Issue

	for _, name := range names {
		path := filepath.Join(abs, name)

		issues, err := ccanalysis.NewLinter(a).Run(t.Context(), &linter.Context{Files: []string{path}, BaseDir: abs})
		require.NoError(t, err)

		src, err := os.ReadFile(path)
		require.NoError(t, err)

		for _, problem := range compare(name, src, issues) {
			t.Error(problem)
		}

		for _, issue := range issues {
			issue.Pos.Filename = name
			all = append(all, issue)
		}
	}

	return all
}

type expectation struct {
	line int
	re   *regexp.Regexp
	met  bool
}

// compare returns what differs between the issues and the comments in src.
func compare(name string, src []byte, issues []result.Issue) []string {
	wants, problems := expectations(name, src)

	for _, issue := range issues {
		i := slices.IndexFunc(wants, func(w *expectation) bool {
			return !w.met && w.line == issue.Pos.Line && w.re.MatchString(issue.Text)
		})
		if i < 0 {
			problems = append(problems, fmt.Sprintf("%s:%d:%d: unexpected issue: %s", name, issue.Pos.Line, issue.Pos.Column, issue.Text))
			continue
		}

		wants[i].met = true
	}

	for _, w := range wants {
		if !w.met {
			problems = append(problems, fmt.Sprintf("%s:%d: no issue matching %q", name, w.line, w.re))
		}
	}

	return problems
}

var (
	want    = regexp.MustCompile(`\bwant(:[+-]\d+)?((?:\s+(?:"(?:[^"\\]|\\.)*"|` + "`[^`]*`" + `))+)`)
	literal = regexp.MustCompile(`"(?:[^"\\]|\\.)*"|` + "`[^`]*`")
)

func expectations(name string, src []byte) (wants []*expectation, problems []string) {
	lang, ok := ccsyntax.LanguageForPath(name)
	if !ok {
		lang = ccsyntax.C
	}

	for _, tok := range ccsyntax.Lex(lang, src) {
		if !tok.IsComment() {
			continue
		}

		text := tok.Text(src)

		for _, m := range want.FindAllStringSubmatchIndex(text, -1) {
			line := tok.Pos.Line + strings.Count(text[:m[0]], "\n")

			if m[2] >= 0 {
				offset, _ := strconv.Atoi(text[m[2]+1 : m[3]])
				line += offset
			}

			for _, lit := range literal.FindAllString(text[m[4]:m[5]], -1) {
				pattern, err := strconv.Unquote(lit)
				if err != nil {
					problems = append(problems, fmt.Sprintf("%s:%d: bad string %s: %v", name, line, lit, err))
					continue
				}

				re, err := regexp.Compile(pattern)
				if err != nil {
					problems = append(problems, fmt.Sprintf("%s:%d: %v", name, line, err))
					continue
				}

				wants = append(wants, &expectation{line: line, re: re})
			}
		}
	}

	return wants, problems
}
