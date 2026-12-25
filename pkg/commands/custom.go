package commands

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/HardDie/cci-lint/pkg/customcci"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
)

func newCustomCommand(o *rootOptions) *cobra.Command {
	var version, name, destination string

	cmd := &cobra.Command{
		Use:   "custom",
		Short: "Build a cci-lint binary with your Go plugins",
		Long: `Build a cci-lint binary that contains the Go modules listed in .custom-cci.yml
(also .yaml or .json) of the working directory.

It needs Go and a C compiler. With -v, the output of the go command is shown.`,
		Example: `  cci-lint custom
  cci-lint custom --name my-cci-lint --destination bin`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			wd, err := os.Getwd()
			if err != nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			cfg, err := customcci.Load(wd)
			if errors.Is(err, customcci.ErrNoConfig) {
				return exitcodes.New(exitcodes.NoConfigFileDetected, err)
			} else if err != nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			if cmd.Flags().Changed("version") {
				cfg.Version, cfg.Path = version, "" // a release and not the checkout
			}

			if cmd.Flags().Changed("name") {
				cfg.Name = name
			}

			if cmd.Flags().Changed("destination") {
				cfg.Destination = destination
			}

			ctx, stop := notifyContext(cmd.Context())
			defer stop()

			b := customcci.Builder{Dir: wd, Log: o.log().Child("custom")}
			if o.verbose {
				b.Output = o.stderr
			}

			program, err := b.Build(ctx, cfg)
			if ctx.Err() != nil {
				return exitcodes.New(exitcodes.Failure, errInterrupted)
			} else if err != nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			_, err = fmt.Fprintln(o.stdout, program)

			return err
		},
	}

	cmd.Flags().StringVar(&version, "version", "", "Version of cci-lint to build, overrides the file")
	cmd.Flags().StringVar(&name, "name", "", "Name of the binary, overrides the file")
	cmd.Flags().StringVar(&destination, "destination", "", "Directory of the binary, overrides the file")

	return cmd
}
