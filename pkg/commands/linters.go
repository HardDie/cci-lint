package commands

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/HardDie/cci-lint/pkg/exitcodes"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/lint/lintersdb"
)

func newLintersCommand(o *rootOptions) *cobra.Command {
	lf := &lintersFlags{}

	cmd := &cobra.Command{
		Use:   "linters",
		Short: "List enabled and disabled linters",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, _, err := o.loadConfig()
			if err != nil {
				return err
			}

			lf.apply(cmd.Flags(), cfg)

			mgr, err := lintersdb.NewManager(cfg, lintersdb.NewLinterBuilder())
			if err != nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			enabled, err := mgr.GetEnabledLinters()
			if err != nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			printLinters(o.stdout, mgr.GetAllSupportedLinterConfigs(), enabled)

			return nil
		},
	}

	lf.register(cmd.Flags())

	return cmd
}

func printLinters(w io.Writer, all, enabled []*linter.Config) {
	on := map[string]bool{}
	for _, lc := range enabled {
		on[lc.Name()] = true
	}

	var disabled []*linter.Config

	for _, lc := range all {
		if !on[lc.Name()] {
			disabled = append(disabled, lc)
		}
	}

	_, _ = fmt.Fprintln(w, "Enabled by your configuration linters:")
	printLinterList(w, enabled)

	_, _ = fmt.Fprintln(w, "\nDisabled by your configuration linters:")
	printLinterList(w, disabled)
}

func printLinterList(w io.Writer, lcs []*linter.Config) {
	for _, lc := range lcs {
		groups := ""
		if len(lc.Groups) > 0 {
			groups = " [" + strings.Join(lc.Groups, ", ") + "]"
		}

		_, _ = fmt.Fprintf(w, "%s: %s%s\n", lc.Name(), lc.Linter.Desc(), groups)
	}
}
