package commands

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"

	"github.com/spf13/cobra"

	"github.com/HardDie/cci-lint/pkg/ccflags"
	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
	"github.com/HardDie/cci-lint/pkg/fsutils"
	"github.com/HardDie/cci-lint/pkg/logutils"
)

type synthOptions struct {
	output   string
	force    bool
	absolute bool
}

func newCompdbSynthCommand(o *rootOptions) *cobra.Command {
	so := &synthOptions{}

	cmd := &cobra.Command{
		Use:   "synth [paths...]",
		Short: "Write a database from the fallback flags in the config",
		Long: `Write a database from the fallback flags in the config (run.fallback),
for projects without a usable build. With --absolute, clangd can use it too.

Files are selected as in "cci-lint run", but generated files are kept.
Headers get no entries: "cci-lint run" and clangd give them the flags of a source file.

"cci-lint run" prefers a database that it finds to run.fallback,
so run this command again with --force after a change of run.fallback.

Paths below the project are written relative, so the file also works in a container
or in another checkout. The project is the directory of the config, or the current one.`,
		RunE: func(_ *cobra.Command, args []string) error {
			return so.execute(o, args)
		},
	}

	cmd.Flags().StringVarP(&so.output, "output", "o", compdb.FileName, "Path of the database to write")
	cmd.Flags().BoolVar(&so.force, "force", false, "Replace an existing database")
	addAbsoluteFlag(cmd, &so.absolute)

	return cmd
}

func (so *synthOptions) execute(o *rootOptions, args []string) error {
	cfg, wd, err := o.loadConfig()
	if err != nil {
		return err
	}

	if !so.force {
		if err := checkNoFile(so.output); err != nil {
			return exitcodes.New(exitcodes.Failure, err)
		}
	}

	log := o.log()

	files, err := findMainFiles(cfg, wd, args, log)
	if err != nil {
		return err
	}

	langs, err := headerLanguages(cfg, wd)
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	fallback, err := ccflags.NewFallback(cfg.Run.Fallback, cfg.BaseDir(wd), langs)
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	entries := make([]compdb.Entry, 0, len(files))
	for _, f := range files {
		entries = append(entries, fallback.Entry(f))
	}

	root, err := o.compDBRoot(so.absolute)
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	if err := compdb.Write(so.output, compdb.Relative(entries, so.output, root)); err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	if isFallbackEmpty(cfg.Run.Fallback) {
		log.Warnf("the entries have no include dirs or defines: set run.fallback in the config, then run this again with --force")
	}

	if cfg.Run.CompileCommands == "" {
		warnHiddenCompDB(cfg.BaseDir(wd), so.output, log)
	}

	_, _ = fmt.Fprintf(o.stdout, "%s: %d entries\n", so.output, len(entries))

	return nil
}

// checkNoFile returns an error when path exists.
// A database from a real build is better than a synthetic one, so it is not replaced silently.
func checkNoFile(path string) error {
	_, err := os.Lstat(path)

	switch {
	case err == nil:
		return fmt.Errorf("%s already exists; use --force to replace it, or -o to write another file", path)
	case errors.Is(err, fs.ErrNotExist):
		return nil
	default:
		return err
	}
}

// findMainFiles returns the files that a build would compile.
//
// Generated files are among them: nobody lints them, but the build needs them.
// Headers are not. An entry of its own would hide the flags of the files that include the header,
// and a tool that runs every entry would compile it to a precompiled header.
func findMainFiles(cfg *config.Config, wd string, args []string, log logutils.Log) ([]string, error) {
	all := *cfg
	all.Linters.Exclusions.Generated = config.GeneratedDisable

	files, err := findFiles(&all, wd, args, log)
	if err != nil {
		return nil, err
	}

	total := len(files)
	files = slices.DeleteFunc(files, fsutils.IsHeader)

	if len(files) == 0 {
		return nil, exitcodes.New(exitcodes.NoSourceFiles,
			fmt.Errorf("found only headers (%d), and a database lists only the files that a build compiles", total))
	}

	if n := total - len(files); n > 0 {
		log.Infof("left out %d headers", n)
	}

	return files, nil
}

func isFallbackEmpty(f config.Fallback) bool {
	return f.CStd == "" && f.CXXStd == "" &&
		len(f.IncludeDirs)+len(f.Defines)+len(f.ExtraArgs)+len(f.Overrides) == 0
}

// warnHiddenCompDB warns when auto-discovery in base now finds output before another database,
// which may be from a real build.
func warnHiddenCompDB(base, output string, log logutils.Log) {
	written, err := os.Stat(output)
	if err != nil {
		return
	}

	paths, err := compdb.Find(base)
	if err != nil {
		return
	}

	for i, path := range paths {
		fi, err := os.Stat(path)
		same := err == nil && os.SameFile(fi, written)

		if i == 0 && !same {
			return
		}

		if !same {
			log.Warnf("%s is now used instead of %s; delete it if the other one is from a build", output, path)
			return
		}
	}
}
