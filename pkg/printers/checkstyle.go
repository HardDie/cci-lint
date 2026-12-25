package printers

import (
	"cmp"
	"encoding/xml"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/HardDie/cci-lint/pkg/result"
)

// Severities of the Checkstyle format: https://checkstyle.org/property_types.html#SeverityLevel
const (
	checkstyleIgnore  = "ignore"
	checkstyleInfo    = "info"
	checkstyleWarning = "warning"
	checkstyleError   = "error"
)

type checkstyleDoc struct {
	XMLName xml.Name             `xml:"checkstyle"`
	Version string               `xml:"version,attr"`
	Files   []*checkstyleFileXML `xml:"file"`
}

type checkstyleFileXML struct {
	Name   string               `xml:"name,attr"`
	Errors []checkstyleErrorXML `xml:"error"`
}

type checkstyleErrorXML struct {
	Column   int    `xml:"column,attr,omitempty"`
	Line     int    `xml:"line,attr"`
	Message  string `xml:"message,attr"`
	Severity string `xml:"severity,attr"`
	Source   string `xml:"source,attr"`
}

// PrintCheckstyle writes issues as a Checkstyle XML report, grouped by file.
// Files are sorted by name; issues of a file keep their order.
func PrintCheckstyle(w io.Writer, issues []result.Issue) error {
	doc := checkstyleDoc{Version: "5.0"}
	files := map[string]*checkstyleFileXML{}

	for _, i := range issues {
		name := checkstylePath(i.Pos.Filename)

		file, ok := files[name]
		if !ok {
			file = &checkstyleFileXML{Name: name}
			files[name] = file
			doc.Files = append(doc.Files, file)
		}

		file.Errors = append(file.Errors, checkstyleErrorXML{
			Column:   i.Pos.Column,
			Line:     i.Pos.Line,
			Message:  checkstyleText(i.TextWithRules()),
			Severity: checkstyleSeverity(i.Severity),
			Source:   checkstyleText(i.FromLinter),
		})
	}

	slices.SortFunc(doc.Files, func(a, b *checkstyleFileXML) int { return cmp.Compare(a.Name, b.Name) })

	return checkstyleWriteXML(w, doc)
}

// checkstyleSeverity maps the severity names of tools and other formats to those of Checkstyle.
// Unknown names become "error", as in golangci-lint.
func checkstyleSeverity(severity string) string {
	switch strings.ToLower(strings.TrimSpace(severity)) {
	case checkstyleIgnore, "none", "off":
		return checkstyleIgnore
	case checkstyleInfo, "information", "note", "remark", "hint", "style", "minor", "low":
		return checkstyleInfo
	case checkstyleWarning, "warn", "weak warning", "performance", "portability", "medium":
		return checkstyleWarning
	default:
		return checkstyleError
	}
}

// checkstyleWriteXML writes doc as an indented XML document that ends with a newline.
func checkstyleWriteXML(w io.Writer, doc any) error {
	data, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}

	_, err = io.WriteString(w, xml.Header+string(data)+"\n")

	return err
}

// checkstylePath returns a file name with forward slashes that is safe for XML.
func checkstylePath(name string) string {
	return checkstyleText(filepath.ToSlash(name))
}

// checkstyleText replaces what XML 1.0 can't hold, even escaped: most control characters and invalid UTF-8.
// encoding/xml does so for attributes, but not for CDATA.
func checkstyleText(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t', r == '\n', r == '\r':
			return r
		case r < ' ', r == '\uFFFE', r == '\uFFFF':
			return utf8.RuneError
		}

		return r
	}, s)
}
