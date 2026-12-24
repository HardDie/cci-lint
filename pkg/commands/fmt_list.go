package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/HardDie/cci-lint/pkg/ccformatters"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
)

func newFormattersCommand(o *rootOptions) *cobra.Command {
	ff := &formattersFlags{}

	cmd := &cobra.Command{
		Use:   "formatters",
		Short: "List enabled and disabled formatters",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			cfg, _, err := o.loadConfig()
			if err != nil {
				return err
			}

			ff.apply(cfg)

			all, enabled, err := o.enabledFormatters(cfg)
			if err != nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			for _, on := range []bool{true, false} {
				if on {
					_, _ = fmt.Fprintln(o.stdout, "Enabled by your configuration formatters:")
				} else {
					_, _ = fmt.Fprintln(o.stdout, "\nDisabled by your configuration formatters:")
				}

				for _, f := range all {
					if ccformatters.Has(enabled, f.Name()) == on {
						_, _ = fmt.Fprintf(o.stdout, "%s: %s\n", f.Name(), f.Desc())
					}
				}
			}

			return nil
		},
	}

	ff.register(cmd.Flags())

	return cmd
}
