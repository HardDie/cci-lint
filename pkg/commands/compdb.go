package commands

import "github.com/spf13/cobra"

// newCompdbCommand groups the compilation database commands (ADR 003).
func newCompdbCommand(o *rootOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "compdb",
		Short: "Create a compilation database (compile_commands.json)",
	}

	cmd.AddCommand(
		newCompdbDetectCommand(o),
		newCompdbMergeCommand(o),
		newCompdbSynthCommand(o),
		newCompdbWrapCommand(o),
	)

	return cmd
}
