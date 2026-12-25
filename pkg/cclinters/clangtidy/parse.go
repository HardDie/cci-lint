package clangtidy

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

const (
	warningsAsErrors = "-warnings-as-errors"
	unknownArgument  = "unknown argument"
)

var (
	// driverError is an error without a position: it is about the command line, not the code.
	driverError = regexp.MustCompile(`(?m)^error: (.*?) \[clang-diagnostic-[^\]]*\]\r?$`)
	// harmless matches the driver errors after which clang-tidy still checks the file.
	harmless = regexp.MustCompile(
		`^(` + unknownArgument + `|unsupported (argument|option)|invalid (argument|value)|unable to load plugin)`)
	// configWarning is about an option of a check. It has no position, and the default is used.
	configWarning = regexp.MustCompile(`(?m)^warning: (.*?) \[clang-tidy-config\]\r?$`)
	// tooManyErrors ends a list of errors in the code.
	tooManyErrors = regexp.MustCompile(`^too many errors`)
	// badConfig is on stderr; the exit code is 0 if there are checks on the command line.
	badConfig = regexp.MustCompile(`(?m)^(Error parsing |Error: invalid configuration)`)
	// configError is the message that comes before it.
	configError = regexp.MustCompile(`(?m)^.*: error: .*$`)
)

// report is what one clang-tidy process found.
type report struct {
	issues []result.Issue
	// ignoredFlags are messages about flags that clang-tidy could not use.
	ignoredFlags []string
	// configWarnings are messages about bad values of options.
	configWarnings []string
}

// parse reads the output of a run whose paths are relative to dir.
// The report is usable with an error too.
func parse(out *toolrun.Output, dir string) (report, error) {
	var (
		r        report
		hasError bool
	)

	// The issues would come from the wrong checks.
	if m := badConfig.Find(out.Stderr); m != nil {
		text := configError.Find(out.Stderr)
		if text == nil {
			return r, out.Failure(toolName)
		}

		return r, fmt.Errorf("bad clang-tidy config: %s", strings.TrimSpace(string(text)))
	}

	for _, d := range toolrun.ParseDiagnostics(out.Stdout, dir) {
		if d.Severity == toolrun.SeverityError {
			hasError = true
		}

		if issue, ok := toIssue(&d); ok {
			r.issues = append(r.issues, issue)
		}
	}

	for _, m := range configWarning.FindAllSubmatch(out.Stdout, -1) {
		r.configWarnings = append(r.configWarnings, string(m[1]))
	}

	var fatal []string

	for _, m := range driverError.FindAllSubmatch(out.Stdout, -1) {
		msg := string(m[1])

		switch {
		case harmless.MatchString(msg):
			r.ignoredFlags = append(r.ignoredFlags, msg)
		case !tooManyErrors.MatchString(msg):
			fatal = append(fatal, msg)
		}
	}

	switch {
	case len(fatal) > 0:
		return r, errors.New("clang-tidy can't check the file: " + strings.Join(fatal, "; "))
	case out.ExitCode != 0 && !hasError && len(r.ignoredFlags) == 0:
		return r, out.Failure(toolName)
	default:
		return r, nil
	}
}

func toIssue(d *toolrun.Diagnostic) (result.Issue, bool) {
	if d.Severity != toolrun.SeverityError && d.Severity != toolrun.SeverityWarning {
		return result.Issue{}, false
	}

	checks, raised := strings.CutSuffix(d.Flag, warningsAsErrors)
	checks = strings.TrimSuffix(checks, ",")

	issue := result.Issue{
		FromLinter: linterName,
		Severity:   toolrun.SeverityWarning,
		Pos:        result.Position{Filename: d.File, Line: d.Line, Column: d.Column},
	}

	name, fromCompiler := strings.CutPrefix(checks, diagnosticPrefix)
	if d.Severity == toolrun.SeverityError && !raised && (fromCompiler || checks == "") {
		issue.FromLinter = linter.Typecheck
		issue.Severity = toolrun.SeverityError
		checks = "" // "error" says nothing

		if fromCompiler && name != "error" {
			checks = "-W" + name // as compilers print it
		}
	}

	issue.Text = d.Message
	if checks != "" {
		issue.Text += " (" + checks + ")"
	}

	return issue, true
}
