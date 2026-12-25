// Package commands implements the cci-lint command line.
package commands

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/HardDie/cci-lint/pkg/ccformatters"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
	"github.com/HardDie/cci-lint/pkg/lint/lintersdb"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/tools"
)

// BuildInfo describes the binary; it is filled at link time or from Go build info.
type BuildInfo struct {
	GoVersion string
	Version   string
	Commit    string
	Date      string
}

type rootOptions struct {
	configPath string
	noConfig   bool
	verbose    bool

	info   BuildInfo
	stdout io.Writer
	stderr io.Writer

	// Tests replace these.
	linters      lintersdb.Builder
	loadManifest func() (*tools.Manifest, error)
	formatters   ccformatters.Builder // nil means the built-in ones
}

// Execute runs the command line with the process arguments and returns the exit code.
func Execute(info BuildInfo) int {
	return Run(os.Args[1:], os.Stdout, os.Stderr, info)
}

// Run runs the command line with explicit arguments and writers; used by tests.
func Run(args []string, stdout, stderr io.Writer, info BuildInfo) int {
	o := &rootOptions{
		info: info, stdout: stdout, stderr: stderr,
		linters: lintersdb.NewLinterBuilder(), loadManifest: tools.LoadManifest,
	}

	return o.run(args)
}

func (o *rootOptions) run(args []string) int {
	root := newRootCommand(o)
	root.SetArgs(args)
	root.SetOut(o.stdout)
	root.SetErr(o.stderr)

	return exitCode(root.Execute(), o.stderr)
}

func newRootCommand(o *rootOptions) *cobra.Command {
	root := &cobra.Command{
		Use:           "cci-lint",
		Short:         "Fast linters runner for C and C++.",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	pf := root.PersistentFlags()
	pf.StringVarP(&o.configPath, "config", "c", "", "Path to the config file (default: search upward for .cci-lint.yml)")
	pf.BoolVar(&o.noConfig, "no-config", false, "Ignore config files and use defaults")
	pf.BoolVarP(&o.verbose, "verbose", "v", false, "Print debug and info logs")

	root.AddCommand(
		newRunCommand(o),
		newFmtCommand(o),
		newLintersCommand(o),
		newFormattersCommand(o),
		newStandardsCommand(o),
		newDoctorCommand(o),
		newConfigCommand(o),
		newCompdbCommand(o),
		newCustomCommand(o),
		newCacheCommand(o),
		newVersionCommand(o),
		newDebugCommand(o),
	)

	return root
}

func (o *rootOptions) log() logutils.Log {
	return logutils.NewStderrLog(o.stderr, o.verbose)
}

// loadConfig reads the config chosen by the global flags; errors map to exit code 3.
func (o *rootOptions) loadConfig() (*config.Config, string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, "", exitcodes.New(exitcodes.Failure, err)
	}

	cfg, err := config.Load(config.LoadOptions{Path: o.configPath, NoConfig: o.noConfig, Dir: wd})
	if err != nil {
		return nil, "", exitcodes.New(exitcodes.Failure, err)
	}

	return cfg, wd, nil
}

// newManager returns the registry with the built-in linters and the plugins of the config.
func (o *rootOptions) newManager(cfg *config.Config) (*lintersdb.Manager, error) {
	return lintersdb.NewManager(cfg, o.linters, lintersdb.NewPluginBuilder())
}

func exitCode(err error, stderr io.Writer) int {
	if err == nil {
		return exitcodes.Success
	}

	var exitErr *exitcodes.ExitError
	if errors.As(err, &exitErr) {
		if exitErr.Err != nil {
			_, _ = fmt.Fprintf(stderr, "Error: %v\n", exitErr.Err)
		}

		return exitErr.Code
	}

	_, _ = fmt.Fprintf(stderr, "Error: %v\n", err)

	return exitcodes.Failure
}
