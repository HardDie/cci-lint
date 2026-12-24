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
	"github.com/HardDie/cci-lint/pkg/exitcodes"
	"github.com/HardDie/cci-lint/pkg/lint"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/lint/lintersdb"
	"github.com/HardDie/cci-lint/pkg/printers"
	"github.com/HardDie/cci-lint/pkg/result/processors"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

type runOptions struct {
	timeout        time.Duration
	concurrency    int
	issuesExitCode int
	textPath       string
	jsonPath       string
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
	fs.IntVarP(&ro.concurrency, "concurrency", "j", 0, "Linters and tool processes run at once (0 = number of CPUs)")
	fs.IntVar(&ro.issuesExitCode, "issues-exit-code", exitcodes.IssuesFound, "Exit code when issues are found")
	fs.StringVar(&ro.textPath, "output.text.path", "", "Text output: stdout, stderr or a file")
	fs.StringVar(&ro.jsonPath, "output.json.path", "", "JSON output: stdout, stderr or a file")
	ro.linters.register(fs)
	ro.issues.register(fs)

	return cmd
}

func (ro *runOptions) execute(cmd *cobra.Command, o *rootOptions, args []string) error {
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

	if fs.Changed("output.text.path") {
		cfg.Output.Formats.Text.Path = ro.textPath
	}

	if fs.Changed("output.json.path") {
		cfg.Output.Formats.JSON.Path = ro.jsonPath
	}

	ro.linters.apply(fs, cfg)

	if err := ro.issues.apply(fs, cfg, wd); err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	log := o.log()
	if cfg.ConfigFile != "" {
		log.Infof("config file: %s", cfg.ConfigFile)
	}

	mgr, err := lintersdb.NewManager(cfg, o.linters)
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

	printer := printers.NewPrinter(cfg.Output.Formats, o.stdout, o.stderr, wd)

	var mains []string

	if changes != nil {
		needMains := slices.ContainsFunc(enabled, func(lc *linter.Config) bool { return lc.UsesFlags })
		files, mains = selectChanged(files, changes, resolver, needMains, log)

		if len(files) == 0 {
			log.Infof("no changed files to lint")

			if err := printer.Print(nil); err != nil {
				return exitcodes.New(exitcodes.Failure, fmt.Errorf("can't print issues: %w", err))
			}

			return nil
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

	runner := lint.NewRunner(log.Child("runner"), cfg.Run.Concurrency)
	lctx := &linter.Context{
		Files: files, Mains: mains, Languages: langs, Syntax: syntax, Flags: resolver, Tools: programs, Log: log,
		Pool: toolrun.NewPool(cfg.Run.Concurrency), BaseDir: cfg.BaseDir(wd), Fix: cfg.Issues.Fix,
	}
	fixer := processors.NewFixer(log) // before the linters read the files: it notices later changes
	issues, runErr := runner.Run(ctx, ccanalysis.Merge(enabled), lctx)

	pipeline, err := newPipeline(&pipelineOptions{
		ctx: ctx,
		cfg: cfg, wd: wd, context: lctx, changes: changes, enabled: enabled, log: log, fixer: fixer,
		linters: mgr.GetAllSupportedLinterConfigs(), formatters: allFormatters,
		complete: runErr == nil && ctx.Err() == nil,
	})
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	issues, err = processors.Run(issues, pipeline...)
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	if err := printer.Print(issues); err != nil {
		return exitcodes.New(exitcodes.Failure, fmt.Errorf("can't print issues: %w", err))
	}

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return exitcodes.New(exitcodes.Timeout,
			fmt.Errorf("timeout exceeded after %s: try a larger --timeout", cfg.Run.Timeout))
	}

	if runErr != nil {
		return exitcodes.New(exitcodes.Failure, runErr)
	}

	if len(issues) > 0 && ro.issuesExitCode != exitcodes.Success {
		return exitcodes.New(ro.issuesExitCode, nil)
	}

	return nil
}
