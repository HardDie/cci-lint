// Package cppcheck runs cppcheck, a static analyzer with its own C and C++ parser.
//
// Each compiler call of a file is one cppcheck process with explicit arguments. The import of a
// compilation database ("--project") is not used for this: it refuses headers and ignores -x and
// -iquote. Only unusedFunction uses it, since that check needs all files, each with
// its own flags, in one process.
package cppcheck

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/HardDie/cci-lint/pkg/ccflags"
	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/fsutils"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

const (
	linterName     = "cppcheck"
	unusedFunction = "unusedFunction" // both the group and the id
	unhandledChar  = "unhandledChar"
)

// maxArgs is the length of a command line from which include directories go to a file.
// Windows allows 32767 characters.
const maxArgs = 24000

// Linter runs cppcheck: for the cppcheck linter, for linters that are some of its messages, or for both.
type Linter struct {
	// raw means that the cppcheck linter is enabled. The other fields up to named are its settings.
	raw          bool
	enable       []string // without unusedFunction
	unused       bool
	inconclusive bool
	suppress     []string
	misra        bool
	ruleTexts    string

	named []*NamedCheck
}

// New returns the linter for the given settings.
func New(settings *config.CppcheckSettings) *Linter {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.Cppcheck
	}

	l := &Linter{
		raw: true, inconclusive: settings.Inconclusive, misra: settings.Misra.Enable, ruleTexts: settings.Misra.RuleTexts,
	}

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

// Name returns the name of the linter, or "cppcheck" for several.
func (l *Linter) Name() string {
	if !l.raw && len(l.named) == 1 {
		return l.named[0].Name
	}

	return linterName
}

// Desc returns the description of the linter.
func (l *Linter) Desc() string {
	if !l.raw && len(l.named) == 1 {
		return l.named[0].Doc
	}

	return "Finds bugs such as null dereferences, leaks and out of bounds access with cppcheck."
}

// request is the check of one compiler call.
type request struct {
	call call
	// entry is the call as it was recorded, or nil for a guess.
	entry *compdb.Entry
	// check is the call, recorded or guessed, without output flags.
	check compdb.Entry
	stops *stopped
	tests *macroTests
	// misra is nil if the call is not checked against MISRA C:2012.
	misra *misra
	// summary is what the MISRA addon leaves for the rules about all files.
	summary []byte
	unknown *unknownNames
}

type job struct {
	// entry is nil for the check of all files, which takes the longest.
	entry *compdb.Entry
	run   func(ctx context.Context) ([]result.Issue, error)
}

func (l *Linter) Run(ctx context.Context, lc *linter.Context) ([]result.Issue, error) {
	var (
		jobs  []job
		calls []call
		seen  []compdb.Entry
		stops stopped
		tests macroTests
		// for MISRA
		misraCalls []*request
		skipped    skipped
		unknown    unknownNames
		host       = target{os: runtime.GOOS, arch: runtime.GOARCH}
	)

	l.logOverruled(lc.Log)

	files := lc.MainFiles()
	for _, file := range files {
		flags := lc.Flags.ForFile(file)

		for _, e := range flags.Entries {
			c := newCall(e.ForCheck(), file, lc.Languages, host)
			calls = append(calls, c)
			seen = append(seen, e.ForCheck())

			// The fallback flags are a guess. Without a macro cppcheck tries the #if branches by
			// itself, which is better than one more guess. A real call has exactly one configuration.
			if flags.Origin == ccflags.FromFallback && len(c.defines) == 0 {
				c.predefined = nil
			}

			r := &request{call: c, check: seen[len(seen)-1], stops: &stops, tests: &tests}
			if flags.Origin != ccflags.FromFallback {
				r.entry = &e
			}

			if l.misra && skipped.wants(&r.call) {
				misraCalls = append(misraCalls, r)
			}

			if l.checksFiles() {
				jobs = append(jobs, job{
					entry: &r.check, run: func(ctx context.Context) ([]result.Issue, error) { return l.checkFile(ctx, lc, r) },
				})
			}
		}
	}

	var rules *misra

	if len(misraCalls) > 0 {
		var err error
		if rules, err = l.newMisra(ctx, lc); err != nil {
			return nil, err
		}

		for _, r := range misraCalls {
			r.misra, r.unknown = rules, &unknown
		}
	}

	if l.checksUnused() && len(files) > 0 {
		if fsutils.IsHeader(files[0]) {
			lc.Log.Warnf("%s is skipped: there are only headers", unusedFunction)
		} else {
			jobs = append(jobs, job{
				run: func(ctx context.Context) ([]result.Issue, error) { return l.checkUnused(ctx, lc, calls, seen) },
			})
		}
	}

	cost := func(j job) int64 {
		if j.entry != nil {
			return lc.Cache.Cost(j.entry)
		}

		return math.MaxInt64
	}

	issues, err := toolrun.ForEachBy(ctx, lc.Pool, jobs, cost,
		func(ctx context.Context, j job) ([]result.Issue, error) { return j.run(ctx) })

	stops.warn(lc.Log, len(files))
	skipped.warn(lc)
	unknown.warn(lc.Log, len(misraCalls))

	if err == nil && len(misraCalls) > 0 {
		var more []result.Issue

		more, err = l.checkProject(lc, rules, misraCalls, &skipped)
		issues = append(issues, more...)
	}

	return lc.Reportable(issues), err
}

// stopped collects the errors that cost a part of the check. An error in a header is one issue,
// but it may end the check of every file.
type stopped struct {
	mu sync.Mutex
	// ended are the files whose check ended early.
	ended reasons
	// partial are the files that were checked without some of their headers.
	partial reasons
}

// reasons has the files per error. A file may have several errors and several compiler calls.
type reasons map[string]map[string]bool

func (r *reasons) add(file string, issue *result.Issue) {
	if *r == nil {
		*r = reasons{}
	}

	why := fmt.Sprintf("%s:%d: %s", issue.Pos.Filename, issue.Pos.Line, issue.Text)
	if (*r)[why] == nil {
		(*r)[why] = map[string]bool{}
	}

	(*r)[why][file] = true
}

// files returns the number of different files.
func (r reasons) files() int {
	all := map[string]bool{}
	for _, files := range r {
		maps.Copy(all, files)
	}

	return len(all)
}

func (r reasons) list(log logutils.Log) {
	const most = 3

	why := slices.SortedFunc(maps.Keys(r), func(a, b string) int {
		return cmp.Or(len(r[b])-len(r[a]), strings.Compare(a, b))
	})

	for _, text := range why[:min(most, len(why))] {
		log.Warnf("  %s (%d files)", text, len(r[text]))
	}
}

// add notes a critical error in the check of file.
func (s *stopped) add(file, id string, issue *result.Issue) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// cppcheck leaves out a whole header with such a character, and goes on.
	if id == unhandledChar && issue.Pos.Filename != file {
		s.partial.add(file, issue)
	} else {
		s.ended.add(file, issue)
	}
}

func (s *stopped) warn(log logutils.Log, all int) {
	if n := s.ended.files(); n > 0 {
		log.Warnf("cppcheck gave up on %d of %d files, so they are not fully checked; most often because of:", n, all)
		s.ended.list(log)
	}

	if n := s.partial.files(); n > 0 {
		log.Warnf("cppcheck checked %d of %d files without some of their headers, which it can't read; most often because of:",
			n, all)
		s.partial.list(log)
	}
}

// checkFile runs one compiler call through cppcheck.
func (l *Linter) checkFile(ctx context.Context, lc *linter.Context, r *request) ([]result.Issue, error) {
	c := &r.call

	args := l.commonArgs(l.groups())
	if c.platform != "" {
		args = append(args, "--platform="+c.platform)
	}

	args = append(args, "--language="+c.language)
	args = append(args, c.flags("--std=", "--include=")...)

	dirs, file, err := includeArgs(c.includeDirs, args)
	if err != nil {
		return nil, err
	}

	what := input{entries: []compdb.Entry{r.check}, file: c.file, misra: r.misra}

	if file != "" {
		defer func() { _ = os.Remove(file) }()

		what.temp, what.content = []string{file}, c.includeDirs
	}

	findings, err := l.run(ctx, lc, &what, slices.Concat(args, dirs, []string{c.file}))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", c.file, err)
	}

	if hasCritical(findings) {
		again, err := l.retry(ctx, lc, r, &what, findings, func(more []string) []string {
			return slices.Concat(args, more, dirs, []string{c.file})
		})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", c.file, err)
		}

		findings = again
	}

	r.summary = what.summary

	var issues []result.Issue

	for _, f := range findings {
		if f.ID == misraConfig {
			lc.Log.Debugf("%s: %s", c.file, f.text())
			r.unknown.add(c.file)

			continue
		}

		rule := f.misraRule()
		if projectRules[rule] {
			continue // see checkProject
		}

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

		switch {
		case rule != "":
			if r.misra.filter.wrong(lc, rule, issue.Pos) {
				continue
			}

			issue.Text, issue.Severity = r.misra.text(rule), toolrun.SeverityWarning
		case critical[f.ID]:
			// An issue in the file itself says it. Without the cppcheck linter there is no issue.
			if !l.raw || issue.Pos.Filename != c.file {
				r.stops.add(c.file, f.ID, &issue)
			}

			if !l.raw {
				continue
			}
		default:
			wanted := l.issue(&f)
			if wanted == nil {
				continue
			}

			issue = *wanted
		}

		issues = append(issues, issue)
	}

	return issues, nil
}

func hasCritical(findings []finding) bool {
	return slices.ContainsFunc(findings, func(f finding) bool { return critical[f.ID] })
}

func has(findings []finding, ids ...string) bool {
	return slices.ContainsFunc(findings, func(f finding) bool { return slices.Contains(ids, f.ID) })
}

// plainCode takes extensions out of the code: cppcheck can't read attributes in some places, such
// as before the type of a parameter, and can't evaluate the questions in an #if.
var plainCode = []string{
	"-D__attribute__(x)=", "-D__has_attribute(x)=0", "-D__has_builtin(x)=0", "-D__has_c_attribute(x)=0",
	"-D__has_cpp_attribute(x)=0", "-D__has_extension(x)=0", "-D__has_feature(x)=0", "-D__has_warning(x)=0",
}

// retry helps cppcheck over the usual reasons why it gives up on code that compiles. It returns
// the first findings if that does not work.
func (l *Linter) retry(
	ctx context.Context, lc *linter.Context, r *request, what *input, first []finding, args func(more []string) []string,
) ([]finding, error) {
	var (
		more               []string
		attributes, system bool
	)

	for last := first; ; {
		switch {
		case !attributes && has(last, "syntaxError", "unknownMacro"):
			// Not at once: cppcheck uses attributes to know, for example, functions that don't return.
			attributes = true
			more = append(more, plainCode...)
		case !system && r.entry != nil && has(last, "preprocessorErrorDirective"):
			system = true

			macros := r.tests.systemMacros(ctx, lc, r.entry, &r.call)
			if len(macros) == 0 {
				return first, nil
			}

			more = append(more, macros...)
		default:
			return first, nil
		}

		var err error
		if last, err = l.run(ctx, lc, what, args(more)); err != nil {
			return nil, err
		}

		if !hasCritical(last) {
			return last, nil
		}
	}
}

// checkUnused looks for unused functions in all calls at once. Other findings come from checkFile.
func (l *Linter) checkUnused(ctx context.Context, lc *linter.Context, calls []call, seen []compdb.Entry) ([]result.Issue, error) {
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

	what := input{entries: seen, temp: []string{dir}, all: true}
	for _, e := range entries {
		what.content = append(what.content, e.Directory, e.File, strings.Join(e.Arguments, "\x00"))
	}

	findings, err := l.run(ctx, lc, &what, args)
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

		if f.ID != unusedFunction || len(f.Locations) == 0 {
			continue
		}

		if issue := l.issue(&f); issue != nil {
			issues = append(issues, *issue)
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

	for _, id := range l.passedSuppressions() {
		args = append(args, "--suppress="+id)
	}

	return args
}

// input is what one process reads, for the cache.
type input struct {
	entries []compdb.Entry
	// content and temp are of temp files.
	content, temp []string
	// all means that it reads the whole project.
	all bool

	// misra adds the check of file against MISRA C:2012 if it is not nil, and sets summary.
	misra   *misra
	file    string
	summary []byte
}

func (*Linter) run(ctx context.Context, lc *linter.Context, what *input, args []string) ([]finding, error) {
	call := &toolrun.Call{
		Cmd: toolrun.Cmd{Args: args}, Entries: what.entries, Content: what.content, Temp: what.temp,
		Usable: func(out *toolrun.Output) bool {
			findings, err := parse(out.Stderr)
			return out.ExitCode == 0 && err == nil && addonFailure(findings) == nil
		},
	}

	if what.all {
		call.Timeout = toolrun.NoTimeout // the limit is meant for one file
	}

	if what.misra != nil {
		remove, err := what.misra.addon(call, what.file)
		if err != nil {
			return nil, err
		}
		defer remove()
	}

	out, err := lc.RunTool(ctx, linterName, call)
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

	if what.misra == nil {
		return findings, nil
	}

	if err := addonFailure(findings); err != nil {
		return nil, err
	}

	// It is empty after an error in the code, and then the file counts as not checked.
	what.summary, err = os.ReadFile(call.Written)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}

	return findings, nil
}

// includeArgs returns the arguments for dirs. If the command line gets too long, they go to
// a temp file, which the caller must remove at the end.
func includeArgs(dirs, others []string) (args []string, file string, err error) {
	size := 0
	for _, a := range others {
		size += len(a) + 3 // quotes and a space
	}

	for _, d := range dirs {
		args = append(args, "-I"+d)
		size += len(d) + 5
	}

	if size < maxArgs {
		return args, "", nil
	}

	f, err := os.CreateTemp("", "cci-lint-includes-")
	if err != nil {
		return nil, "", err
	}

	_, err = f.WriteString(strings.Join(dirs, "\n") + "\n")
	if err = errors.Join(err, f.Close()); err != nil {
		_ = os.Remove(f.Name())
		return nil, "", err
	}

	return []string{"--includes-file=" + f.Name()}, f.Name(), nil
}
