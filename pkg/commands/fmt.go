package commands

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/HardDie/cci-lint/pkg/ccformatters"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
	"github.com/HardDie/cci-lint/pkg/fsutils"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
)

// formattersFlags are shared by "fmt" and "formatters".
type formattersFlags struct {
	enable []string
}

func (f *formattersFlags) register(fs *pflag.FlagSet) {
	fs.StringSliceVarP(&f.enable, "enable", "E", nil, "Enable formatters (added to formatters.enable)")
}

func (f *formattersFlags) apply(cfg *config.Config) {
	cfg.Formatters.Enable = append(cfg.Formatters.Enable, f.enable...)
}

// enabledFormatters returns all formatters and the enabled ones.
func (o *rootOptions) enabledFormatters(cfg *config.Config) (all, enabled []ccformatters.Formatter, err error) {
	build := o.formatters
	if build == nil {
		build = ccformatters.Build
	}

	all = build(cfg)
	enabled, err = ccformatters.Enabled(cfg, all)

	return all, enabled, err
}

type fmtOptions struct {
	diff       bool
	formatters formattersFlags
}

func newFmtCommand(o *rootOptions) *cobra.Command {
	fo := &fmtOptions{}

	cmd := &cobra.Command{
		Use:   "fmt [paths...]",
		Short: "Format the code",
		Long: "Rewrite C/C++ files with the enabled formatters. If a file can't be formatted, no file is changed.\n" +
			"Files are chosen as in \"run\"; with no paths, the working directory is used.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return fo.execute(cmd.Context(), o, args)
		},
	}

	cmd.Flags().BoolVarP(&fo.diff, "diff", "d", false,
		"Print the changes as a diff instead of writing files; the exit code is 1 if there are any")
	fo.formatters.register(cmd.Flags())

	return cmd
}

func (fo *fmtOptions) execute(ctx context.Context, o *rootOptions, args []string) error {
	cfg, wd, err := o.loadConfig()
	if err != nil {
		return err
	}

	fo.formatters.apply(cfg)

	log := o.log()

	_, enabled, err := o.enabledFormatters(cfg)
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	if len(enabled) == 0 {
		return exitcodes.New(exitcodes.Failure,
			errors.New("no formatters enabled: add them to formatters.enable in the config or use -E clang-format"))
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

	if ctx == nil {
		ctx = context.Background()
	}

	ctx, stop := notifyContext(ctx)
	defer stop()

	programs, err := prepareTools(ctx, o, cfg, wd, ccformatters.LinterConfigs(enabled), log)
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	changes, err := ccformatters.Format(ctx, &linter.Context{
		Files: uniqueFiles(files), Tools: programs, Log: log,
		Pool: newPool(cfg, programs), BaseDir: cfg.BaseDir(wd), Languages: langs, Syntax: syntax,
	}, enabled)

	switch {
	case ctx.Err() != nil:
		return exitcodes.New(exitcodes.Failure, errInterrupted)
	case err != nil:
		return exitcodes.New(exitcodes.Failure, err)
	case fo.diff:
		return printDiff(o.stdout, wd, changes)
	}

	if err := writeChanges(ctx, changes, log); err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	log.Infof("formatted %d of %d files", len(changes), len(files))

	return nil
}

func printDiff(w io.Writer, wd string, changes []ccformatters.Change) error {
	for _, c := range changes {
		if _, err := w.Write(c.Unified(fsutils.RelSlash(wd, c.File))); err != nil {
			return exitcodes.New(exitcodes.Failure, fmt.Errorf("can't print the diff: %w", err))
		}
	}

	if len(changes) > 0 {
		return exitcodes.New(exitcodes.IssuesFound, nil)
	}

	return nil
}

func writeChanges(ctx context.Context, changes []ccformatters.Change, log logutils.Log) error {
	for _, c := range changes {
		if ctx.Err() != nil {
			return errInterrupted
		}

		if err := fsutils.ReplaceFile(c.File, c.Old, c.New); err != nil {
			return fmt.Errorf("can't write %s: %w", c.File, err)
		}

		log.Debugf("formatted %s", c.File)
	}

	return nil
}

// uniqueFiles drops names that are links to an earlier file, which must not be written twice.
func uniqueFiles(files []string) []string {
	var (
		res  []string
		seen = map[string]bool{}
	)

	for _, f := range files {
		real, err := filepath.EvalSymlinks(f)
		if err != nil {
			real = f // reading it will tell
		}

		if !seen[real] {
			seen[real] = true
			res = append(res, f)
		}
	}

	return res
}
