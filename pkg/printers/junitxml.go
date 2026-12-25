package printers

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/result"
)

type junitDoc struct {
	XMLName xml.Name         `xml:"testsuites"`
	Suites  []*junitSuiteXML `xml:"testsuite"`
}

type junitSuiteXML struct {
	Name     string         `xml:"name,attr"`
	Tests    int            `xml:"tests,attr"`
	Errors   int            `xml:"errors,attr"`
	Failures int            `xml:"failures,attr"`
	Cases    []junitCaseXML `xml:"testcase"`
}

type junitCaseXML struct {
	Name      string          `xml:"name,attr"`
	ClassName string          `xml:"classname,attr"`
	File      string          `xml:"file,attr,omitempty"`
	Line      int             `xml:"line,attr,omitempty"`
	Failure   junitFailureXML `xml:"failure"`
}

type junitFailureXML struct {
	Message string `xml:"message,attr"`
	Type    string `xml:"type,attr"`
	Content string `xml:",cdata"`
}

// PrintJUnitXML writes issues as a JUnit XML report: a test suite per file, a failed test per issue.
// extended adds the file and line attributes to tests; not every reader accepts them.
//
// Without issues the document has no suites. GitLab accepts that;
// Jenkins needs "allowEmptyResults: true" in its junit step.
func PrintJUnitXML(w io.Writer, issues []result.Issue, extended bool) error {
	var doc junitDoc

	suites := map[string]*junitSuiteXML{}
	seen := map[[2]string]int{}

	for _, i := range issues {
		file := checkstylePath(i.Pos.Filename)

		suite, ok := suites[file]
		if !ok {
			suite = &junitSuiteXML{Name: file}
			suites[file] = suite
			doc.Suites = append(doc.Suites, suite)
		}

		suite.Tests++
		suite.Failures++

		linter, text, pos := checkstyleText(i.FromLinter), checkstyleText(i.TextWithRules()), junitPosition(file, i.Pos)
		severity := cmp.Or(checkstyleText(i.Severity), checkstyleError)

		tc := junitCaseXML{
			Name:      linter,
			ClassName: pos,
			Failure: junitFailureXML{
				Message: pos + ": " + text,
				Type:    severity,
				Content: junitContent(fmt.Sprintf("%s: %s\nCategory: %s\nFile: %s\nLine: %d",
					severity, text, linter, file, i.Pos.Line)),
			},
		}

		// GitLab drops a test with the name and class of an earlier one.
		key := [2]string{linter, pos}
		if seen[key]++; seen[key] > 1 {
			tc.Name = fmt.Sprintf("%s (%d)", linter, seen[key])
		}

		if extended {
			tc.File = file
			tc.Line = i.Pos.Line
		}

		suite.Cases = append(suite.Cases, tc)
	}

	slices.SortFunc(doc.Suites, func(a, b *junitSuiteXML) int { return cmp.Compare(a.Name, b.Name) })

	return checkstyleWriteXML(w, doc)
}

// junitPosition returns "file:line:column" without the unknown parts.
func junitPosition(file string, pos result.Position) string {
	switch {
	case pos.Line <= 0:
		return file
	case pos.Column <= 0:
		return fmt.Sprintf("%s:%d", file, pos.Line)
	default:
		return fmt.Sprintf("%s:%d:%d", file, pos.Line, pos.Column)
	}
}

// junitContent makes line endings "\n", which is how XML parsers read all of them in CDATA.
func junitContent(s string) string {
	return strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(s)
}
