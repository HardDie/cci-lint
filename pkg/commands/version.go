package commands

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

func newVersionCommand(o *rootOptions) *cobra.Command {
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			if asJSON {
				return json.NewEncoder(o.stdout).Encode(o.info)
			}

			_, err := fmt.Fprintf(o.stdout, "cci-lint has version %s built with %s from %s on %s\n",
				o.info.Version, o.info.GoVersion, o.info.Commit, o.info.Date)

			return err
		},
	}

	cmd.Flags().BoolVar(&asJSON, "json", false, "Print as JSON")

	return cmd
}
