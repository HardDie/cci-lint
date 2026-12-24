package includecleaner

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

const unknownArgument = "unknown argument"

var (
	// The header has its brackets or quotes.
	unusedLine  = regexp.MustCompile(`^- (<.+>|".+") @Line:(\d+)$`)
	missingLine = regexp.MustCompile(`^\+ (<.+>|".+")$`)
	// flagError has no position: it is about the command line, not the code.
	flagError = regexp.MustCompile(`^error: (.+)$`)
)

type include struct {
	header string
	line   int
}

// report is the output of one process. A file with several entries has one list after the other.
type report struct {
	unused  []include
	missing []string
	// compileErrors are the errors in the code.
	compileErrors []result.Issue
	// flagErrors are messages about compiler flags. The tool goes on after most of them.
	flagErrors []string
}

// parse reads the output of a process whose entries went through prepare.
// The compile errors are usable with an error too.
func parse(out *toolrun.Output) (report, error) {
	var r report

	for line := range strings.Lines(string(out.Stdout)) {
		line = strings.TrimSpace(line)

		if m := unusedLine.FindStringSubmatch(line); m != nil {
			n, _ := strconv.Atoi(m[2])
			r.unused = append(r.unused, include{header: m[1], line: n})
		} else if m := missingLine.FindStringSubmatch(line); m != nil {
			r.missing = append(r.missing, m[1])
		}
	}

	// Paths are absolute already, and "<built-in>" stays as it is.
	for _, d := range toolrun.ParseDiagnostics(out.Stderr, "") {
		if d.Severity != toolrun.SeverityError {
			continue
		}

		text := d.Message
		if d.Flag != "" {
			text += " (" + d.Flag + ")"
		}

		r.compileErrors = append(r.compileErrors, result.Issue{
			FromLinter: linter.Typecheck, Text: text, Severity: toolrun.SeverityError,
			Pos: result.Position{Filename: d.File, Line: d.Line, Column: d.Column},
		})
	}

	for line := range strings.Lines(string(out.Stderr)) {
		if m := flagError.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			r.flagErrors = append(r.flagErrors, shorten(m[1]))
		}
	}

	if out.ExitCode == 0 || len(r.compileErrors) > 0 {
		return r, nil
	}

	// Without the name of the file, which the full output has: joinErrors compares the texts.
	var fatal []string

	for _, msg := range r.flagErrors {
		if !strings.HasPrefix(msg, unknownArgument) {
			fatal = append(fatal, msg)
		}
	}

	if len(fatal) > 0 {
		return r, fmt.Errorf("%s failed: %s", toolName, strings.Join(fatal, "; "))
	}

	return r, out.Failure(toolName)
}

// shorten cuts messages that quote a whole compiler call.
func shorten(msg string) string {
	const maxLen = 200

	if len(msg) <= maxLen {
		return msg
	}

	return strings.ToValidUTF8(msg[:maxLen], "") + "..."
}
