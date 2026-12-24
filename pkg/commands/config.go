package commands

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
)

var errNoConfig = errors.New("no config file found")

func newConfigCommand(o *rootOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Inspect the configuration file",
	}

	cmd.AddCommand(
		&cobra.Command{
			Use:   "path",
			Short: "Print the path of the config file in use",
			Args:  cobra.NoArgs,
			RunE: func(*cobra.Command, []string) error {
				path, err := o.findConfig()
				if err != nil {
					return err
				}

				_, _ = fmt.Fprintln(o.stdout, path)

				return nil
			},
		},
		&cobra.Command{
			Use:   "verify",
			Short: "Validate the config file against the JSON Schema",
			Args:  cobra.NoArgs,
			RunE: func(*cobra.Command, []string) error {
				path, err := o.findConfig()
				if err != nil {
					return err
				}

				cfg := config.NewDefault()
				if err := config.LoadFile(path, cfg); err != nil {
					return exitcodes.New(exitcodes.Failure, err)
				}

				if _, err := syntaxOptions(cfg); err != nil {
					return exitcodes.New(exitcodes.Failure, err)
				}

				return nil
			},
		},
	)

	return cmd
}

// findConfig returns the config file chosen by the global flags, or exit code 6 if there is none.
func (o *rootOptions) findConfig() (string, error) {
	if o.noConfig {
		return "", exitcodes.New(exitcodes.NoConfigFileDetected, errNoConfig)
	}

	if o.configPath != "" {
		if _, err := os.Stat(o.configPath); err != nil {
			return "", exitcodes.New(exitcodes.Failure, err)
		}

		return o.configPath, nil
	}

	wd, err := os.Getwd()
	if err != nil {
		return "", exitcodes.New(exitcodes.Failure, err)
	}

	path, err := config.Find(wd)
	if err != nil {
		return "", exitcodes.New(exitcodes.Failure, err)
	}

	if path == "" {
		return "", exitcodes.New(exitcodes.NoConfigFileDetected, errNoConfig)
	}

	return path, nil
}
