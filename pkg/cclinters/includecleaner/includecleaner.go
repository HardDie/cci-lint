// Package includecleaner reports unused and missing includes with clang-include-cleaner.
package includecleaner

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

const (
	linterName = "include-cleaner"
	toolName   = "clang-include-cleaner"
	unusedText = "unused include "
)

// Linter is the include-cleaner linter.
type Linter struct {
	unused, missing bool
	ignoreHeaders   []string
}

// New returns the linter for the given settings.
func New(settings *config.IncludeCleanerSettings) *Linter {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.IncludeCleaner
	}

	return &Linter{unused: settings.Unused, missing: settings.Missing, ignoreHeaders: settings.IgnoreHeaders}
}

func (*Linter) Name() string { return linterName }

func (*Linter) Desc() string { return "Finds unused and missing includes with clang-include-cleaner." }

// job is one process and what came out of it.
type job struct {
	file string
	// entries are the compiler calls of the file; the tool goes through all of them.
	entries []compdb.Entry

	report report
	err    error
}

func (l *Linter) Run(ctx context.Context, lc *linter.Context) ([]result.Issue, error) {
	if !l.unused && !l.missing {
		return nil, nil
	}

	// The tool splits the list at every comma, and its regexes have no way to escape one.
	for _, re := range l.ignoreHeaders {
		if strings.Contains(re, ",") {
			return nil, fmt.Errorf("linters.settings.%s.ignore-headers: %q must not have a comma; "+
				"write several regexes instead", linterName, re)
		}
	}

	jobs, entries := plan(ctx, lc)
	if len(jobs) == 0 {
		return nil, nil
	}

	dir, remove, err := toolrun.TempDatabase(entries)
	if err != nil {
		return nil, err
	}
	defer remove()

	env := toolrun.ClangEnv()

	cost := func(j *job) int64 { return lc.Cache.Cost(&j.entries[0]) }

	issues, err := toolrun.ForEachBy(ctx, lc.Pool, jobs, cost, func(ctx context.Context, j *job) ([]result.Issue, error) {
		out, err := lc.RunTool(ctx, toolName, &toolrun.Call{
			Cmd:     toolrun.Cmd{Args: l.args(dir, j.file), Env: env},
			Entries: j.entries, Temp: []string{dir},
			Usable: func(out *toolrun.Output) bool {
				_, err := parse(out)
				return err == nil
			},
		})
		if err != nil {
			j.err = err
			return nil, nil // joined below
		}

		j.report, j.err = parse(out)

		res := l.issues(j)
		if lc.Fix {
			l.addFixes(j, res)
		}

		return res, nil
	})

	compileErrors := map[string][]result.Issue{}
	for _, j := range jobs {
		for _, e := range j.report.compileErrors {
			e.Pos.Filename = unresolve(e.Pos.Filename, lc.BaseDir)
			compileErrors[j.file] = append(compileErrors[j.file], e)
		}
	}

	issues = lc.Reportable(append(issues, lc.HiddenErrors(compileErrors)...))

	if err != nil {
		return issues, err
	}

	logIgnoredFlags(lc, jobs)

	return issues, joinErrors(jobs)
}

func (l *Linter) args(dir, file string) []string {
	args := []string{"-p", dir, "--print=changes"}

	// There is no --disable-insert for the opposite case: the missing headers tell
	// whether the unused ones can be trusted, see issues.
	if !l.unused {
		args = append(args, "--disable-remove")
	}

	if len(l.ignoreHeaders) > 0 {
		args = append(args, "--ignore-headers="+strings.Join(l.ignoreHeaders, ","))
	}

	return append(args, file)
}

// plan returns a job for each main file and the compilation database for all of them.
func plan(ctx context.Context, lc *linter.Context) ([]*job, []compdb.Entry) {
	var (
		jobs    []*job
		entries []compdb.Entry
	)

	for _, file := range lc.MainFiles() {
		var own []compdb.Entry

		for _, e := range lc.Flags.ForFile(file).Entries {
			e = prepare(&e, file)
			e = lc.Cross.ForClang(ctx, &e)

			// Builds that differ only in the output file, such as static and shared libraries.
			if !slices.ContainsFunc(own, func(o compdb.Entry) bool {
				return o.Directory == e.Directory && slices.Equal(o.Arguments, e.Arguments)
			}) {
				own = append(own, e)
			}
		}

		jobs = append(jobs, &job{file: file, entries: own})
		entries = append(entries, own...)
	}

	return jobs, entries
}

// prepare returns the entry for the tool, with errors in the form that toolrun parses.
func prepare(e *compdb.Entry, file string) compdb.Entry {
	res := e.ForCheck()
	res = res.WithoutPrecompiled()
	res.File = file // the name that the tool is called with

	args, tail := res.Arguments, []string(nil)
	if i := slices.Index(args, "--"); i >= 0 {
		args, tail = args[:i], args[i:]
	}

	prefix := ""
	if e.IsCL() {
		prefix = "/clang:"
	}

	args = firstArch(args)
	// Entries of one file may have different directories, and the output does not tell which entry it is.
	for _, f := range []string{"-fdiagnostics-absolute-paths", "-fdiagnostics-format=clang", "-fno-color-diagnostics"} {
		args = append(args, prefix+f)
	}

	res.Arguments = slices.Concat(args, tail)

	return res
}

// unresolve returns path as a path in base if it is there after resolving the links in base:
// -fdiagnostics-absolute-paths prints resolved paths.
func unresolve(path, base string) string {
	realBase, err := filepath.EvalSymlinks(base)
	if err != nil {
		return path
	}

	if rel, err := filepath.Rel(realBase, path); err == nil && filepath.IsLocal(rel) {
		return filepath.Join(base, rel)
	}

	return path
}

// firstArch drops all -arch but the first: the tool refuses calls that compile for several.
func firstArch(args []string) []string {
	var (
		res  []string
		seen bool
	)

	for i := 0; i < len(args); i++ {
		if args[i] == "-arch" && i+1 < len(args) {
			i++

			if !seen {
				res = append(res, "-arch", args[i])
			}

			seen = true

			continue
		}

		res = append(res, args[i])
	}

	return res
}

// issues turns the report of a job into issues.
func (l *Linter) issues(j *job) []result.Issue {
	// The tool skips an entry that does not compile, so the others are not the whole picture.
	if len(j.report.compileErrors) > 0 || j.err != nil {
		return j.report.compileErrors
	}

	var (
		res      []result.Issue
		internal = slices.ContainsFunc(j.report.missing, isInternal)
		count    = map[include]int{}
	)

	for _, inc := range j.report.unused {
		count[inc]++

		switch {
		case !l.unused:
		// With several entries an include is unused only if none of them needs it.
		case count[inc] != len(j.entries):
		// The file uses something that a system header takes from an internal one. The tool then
		// calls the system header unused: <pthread.h> for pthread_mutex_t on macOS. It does not say
		// which header that is, so no system header is reported for this file.
		case internal && strings.HasPrefix(inc.header, "<"):
		default:
			res = append(res, issue(j.file, inc.line, unusedText+inc.header))
		}
	}

	if !l.missing {
		return res
	}

	for _, header := range j.report.missing {
		if !isInternal(header) {
			// The tool gives no line. The first one always exists and does not move with other includes.
			res = append(res, issue(j.file, 1, "missing include "+header))
		}
	}

	return res
}

func issue(file string, line int, text string) result.Issue {
	return result.Issue{
		FromLinter: linterName, Text: text, Severity: toolrun.SeverityWarning,
		Pos: result.Position{Filename: file, Line: line},
	}
}

// aliases are headers that the C library has only as the other half of a portable one:
// <errno.h>, <limits.h> for syslimits, <sys/ioctl.h> for ttycom.
var aliases = []string{
	"sys/dirent.h", "sys/errno.h", "sys/fcntl.h", "sys/poll.h", "sys/signal.h",
	"sys/syslimits.h", "sys/termios.h", "sys/ttycom.h", "sys/unistd.h",
}

// isInternal reports whether header, with its brackets, is a part of the C or C++ library that
// programs must not include: <sys/_types/_mode_t.h> of macOS, <bits/types/sigset_t.h> of glibc,
// <corecrt_io.h> of Windows. The tool knows public names only for what is in the standards.
func isInternal(header string) bool {
	name, ok := strings.CutPrefix(header, "<")
	if !ok {
		return false // a header of the project
	}

	name = strings.TrimSuffix(name, ">")

	for _, prefix := range []string{"bits/", "asm-generic/", "corecrt", "vcruntime"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}

	return strings.HasPrefix(name, "_") || strings.Contains(name, "/_") || slices.Contains(aliases, name)
}

// logIgnoredFlags reports flags of the build that the tool goes on without, once per run.
func logIgnoredFlags(lc *linter.Context, jobs []*job) {
	var msgs []string

	for _, j := range jobs {
		if j.err == nil {
			msgs = append(msgs, j.report.flagErrors...)
		}
	}

	slices.Sort(msgs)

	for _, msg := range slices.Compact(msgs) {
		// Usual for the optimization flags of gcc. The others, such as a wrong -std, change the result.
		if strings.HasPrefix(msg, unknownArgument) {
			lc.Log.Infof("%s ignores a compiler flag: %s", toolName, msg)
		} else {
			lc.Log.Warnf("%s ignores a compiler flag: %s", toolName, msg)
		}
	}
}

// joinErrors returns the errors of all jobs. The same one for many files, such as a CPU that the
// tool does not know, is there once.
func joinErrors(jobs []*job) error {
	var (
		order []*job
		count = map[string]int{}
		errs  []error
	)

	for _, j := range jobs {
		if j.err == nil {
			continue
		}

		if count[j.err.Error()] == 0 {
			order = append(order, j)
		}

		count[j.err.Error()]++
	}

	for _, j := range order {
		more := ""
		if n := count[j.err.Error()] - 1; n > 0 {
			more = fmt.Sprintf(" (and %d more)", n)
		}

		errs = append(errs, fmt.Errorf("can't check %s%s: %w", j.file, more, j.err))
	}

	return errors.Join(errs...)
}
