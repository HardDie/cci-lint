// Package cppcheck runs cppcheck, a static analyzer with its own C and C++ parser.
//
// Each compiler call of a file is one cppcheck process with explicit arguments. The import of a
// compilation database ("--project") is not used for this: it refuses headers and ignores -x and
// -iquote. Only unusedFunction uses it, since that check needs all files, each with
// its own flags, in one process.
package cppcheck

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccflags"
	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/fsutils"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

const (
	linterName     = "cppcheck"
	unusedFunction = "unusedFunction" // both the group and the id
)

// maxArgs is the length of a command line from which include directories go to a file.
// Windows allows 32767 characters.
const maxArgs = 24000

// Linter is the cppcheck linter.
type Linter struct {
	enable       []string // without unusedFunction
	unused       bool
	inconclusive bool
	suppress     []string
}

// New returns the linter for the given settings.
func New(settings *config.CppcheckSettings) *Linter {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.Cppcheck
	}

	l := &Linter{inconclusive: settings.Inconclusive}

	for _, group := range settings.Enable {
		if group == unusedFunction {
			l.unused = true
		} else {
			l.enable = append(l.enable, group)
		}
	}

	for _, id := range settings.Suppress {
		if !slices.Contains(l.suppress, id) { // cppcheck fails on a repeated one
			l.suppress = append(l.suppress, id)
		}
	}

	return l
}

func (*Linter) Name() string { return linterName }

func (*Linter) Desc() string {
	return "Finds bugs such as null dereferences, leaks and out of bounds access with cppcheck."
}

type job func(ctx context.Context) ([]result.Issue, error)

func (l *Linter) Run(ctx context.Context, lc *linter.Context) ([]result.Issue, error) {
	var (
		jobs  []job
		calls []call
		host  = target{os: runtime.GOOS, arch: runtime.GOARCH}
	)

	files := lc.MainFiles()
	for _, file := range files {
		flags := lc.Flags.ForFile(file)

		for _, e := range flags.Entries {
			c := newCall(e.ForCheck(), file, lc.Languages, host)
			calls = append(calls, c)

			// The fallback flags are a guess. Without a macro cppcheck tries the #if branches by
			// itself, which is better than one more guess. A real call has exactly one configuration.
			if flags.Origin == ccflags.FromFallback && len(c.defines) == 0 {
				c.predefined = nil
			}

			jobs = append(jobs, func(ctx context.Context) ([]result.Issue, error) { return l.checkFile(ctx, lc, c) })
		}
	}

	if l.unused && len(files) > 0 {
		if fsutils.IsHeader(files[0]) {
			lc.Log.Warnf("%s is skipped: there are only headers", unusedFunction)
		} else {
			// First, because it takes the longest.
			jobs = slices.Insert(jobs, 0, func(ctx context.Context) ([]result.Issue, error) { return l.checkUnused(ctx, lc, calls) })
		}
	}

	issues, err := toolrun.ForEach(ctx, lc.Pool, jobs, func(ctx context.Context, j job) ([]result.Issue, error) { return j(ctx) })

	return lc.Reportable(issues), err
}

// checkFile runs one compiler call through cppcheck.
func (l *Linter) checkFile(ctx context.Context, lc *linter.Context, c call) ([]result.Issue, error) {
	args := l.commonArgs(l.enable)
	if c.platform != "" {
		args = append(args, "--platform="+c.platform)
	}

	args = append(args, "--language="+c.language)
	args = append(args, c.flags("--std=", "--include=")...)

	dirs, remove, err := includeArgs(c.includeDirs, args)
	if err != nil {
		return nil, err
	}
	defer remove()

	findings, err := l.run(ctx, lc, slices.Concat(args, dirs, []string{c.file}))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", c.file, err)
	}

	var issues []result.Issue

	for _, f := range findings {
		if noise[f.ID] || f.isInternal() {
			lc.Log.Debugf("%s: %s", c.file, f.text())
			continue
		}

		if len(f.Locations) == 0 {
			if f.Severity == severityInformation {
				lc.Log.Debugf("%s: %s", c.file, f.text())
			} else {
				lc.Log.Warnf("%s: %s", c.file, f.text())
			}

			continue
		}

		issue := f.issue()
		// Such an error in a system header is not reported, but it ended the check of the file.
		if critical[f.ID] && len(lc.Reportable([]result.Issue{issue})) == 0 {
			lc.Log.Warnf("%s was not checked: %s:%d: %s", c.file, issue.Pos.Filename, issue.Pos.Line, issue.Text)
		}

		issues = append(issues, issue)
	}

	return issues, nil
}

// checkUnused looks for unused functions in all calls at once. Other findings come from checkFile.
func (l *Linter) checkUnused(ctx context.Context, lc *linter.Context, calls []call) ([]result.Issue, error) {
	entries := make([]compdb.Entry, 0, len(calls))
	for _, c := range calls {
		entries = append(entries, c.entry())
	}

	dir, remove, err := toolrun.TempDatabase(entries)
	if err != nil {
		return nil, err
	}
	defer remove()

	// The check needs only the names, so spend little on the values.
	args := append(l.commonArgs([]string{unusedFunction}),
		"--check-level=reduced", "--project="+filepath.Join(dir, compdb.FileName))

	findings, err := l.run(ctx, lc, args)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", unusedFunction, err)
	}

	var issues []result.Issue

	for _, f := range findings {
		if critical[f.ID] {
			// The calls in that file are not known, so any function may look unused.
			where := ""
			if len(f.Locations) > 0 {
				where = f.issue().Pos.Filename + ": "
			}

			lc.Log.Warnf("%s is skipped, cppcheck can't read all files: %s%s", unusedFunction, where, f.text())

			return nil, nil
		}

		if f.ID == unusedFunction && len(f.Locations) > 0 {
			issues = append(issues, f.issue())
		}
	}

	return issues, nil
}

func (l *Linter) commonArgs(enable []string) []string {
	args := []string{"--xml", "--quiet"}

	if len(enable) > 0 {
		args = append(args, "--enable="+strings.Join(enable, ","))
	}

	if l.inconclusive {
		args = append(args, "--inconclusive")
	}

	for _, id := range l.suppress {
		args = append(args, "--suppress="+id)
	}

	return args
}

func (*Linter) run(ctx context.Context, lc *linter.Context, args []string) ([]finding, error) {
	out, err := lc.Pool.Run(ctx, toolrun.Cmd{Path: lc.Tools[linterName].Path, Args: args})
	if err != nil {
		return nil, err
	}

	// Findings don't change the exit code.
	if out.ExitCode != 0 {
		return nil, out.Failure(linterName)
	}

	findings, err := parse(out.Stderr)
	if err != nil {
		return nil, fmt.Errorf("can't parse the output of cppcheck: %w", err)
	}

	return findings, nil
}

// includeArgs returns the arguments for dirs. If the command line gets too long, they go to
// a temp file; the caller must call remove at the end.
func includeArgs(dirs, others []string) (args []string, remove func(), err error) {
	size := 0
	for _, a := range others {
		size += len(a) + 3 // quotes and a space
	}

	for _, d := range dirs {
		args = append(args, "-I"+d)
		size += len(d) + 5
	}

	if size < maxArgs {
		return args, func() {}, nil
	}

	f, err := os.CreateTemp("", "cci-lint-includes-")
	if err != nil {
		return nil, nil, err
	}

	remove = func() { _ = os.Remove(f.Name()) }

	_, err = f.WriteString(strings.Join(dirs, "\n") + "\n")
	if err = errors.Join(err, f.Close()); err != nil {
		remove()
		return nil, nil, err
	}

	return []string{"--includes-file=" + f.Name()}, remove, nil
}
