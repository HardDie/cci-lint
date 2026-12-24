package toolrun

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Severities of a Diagnostic. "fatal error" is reported as SeverityError.
const (
	SeverityError   = "error"
	SeverityWarning = "warning"
	SeverityNote    = "note"
	SeverityRemark  = "remark"
)

// Diagnostic is one message in the text form that clang, gcc and clang-tidy share.
type Diagnostic struct {
	// File is absolute and clean.
	File string
	Line int
	// Column is 0 if the tool gave none.
	Column   int
	Severity string
	// Message has no trailing "[flag]".
	Message string
	// Flag is the text in the brackets, such as "-Wunused-variable" or "bugprone-foo,cert-bar".
	Flag string
}

// The flag needs a dash: "[3]" at the end of a message is a part of it.
var diagnostic = regexp.MustCompile(
	`^(.+?):(\d+):(?:(\d+):)? (fatal error|error|warning|note|remark): (.*?)(?: \[([A-Za-z-][^\]\s]*-[^\]\s]*|-W[^\]\s]*)\])?$`)

// ParseDiagnostics finds the diagnostics in the output of a tool that ran in dir.
// Code snippets, "In file included from" and messages without a position are skipped.
func ParseDiagnostics(out []byte, dir string) []Diagnostic {
	var res []Diagnostic

	for line := range strings.Lines(string(out)) {
		m := diagnostic.FindStringSubmatch(strings.TrimRight(line, "\r\n"))
		if m == nil {
			continue
		}

		d := Diagnostic{File: filepath.FromSlash(m[1]), Severity: m[4], Message: m[5], Flag: m[6]}
		d.Line, _ = strconv.Atoi(m[2])
		d.Column, _ = strconv.Atoi(m[3])

		if d.Severity == "fatal error" {
			d.Severity = SeverityError
		}

		if !filepath.IsAbs(d.File) {
			d.File = filepath.Join(dir, d.File)
		}

		d.File = filepath.Clean(d.File)
		res = append(res, d)
	}

	return res
}
