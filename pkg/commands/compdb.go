package commands

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/HardDie/cci-lint/pkg/config"
)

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

func addAbsoluteFlag(cmd *cobra.Command, absolute *bool) {
	cmd.Flags().BoolVar(absolute, "absolute", false,
		"Write absolute paths, for clangd and other tools that need them; the file then works only in this directory")
}

// compDBRoot returns the directory whose files get relative paths in a database, or "" for none.
//
// It is the directory of the config, if that is around the working directory, or the working
// directory. The config is not read: it may be broken, and that must not lose the records of a build.
func (o *rootOptions) compDBRoot(absolute bool) (string, error) {
	if absolute {
		return "", nil
	}

	wd, err := os.Getwd()
	if err != nil || o.noConfig {
		return wd, err
	}

	path := o.configPath
	if path == "" {
		path, err = config.Find(wd)
	} else {
		path, err = filepath.Abs(path)
	}

	if err != nil || path == "" {
		return wd, err
	}

	dir := filepath.Dir(path)

	rel, err := filepath.Rel(dir, wd)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return wd, nil //nolint:nilerr // a config elsewhere, also on another drive
	}

	return dir, nil
}
