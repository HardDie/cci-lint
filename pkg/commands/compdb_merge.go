package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
)

func newCompdbMergeCommand(o *rootOptions) *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:   "merge <file|dir>...",
		Short: "Merge clang -MJ fragments and databases into one database",
		Long: `Merge clang -MJ fragments and databases into one database.

A directory stands for every *.json file below it, except the output
and files named compile_commands.json; name such a file to include it.

When a source file has several entries with the same output, the last one wins.`,
		Example: `  clang -MJ obj/a.o.json -c a.c -o obj/a.o
  cci-lint compdb merge obj`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			n, err := compdb.Merge(output, args)
			if err != nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			_, _ = fmt.Fprintf(o.stdout, "%s: %d entries\n", output, n)

			return nil
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", compdb.FileName, "Path of the database to write")

	return cmd
}
