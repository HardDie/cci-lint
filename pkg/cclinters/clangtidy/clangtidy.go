// Package clangtidy runs clang-tidy, one process per main file.
package clangtidy

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

const (
	linterName = "clang-tidy"
	toolName   = "clang-tidy"
)

// Linter runs clang-tidy: for the clang-tidy linter, for linters that are one of its checks, or for both.
type Linter struct {
	// raw means that the clang-tidy linter is enabled. Only it reads .clang-tidy files.
	raw          bool
	checks       []string
	configFile   string
	checkOptions map[string]any

	named []*NamedCheck
	// disabled are checks that another process reports.
	disabled []*NamedCheck
}

// New returns the linter for the given settings.
func New(settings *config.ClangTidySettings) *Linter {
	if settings == nil {
		return &Linter{raw: true}
	}

	return &Linter{
		raw: true, checks: settings.Checks, configFile: settings.ConfigFile, checkOptions: settings.CheckOptions,
	}
}

// Name returns the name of the linter, or "clang-tidy" for several.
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

	return "Finds bugs and bad style with clang-tidy and the clang static analyzer."
}

// job is one clang-tidy process and what came out of it.
type job struct {
	file string
	// db is the index of the compilation database to use.
	db int
	// entries are those of the file in that database; there is at least one.
	entries []compdb.Entry
	checks  string
	// export is the file for the fixes, or "".
	export string

	report report
	fixes  []exportedDiagnostic
	err    error
}

func (l *Linter) Run(ctx context.Context, lc *linter.Context) ([]result.Issue, error) {
	configFile, err := l.findConfigFile(lc.BaseDir)
	if err != nil {
		return nil, err
	}

	l.logOverruled(lc.Log)

	var (
		wg     sync.WaitGroup
		parts  = l.split(lc, configFile)
		issues = make([][]result.Issue, len(parts))
		errs   = make([]error, len(parts))
	)

	for i, part := range parts {
		wg.Go(func() { issues[i], errs[i] = part.run(ctx, lc, configFile) })
	}

	wg.Wait()

	if len(parts) == 1 {
		return issues[0], errs[0]
	}

	return slices.Concat(issues...), errors.Join(errs...)
}

func (l *Linter) run(ctx context.Context, lc *linter.Context, configFile string) ([]result.Issue, error) {
	if !l.raw {
		configFile = ""
	}

	jobs, dbs, err := l.plan(ctx, lc, configFile)
	if err != nil || len(jobs) == 0 {
		return nil, err
	}

	var (
		usedConfig = configFile
		options    []string // content of our config file
		inputs     []string
		names      []string // of config files that clang-tidy searches for
	)

	if l.raw {
		names = []string{configName}
	}

	if configFile != "" {
		inputs = append(inputs, configFile)
	}

	// Without the clang-tidy linter our file also ends the search for a .clang-tidy.
	if len(l.checkOptions) > 0 || len(l.named) > 0 {
		path, remove, err := l.writeOptions(configFile)
		if err != nil {
			return nil, err
		}
		defer remove()

		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}

		usedConfig, options = path, []string{string(data)}
	}

	dirs := make([]string, len(dbs))

	for i, entries := range dbs {
		dir, remove, err := toolrun.TempDatabase(entries)
		if err != nil {
			return nil, err
		}
		defer remove()

		dirs[i] = dir
	}

	if lc.Fix {
		remove, err := planExport(jobs)
		if err != nil {
			return nil, err
		}
		defer remove()
	}

	env := toolrun.ClangEnv()

	cost := func(j *job) int64 { return lc.Cache.Cost(&j.entries[0]) }

	issues, err := toolrun.ForEachBy(ctx, lc.Pool, jobs, cost, func(ctx context.Context, j *job) ([]result.Issue, error) {
		call := &toolrun.Call{
			Cmd:     toolrun.Cmd{Args: arguments(j, dirs[j.db], usedConfig), Env: env},
			Entries: j.entries, Inputs: inputs, ConfigNames: names,
			Content: options, Temp: []string{dirs[j.db]}, Written: j.export,
			Usable: func(out *toolrun.Output) bool {
				_, err := parse(out, j.entries[0].Directory)
				return err == nil
			},
		}

		if usedConfig != configFile {
			call.Temp = append(call.Temp, usedConfig)
		}

		out, err := lc.RunTool(ctx, toolName, call)
		if err != nil {
			j.err = err
			return nil, nil // joined below
		}

		out.Stderr = nameConfig(out.Stderr, usedConfig, configFile)

		// All entries of a database have the same directory per file, and paths are relative to it.
		dir := j.entries[0].Directory
		j.report, j.err = parse(out, dir)

		if j.export != "" {
			if j.fixes, err = readExport(j.export, dir); err != nil {
				lc.Log.Warnf("no fixes from clang-tidy for %s: %v", j.file, err)
			}
		}

		return j.report.issues, nil
	})

	issues = append(issues, lc.HiddenErrors(compileErrors(jobs))...)

	if err == nil {
		logIgnoredFlags(lc.Log, jobs)

		if usedConfig != configFile {
			logConfigWarnings(lc.Log, jobs)
		}

		err = joinErrors(jobs)
	}

	addFixes(issues, jobs)
	issues = lc.Reportable(l.assign(issues))
	renameEdits(issues)

	return issues, err
}

func arguments(j *job, dbDir, configFile string) []string {
	args := []string{
		"-p", dbDir,
		"--quiet",
		"--use-color=false",
		// A .clang-tidy that disables everything, as for vendored code, is not a failure.
		"--allow-no-checks",
		// Older versions hide issues in headers by default. Wins over HeaderFilterRegex of .clang-tidy.
		"--header-filter=.*",
		"--checks=" + j.checks,
	}

	if configFile != "" {
		args = append(args, "--config-file="+configFile)
	}

	if j.export != "" {
		args = append(args, "--export-fixes="+j.export)
	}

	return append(args, j.file)
}

// plan returns the processes to start and the entries of their compilation databases.
//
// clang-tidy prints paths relative to the directory of the entry, but not which entry it was.
// So entries of one file with different directories go to different databases and processes.
func (l *Linter) plan(ctx context.Context, lc *linter.Context, configFile string) ([]*job, [][]compdb.Entry, error) {
	var (
		jobs []*job
		dbs  [][]compdb.Entry
	)

	for _, file := range lc.MainFiles() {
		checks, err := l.checksFor(file, configFile)
		if err != nil {
			return nil, nil, err
		}

		var dirs []string

		for _, e := range lc.Flags.ForFile(file).Entries {
			db := slices.Index(dirs, e.Directory)
			if db < 0 {
				db = len(dirs)
				dirs = append(dirs, e.Directory)
				jobs = append(jobs, &job{file: file, db: db, checks: checks})
			}

			j := jobs[len(jobs)-len(dirs)+db]

			if db == len(dbs) {
				dbs = append(dbs, nil)
			}

			check := e.ForCheck()
			check = check.WithoutPrecompiled()
			check = lc.Cross.ForClang(ctx, &check)
			check.File = file // the name that clang-tidy is called with
			dbs[db] = append(dbs[db], check)
			j.entries = append(j.entries, check)
		}
	}

	return jobs, dbs, nil
}

// compileErrors returns the errors in the code by main file.
func compileErrors(jobs []*job) map[string][]result.Issue {
	res := map[string][]result.Issue{}

	for _, j := range jobs {
		for _, issue := range j.report.issues {
			if issue.FromLinter == linter.Typecheck {
				res[j.file] = append(res[j.file], issue)
			}
		}
	}

	return res
}

// joinErrors returns the errors of all jobs. The same one for many files, such as a broken
// .clang-tidy, is there once.
func joinErrors(jobs []*job) error {
	files := map[string]int{}

	for _, j := range jobs {
		if j.err != nil {
			files[j.err.Error()]++
		}
	}

	var errs []error

	for _, j := range jobs {
		if j.err == nil || files[j.err.Error()] == 0 {
			continue
		}

		more := ""
		if n := files[j.err.Error()] - 1; n > 0 {
			more = fmt.Sprintf(" (and %d more)", n)
		}

		errs = append(errs, fmt.Errorf("%s%s: %w", j.file, more, j.err))
		files[j.err.Error()] = 0
	}

	return errors.Join(errs...)
}

// logIgnoredFlags reports flags of the build that clang-tidy goes on without, once per run.
func logIgnoredFlags(log interface {
	Infof(format string, args ...any)
	Warnf(format string, args ...any)
}, jobs []*job) {
	var ignored []string
	for _, j := range jobs {
		ignored = append(ignored, j.report.ignoredFlags...)
	}

	slices.Sort(ignored)

	for _, msg := range slices.Compact(ignored) {
		// Usual for the optimization flags of gcc. The others, such as a wrong -std, change the result.
		if strings.HasPrefix(msg, unknownArgument) {
			log.Infof("clang-tidy ignores a compiler flag: %s", msg)
		} else {
			log.Warnf("clang-tidy ignores a compiler flag: %s", msg)
		}
	}
}

// logConfigWarnings reports values of options that clang-tidy does not know, once per run.
func logConfigWarnings(log interface {
	Warnf(format string, args ...any)
}, jobs []*job) {
	var warnings []string
	for _, j := range jobs {
		warnings = append(warnings, j.report.configWarnings...)
	}

	slices.Sort(warnings)

	for _, msg := range slices.Compact(warnings) {
		log.Warnf("clang-tidy: %s", msg)
	}
}
