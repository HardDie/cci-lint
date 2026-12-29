package commands

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/HardDie/cci-lint/pkg/ccwrap"
	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
)

func newCompdbWrapCommand(o *rootOptions) *cobra.Command {
	opts := ccwrap.Options{}
	absolute := false

	cmd := &cobra.Command{
		Use:   "wrap [flags] -- <build command>",
		Short: "Run a build and record its compiler calls into a database",
		Long: `Run a build and record its compiler calls into a database.

The build gets a recorder for each compiler in PATH, and for CC and CXX if you have set them.
The recorder then runs the real compiler.
It misses compilers that the build calls by absolute path; --method=bear can catch those.

The calls are merged into an existing database: files that were not rebuilt keep
their entries, files that no longer exist lose them.

Paths below the project are written relative, so the file also works in a container
or in another checkout. The project is the directory of the config, or the current one.

Run configure or cmake before, not inside: they remember the path of the compiler,
and the recorder is gone after the build.`,
		Example: `  cci-lint compdb wrap -- make -j8
  CC=clang CXX=clang++ cci-lint compdb wrap -- make -j8`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			root, err := o.compDBRoot(absolute)
			if err != nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			opts.Root = root
			opts.Command = args
			opts.Stdin, opts.Stdout, opts.Stderr = os.Stdin, o.stdout, o.stderr
			opts.Log = o.log()

			res, err := ccwrap.Run(opts)
			if res == nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			if errors.Is(err, ccwrap.ErrNoRecords) {
				err = noRecordsError(opts, err)
			}

			if err == nil {
				_, _ = fmt.Fprintf(o.stdout, "%s: %d entries, %d from this build\n", opts.Output, res.Total, res.Recorded)
			}

			if res.ExitCode != 0 {
				return exitcodes.New(res.ExitCode, errors.Join(fmt.Errorf("the build failed with exit code %d", res.ExitCode), err))
			}

			if err != nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			return nil
		},
	}

	// The flags of the build command are not ours, even without "--".
	cmd.Flags().SetInterspersed(false)
	cmd.Flags().StringVarP(&opts.Output, "output", "o", compdb.FileName, "Path of the database to update")
	cmd.Flags().StringVar(&opts.Method, "method", ccwrap.MethodShim, "How to record: shim, or bear if it is installed")
	addAbsoluteFlag(cmd, &absolute)

	return cmd
}

// noRecordsError explains what to do when nothing was recorded.
func noRecordsError(opts ccwrap.Options, err error) error {
	hint := "\n  - The build may have nothing to rebuild: clean it first, for example with \"make clean\"."
	if opts.Method == ccwrap.MethodShim {
		hint += "\n  - The build may ignore CC, CXX and PATH and call the compiler by absolute path: try --method=bear."
	}

	return fmt.Errorf("%w; %s is not changed%s", err, opts.Output, hint)
}
