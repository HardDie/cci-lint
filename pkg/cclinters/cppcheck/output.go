package cppcheck

import (
	"bytes"
	"encoding/xml"
	"errors"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

const severityInformation = "information"

// noise are messages about the cppcheck run itself. They come with the groups "information" and
// "missingInclude". The directories of the compiler are not passed, so all system headers are missing.
//
// varFuncNullUB is about NULL being an int, which it is on no platform that cci-lint supports.
var noise = map[string]bool{
	"varFuncNullUB":        true,
	"checkersReport":       true,
	"missingIncludeSystem": true,
	"unmatchedSuppression": true,
}

// critical are the errors after which cppcheck gives up on a file.
//
// They are reported as cppcheck, not as typecheck: cppcheck is not a compiler, and stops at valid
// code too, such as an unknown macro. Really broken code is found by linters with a compiler.
var critical = map[string]bool{
	"cppcheckError":              true,
	"cppcheckLimit":              true,
	"includeNestedTooDeeply":     true,
	"instantiationError":         true,
	"internalAstError":           true,
	"internalError":              true,
	"missingIncludeExplicit":     true,
	"preprocessorErrorDirective": true,
	"syntaxError":                true,
	unhandledChar:                true,
	"unknownMacro":               true,
}

// finding is one <error> of the XML output, version 2.
type finding struct {
	ID       string `xml:"id,attr"`
	Severity string `xml:"severity,attr"`
	Msg      string `xml:"msg,attr"`
	Verbose  string `xml:"verbose,attr"`
	// Locations start with the main one.
	Locations []struct {
		File   string `xml:"file,attr"`
		Line   int    `xml:"line,attr"`
		Column int    `xml:"column,attr"`
	} `xml:"location"`
}

// parse reads the XML that cppcheck writes to stderr.
func parse(out []byte) ([]finding, error) {
	start := bytes.Index(out, []byte("<?xml"))
	if start < 0 {
		return nil, errors.New("there is no XML")
	}

	// Messages are escaped, but file names may be in any encoding.
	out = bytes.ToValidUTF8(out[start:], []byte("?"))

	var res struct {
		XMLName xml.Name  `xml:"results"`
		Errors  []finding `xml:"errors>error"`
	}

	if err := xml.Unmarshal(out, &res); err != nil {
		return nil, err
	}

	return res.Errors, nil
}

// isInternal reports whether the message is for the developers of cppcheck.
func (f *finding) isInternal() bool {
	return f.Severity == "debug" || f.Severity == "internal" || f.Severity == "none"
}

// configuration is a list of all macros, which can be very long.
var configuration = regexp.MustCompile(`(?s) Configuration: '.*'\.$`)

func (f *finding) text() string {
	msg := configuration.ReplaceAllString(f.Msg, "")
	return strings.TrimSpace(msg) + " (" + f.ID + ")"
}

// issue needs at least one location.
func (f *finding) issue() result.Issue {
	loc := f.Locations[0]

	file := filepath.FromSlash(loc.File)
	// Files below the working directory come out relative.
	if abs, err := filepath.Abs(file); err == nil {
		file = abs
	}

	severity := toolrun.SeverityWarning
	if f.Severity == severityError {
		severity = toolrun.SeverityError
	}

	return result.Issue{
		FromLinter: linterName,
		Text:       f.text(),
		Severity:   severity,
		Pos:        result.Position{Filename: file, Line: loc.Line, Column: loc.Column},
	}
}
