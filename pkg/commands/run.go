package commands

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/spf13/cobra"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccflags"
	"github.com/HardDie/cci-lint/pkg/ccformatters"
	"github.com/HardDie/cci-lint/pkg/cclinters/clangtidy"
	"github.com/HardDie/cci-lint/pkg/cclinters/cppcheck"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
	"github.com/HardDie/cci-lint/pkg/lint"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/printers"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/result/processors"
	"github.com/HardDie/cci-lint/pkg/standards"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

type runOptions struct {
	timeout        time.Duration
	concurrency    int
	noCache        bool
	issuesExitCode int
	output         outputFlags
	linters        lintersFlags
	issues         issuesFlags
}

func newRunCommand(o *rootOptions) *cobra.Command {
	ro := &runOptions{}

	cmd := &cobra.Command{
		Use:   "run [paths...]",
		Short: "Run the linters",
		Long: "Run the enabled linters on C/C++ files; enabled formatters only report what they would change.\n" +
			"Directories are walked recursively; with no paths, the working directory is used.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return ro.execute(cmd, o, args)
		},
	}

	fs := cmd.Flags()
	fs.DurationVar(&ro.timeout, "timeout", 0, "Stop after this duration, e.g. 5m, tool downloads included (0 disables)")
	fs.IntVarP(&ro.concurrency, "concurrency", "j", 0, "Files and tool processes checked at once (0 = number of CPUs)")
	fs.BoolVar(&ro.noCache, "no-cache", false, "Neither use nor keep results of other runs")
	fs.IntVar(&ro.issuesExitCode, "issues-exit-code", exitcodes.IssuesFound, "Exit code when issues are found")
	ro.output.register(fs)
	ro.linters.register(fs)
	ro.issues.register(fs)

	return cmd
}

func (ro *runOptions) execute(cmd *cobra.Command, o *rootOptions, args []string) error {
	start := time.Now()

	cfg, wd, err := o.loadConfig()
	if err != nil {
		return err
	}

	fs := cmd.Flags()
	if fs.Changed("timeout") {
		cfg.Run.Timeout = ro.timeout
	}

	if fs.Changed("concurrency") {
		cfg.Run.Concurrency = ro.concurrency
	}

	if ro.noCache {
		cfg.Run.Cache = false
	}

	ro.output.apply(fs, cfg)
	ro.linters.apply(fs, cfg)

	if err := ro.issues.apply(fs, cfg, wd); err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	log := o.log()
	if cfg.ConfigFile != "" {
		log.Infof("config file: %s", cfg.ConfigFile)
	}

	mgr, err := o.newManager(cfg)
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	allFormatters, formatters, err := o.enabledFormatters(cfg)
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	for _, name := range ro.linters.enable {
		if ccformatters.Has(allFormatters, name) {
			return exitcodes.New(exitcodes.Failure,
				fmt.Errorf("%s is a formatter: add it to formatters.enable in the config", name))
		}
	}

	enabled, err := mgr.GetEnabledLinters()
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	enabled = append(enabled, ccformatters.LinterConfigs(formatters)...)
	if len(enabled) == 0 {
		return exitcodes.New(exitcodes.Failure, errors.New("no linters enabled"))
	}

	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}

	if cfg.Run.Timeout > 0 {
		var cancel context.CancelFunc

		ctx, cancel = context.WithTimeout(ctx, cfg.Run.Timeout)
		defer cancel()
	}

	files, err := findFiles(cfg, wd, args, log)
	if err != nil {
		return err
	}

	langs, err := headerLanguages(cfg, wd)
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	syntax, err := syntaxOptions(cfg)
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	db, err := loadCompDB(cfg, wd, enabled, log)
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	fallback, err := ccflags.NewFallback(cfg.Run.Fallback, cfg.BaseDir(wd), langs)
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	resolver := ccflags.NewResolver(db, fallback)

	changes, err := loadChanges(ctx, cfg, wd)
	if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return exitcodes.New(exitcodes.Timeout,
			fmt.Errorf("timeout exceeded after %s while reading the changes: try a larger --timeout", cfg.Run.Timeout))
	}

	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	active, err := standards.ForPresets(cfg.Presets)
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	report := &report{
		printer: printers.NewPrinter(cfg.Output.Formats, toolInfo(o.info.Version, enabled, active), o.stdout, o.stderr, wd),
		stderr:  o.stderr, output: cfg.Output, start: start,
	}
	if cfg.Output.ShowTiming {
		report.timing = &linter.Timing{}
	}

	var old *oldCode
	if ro.issues.keepOldCode != "" {
		old = newOldCode(ctx, cfg, wd, args, files, ro.issues.keepOldCode)
	}

	var mains []string

	if changes != nil {
		needMains := slices.ContainsFunc(enabled, func(lc *linter.Config) bool { return lc.UsesFlags })
		files, mains = selectChanged(files, changes, resolver, needMains, log)

		if len(files) == 0 {
			log.Infof("no changed files to lint")

			// Old files may have been deleted.
			steps, err := (&pipelineOptions{cfg: cfg, wd: wd, oldCode: old, standards: active}).lastSteps()
			if err != nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			issues, err := processors.Run(nil, steps...)
			if err != nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			return ro.finish(ctx, cfg, report, issues, nil)
		}
	}

	programs, err := prepareTools(ctx, o, cfg, wd, enabled, log)
	if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return exitcodes.New(exitcodes.Timeout,
			fmt.Errorf("timeout exceeded after %s while preparing tools: "+
				"run \"cci-lint doctor --install\" first or try a larger --timeout", cfg.Run.Timeout))
	}

	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	log.Infof("linting %d files with %d linters", len(files), len(enabled))

	runner := lint.NewRunner(log.Child("runner"))
	lctx := &linter.Context{
		Files: files, Mains: mains, Languages: langs, Syntax: syntax, Flags: resolver, Tools: programs, Log: log,
		Pool: newPool(cfg, programs), Cache: newCache(cfg, o.info, log), Cross: toolrun.NewCross(log), BaseDir: cfg.BaseDir(wd), Fix: cfg.Issues.Fix,
		Timing: report.timing,
	}
	fixer := processors.NewFixer(log) // before the linters read the files: it notices later changes
	issues, runErr := runner.Run(ctx, cppcheck.Merge(clangtidy.Merge(ccanalysis.Merge(linter.Split(enabled)))), lctx)

	warnNoRule(issues, log)

	lctx.Cache.Report()
	lctx.Cache.Trim()

	pipeline, err := newPipeline(&pipelineOptions{
		ctx: ctx,
		cfg: cfg, wd: wd, context: lctx, changes: changes, oldCode: old, enabled: enabled, log: log, fixer: fixer,
		linters: mgr.GetAllSupportedLinterConfigs(), formatters: allFormatters, standards: active,
		complete: runErr == nil && ctx.Err() == nil,
	})
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	issues, err = processors.Run(issues, pipeline...)
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	return ro.finish(ctx, cfg, report, issues, runErr)
}

// finish prints the issues and returns the error with the exit code. RunErr is that of the linters.
func (ro *runOptions) finish(ctx context.Context, cfg *config.Config, report *report, issues []result.Issue, runErr error) error {
	if err := report.print(issues); err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return exitcodes.New(exitcodes.Timeout,
			fmt.Errorf("timeout exceeded after %s: try a larger --timeout", cfg.Run.Timeout))
	}

	if errors.Is(runErr, toolrun.ErrTimeout) {
		return exitcodes.New(exitcodes.Timeout,
			fmt.Errorf("%w\nsee tools.timeout and tools.<name>.timeout in the config", runErr))
	}

	if runErr != nil {
		return exitcodes.New(exitcodes.Failure, runErr)
	}

	if len(issues) > 0 && ro.issuesExitCode != exitcodes.Success {
		return exitcodes.New(ro.issuesExitCode, nil)
	}

	return nil
}
