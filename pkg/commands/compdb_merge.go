package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
)

func newCompdbMergeCommand(o *rootOptions) *cobra.Command {
	var (
		output   string
		absolute bool
	)

	cmd := &cobra.Command{
		Use:   "merge <file|dir>...",
		Short: "Merge clang -MJ fragments and databases into one database",
		Long: `Merge clang -MJ fragments and databases into one database.

A directory stands for every *.json file below it, except the output
and files named compile_commands.json; name such a file to include it.

When a source file has several entries with the same output, the last one wins.

Paths below the project are written relative, so the file also works in a container
or in another checkout. The project is the directory of the config, or the current one.
To convert the database of CMake, merge it alone, on the machine that built it.`,
		Example: `  clang -MJ obj/a.o.json -c a.c -o obj/a.o
  cci-lint compdb merge obj
  cci-lint compdb merge build/compile_commands.json`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			root, err := o.compDBRoot(absolute)
			if err != nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			n, err := compdb.Merge(output, args, root)
			if err != nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			_, _ = fmt.Fprintf(o.stdout, "%s: %d entries\n", output, n)

			return nil
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", compdb.FileName, "Path of the database to write")
	addAbsoluteFlag(cmd, &absolute)

	return cmd
}
