// Package compilerwarnings reports the warnings of the compiler that the project is built with.
package compilerwarnings

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/fsutils"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

const linterName = "compiler-warnings"

// Linter is the compiler-warnings linter.
type Linter struct {
	compiler string
	flags    []string
}

// New returns the linter for the given settings.
func New(settings *config.CompilerWarningsSettings) *Linter {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.CompilerWarnings
	}

	// ForCheck also cleans the flags of the user: -Werror would turn findings into compiler errors.
	flags := compdb.Entry{Arguments: slices.Concat([]string{"cc"}, settings.Flags)}
	flags = flags.ForCheck()

	return &Linter{compiler: settings.Compiler, flags: flags.Arguments[1:]}
}

func (*Linter) Name() string { return linterName }

func (*Linter) Desc() string { return "Reports the warnings of the project's compiler." }

// job is one compiler call.
type job struct {
	file string
	cmd  toolrun.Cmd
	// entry is the call that cmd is made from.
	entry compdb.Entry
	// compileErrors are the errors in the code.
	compileErrors []result.Issue
	// failure is set when the compiler gave no usable result.
	failure error
}

func (l *Linter) Run(ctx context.Context, lc *linter.Context) ([]result.Issue, error) {
	jobs, missing := l.jobs(lc)

	cost := func(j *job) int64 { return lc.Cache.Cost(&j.entry) }

	issues, err := toolrun.ForEachBy(ctx, lc.Pool, jobs, cost, func(ctx context.Context, j *job) ([]result.Issue, error) {
		return j.run(ctx, lc), nil
	})

	compileErrors := map[string][]result.Issue{}
	for _, j := range jobs {
		compileErrors[j.file] = append(compileErrors[j.file], j.compileErrors...)
	}

	issues = lc.Reportable(append(issues, lc.HiddenErrors(compileErrors)...))

	if err != nil {
		return issues, err
	}

	return issues, errors.Join(missing, failures(jobs))
}

// jobs prepares the compiler calls. The error tells about files without a compiler.
func (l *Linter) jobs(lc *linter.Context) ([]*job, error) {
	var (
		res     []*job
		skipped int
		find    = &finder{found: map[string]string{}}
		seen    = map[string]bool{}
	)

	for _, file := range lc.MainFiles() {
		var (
			calls           = lc.Flags.ForFile(file)
			skip, noProgram bool
		)

		for _, entry := range calls.Entries {
			c := l.compilerOf(&entry)

			if style(c.name) == styleCL || (style(c.name) == styleClangCL) != entry.IsCL() {
				skip = true
				continue
			}

			path := l.path(find, c, &entry, calls.Origin, lc.BaseDir)
			if path == "" {
				noProgram = true
				continue
			}

			cmd := toolrun.Cmd{Path: path, Args: l.args(&entry, c), Dir: entry.Directory}

			// Builds that differ only in the output file, such as static and shared libraries.
			key := strings.Join(append([]string{cmd.Path, cmd.Dir}, cmd.Args...), "\x00")
			if !seen[key] {
				seen[key] = true
				res = append(res, &job{file: file, cmd: cmd, entry: entry.ForCheck()})
			}
		}

		if skip {
			skipped++
		}

		if noProgram {
			find.missingFiles++
		}
	}

	if skipped > 0 {
		l.warnSkipped(lc, skipped)
	}

	return res, find.err()
}

func (l *Linter) warnSkipped(lc *linter.Context, files int) {
	switch {
	case l.compiler == "":
		lc.Log.Warnf("skipped %d file(s) built with cl, only gcc, clang and clang-cl are supported; "+
			"set linters.settings.%s.compiler to clang-cl to check them", files, linterName)
	case style(l.compiler) == styleCL:
		lc.Log.Warnf("skipped %d file(s): cl is not supported, only gcc, clang and clang-cl are", files)
	default:
		lc.Log.Warnf("skipped %d file(s): %s does not take the compiler flags of their build "+
			"(gcc and MSVC flags differ)", files, l.compiler)
	}
}

// displayFlag matches flags that only change how messages look, which must stay parsable.
var displayFlag = regexp.MustCompile(
	`^(/clang:)?(-f(no-)?(diagnostics-.+|color-diagnostics|ansi-escape-codes)|[-/]diagnostics:.+)$`)

// args returns the arguments for checking entry with c.
func (l *Linter) args(entry *compdb.Entry, c compiler) []string {
	var (
		check = entry.ForCheck()
		own   = check.Arguments[c.index+1:]
		tail  []string
		res   []string
	)

	if i := slices.Index(own, "--"); i >= 0 {
		own, tail = own[:i], own[i:]
	}

	if lang := language(entry, c); lang != "" {
		res = append(res, "-x", lang) // first, so that a -x of the build wins
	}

	for i := 0; i < len(own); i++ {
		switch a := own[i]; {
		case a == "-Xclang" && i+1 < len(own):
			i++
			if !displayFlag.MatchString(own[i]) {
				res = append(res, a, own[i])
			}
		case strings.TrimLeft(a, "-") == "serialize-diagnostics": // writes a file
			i++
		case !displayFlag.MatchString(a):
			res = append(res, a)
		}
	}

	// -Wno-error is for a -Werror inside of a response file.
	added := slices.Concat([]string{"-Wno-error"}, l.flags, l.disabled(own))

	if !entry.IsCL() {
		return slices.Concat(res, []string{"-fsyntax-only"}, added, tail)
	}

	res = append(res, "/Zs")

	// A plain -Wall is -Weverything for clang-cl.
	for _, a := range append(added, "-fdiagnostics-format=clang") {
		res = append(res, "/clang:"+a)
	}

	return append(res, tail...)
}

// disabled returns the -Wno-name flags of the build that must be repeated after the flags of the settings.
// For clang the last flag wins, so -Wall would enable these warnings again; gcc does it like here.
// A name that is in the settings itself is left to them.
func (l *Linter) disabled(own []string) []string {
	var res []string

	for _, a := range own {
		a = strings.TrimPrefix(a, "/clang:")

		if name, ok := strings.CutPrefix(a, "-Wno-"); ok {
			if !strings.HasPrefix(name, "error") && !slices.Contains(l.flags, "-W"+name) && !slices.Contains(l.flags, a) {
				res = append(res, a)
			}
		} else if strings.HasPrefix(a, "-W") {
			off := "-Wno-" + a[len("-W"):] // enabled again by the build
			res = slices.DeleteFunc(res, func(s string) bool { return s == off })
		}
	}

	return res
}

// language returns the -x value that keeps the language when a C compiler takes the place of
// a C++ one or the other way round: g++ and clang++ take ".c" and ".h" for C++.
func language(entry *compdb.Entry, c compiler) string {
	cxx := isCXX(entry.Arguments[c.index])
	if entry.IsCL() || cxx == isCXX(c.name) {
		return ""
	}

	lang := "c"
	if cxx {
		lang = "c++"
	}

	switch filepath.Ext(entry.File) {
	case ".c":
		return lang
	case ".h":
		return lang + "-header"
	default:
		return "" // the same for both
	}
}

// driverMessage matches messages without a position. They are about the call, not the code.
var driverMessage = regexp.MustCompile(`^((?:[A-Za-z]:)?[^:]+: )?(warning|error): `)

func (j *job) run(ctx context.Context, lc *linter.Context) []result.Issue {
	out, err := lc.Cache.Run(ctx, lc.Pool, &toolrun.Call{
		Cmd: j.cmd, Entries: []compdb.Entry{j.entry},
		Usable: func(out *toolrun.Output) bool { return out.ExitCode == 0 || hasErrors(out, j.cmd.Dir) },
	})
	if err != nil {
		j.failure = err
		return nil
	}

	var (
		issues   []result.Issue
		hasError bool
	)

	for _, d := range toolrun.ParseDiagnostics(out.Stderr, j.cmd.Dir) {
		if d.Severity != toolrun.SeverityError && d.Severity != toolrun.SeverityWarning {
			continue
		}

		hasError = hasError || d.Severity == toolrun.SeverityError

		// It is only a main file because it is checked alone.
		if fsutils.IsHeader(j.file) && strings.HasPrefix(d.Message, "#pragma once in main file") {
			continue
		}

		issue := toIssue(&d)
		issues = append(issues, issue)

		if issue.FromLinter == linter.Typecheck {
			j.compileErrors = append(j.compileErrors, issue)
		}
	}

	for line := range strings.Lines(string(out.Stderr)) {
		if driverMessage.MatchString(line) {
			lc.Log.Debugf("%s: %s", j.file, strings.TrimSpace(line))
		}
	}

	if out.ExitCode != 0 && !hasError {
		j.failure = out.Failure(j.cmd.Path)
	}

	return issues
}

func hasErrors(out *toolrun.Output, dir string) bool {
	return slices.ContainsFunc(toolrun.ParseDiagnostics(out.Stderr, dir), func(d toolrun.Diagnostic) bool {
		return d.Severity == toolrun.SeverityError
	})
}

func toIssue(d *toolrun.Diagnostic) result.Issue {
	issue := result.Issue{
		FromLinter: linterName,
		Text:       d.Message,
		Severity:   toolrun.SeverityWarning,
		Pos:        result.Position{Filename: d.File, Line: d.Line, Column: d.Column},
	}

	flag, promoted := warningFlag(d.Flag)
	if flag != "" {
		issue.Text += " (" + flag + ")"
	}

	if d.Severity == toolrun.SeverityError && !promoted {
		issue.FromLinter = linter.Typecheck
		issue.Severity = toolrun.SeverityError
	}

	return issue
}

// warningFlag returns the flag of a warning and whether -Werror or a pragma made it an error:
// "-Werror,-Wname" for clang and "-Werror=name" for gcc.
func warningFlag(flag string) (name string, promoted bool) {
	if name, ok := strings.CutPrefix(flag, "-Werror,"); ok {
		return name, true
	}

	if name, ok := strings.CutPrefix(flag, "-Werror="); ok {
		return "-W" + name, true
	}

	if flag == "-Werror" { // gcc, for a warning without a flag of its own
		return "", true
	}

	return flag, false
}

// failures joins the failures of the jobs. The same one, such as an unknown flag, is there once.
func failures(jobs []*job) error {
	type group struct {
		first *job
		count int
	}

	var (
		groups []*group
		byText = map[string]*group{}
		errs   []error
	)

	for _, j := range jobs {
		if j.failure == nil {
			continue
		}

		g := byText[j.failure.Error()]
		if g == nil {
			g = &group{first: j}
			byText[j.failure.Error()] = g
			groups = append(groups, g)
		}

		g.count++
	}

	for _, g := range groups {
		more := ""
		if g.count > 1 {
			more = fmt.Sprintf(" (and %d more calls)", g.count-1)
		}

		errs = append(errs, fmt.Errorf("can't check %s%s: %w", g.first.file, more, g.first.failure))
	}

	return errors.Join(errs...)
}
