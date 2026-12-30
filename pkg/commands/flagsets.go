package commands

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/pflag"

	"github.com/HardDie/cci-lint/pkg/config"
)

// lintersFlags are shared by "run" and "linters".
type lintersFlags struct {
	defaultGroup string
	enable       []string
	disable      []string
}

func (f *lintersFlags) register(fs *pflag.FlagSet) {
	fs.StringVar(&f.defaultGroup, "default", "", "Default set of linters: standard, fast, all, none")
	fs.StringSliceVarP(&f.enable, "enable", "E", nil, "Enable linters (added to linters.enable)")
	fs.StringSliceVarP(&f.disable, "disable", "D", nil, "Disable linters (added to linters.disable)")
}

// apply overrides the config with flags the user actually set.
func (f *lintersFlags) apply(fs *pflag.FlagSet, cfg *config.Config) {
	if fs.Changed("default") {
		cfg.Linters.Default = f.defaultGroup
	}

	if fs.Changed("enable") {
		cfg.Linters.Disable = without(cfg.Linters.Disable, f.enable)
		cfg.Linters.Enable = append(cfg.Linters.Enable, f.enable...)
	}

	if fs.Changed("disable") {
		// A linter named by both flags stays an error.
		cfg.Linters.Enable = slices.DeleteFunc(cfg.Linters.Enable, func(name string) bool {
			return slices.Contains(f.disable, name) && !slices.Contains(f.enable, name)
		})
		cfg.Linters.Disable = append(cfg.Linters.Disable, f.disable...)
	}
}

func without(names, drop []string) []string {
	return slices.DeleteFunc(names, func(name string) bool { return slices.Contains(drop, name) })
}

// outputFlags are the flags for "output" in the config.
type outputFlags struct {
	config.Output
}

func (f *outputFlags) register(fs *pflag.FlagSet) {
	for _, format := range f.Formats.Paths() {
		fs.StringVar(format.Path, "output."+format.Name+".path", "", "Write "+format.Name+" to stdout, stderr or a file")
	}

	fs.BoolVar(&f.Formats.JUnitXML.Extended, "output.junit-xml.extended", false, "Add the file and the line of each issue as attributes")
	fs.BoolVar(&f.ShowStats, "show-stats", false, "Print the number of issues per linter to stderr")
	fs.BoolVar(&f.ShowTiming, "show-timing", false, "Print the time that each linter took to stderr")
}

// apply overrides the config with flags the user actually set.
func (f *outputFlags) apply(fs *pflag.FlagSet, cfg *config.Config) {
	target := cfg.Output.Formats.Paths()

	for i, format := range f.Formats.Paths() {
		if fs.Changed("output." + format.Name + ".path") {
			*target[i].Path = *format.Path
		}
	}

	if fs.Changed("output.junit-xml.extended") {
		cfg.Output.Formats.JUnitXML.Extended = f.Formats.JUnitXML.Extended
	}

	if fs.Changed("show-stats") {
		cfg.Output.ShowStats = f.ShowStats
	}

	if fs.Changed("show-timing") {
		cfg.Output.ShowTiming = f.ShowTiming
	}
}

// issuesFlags are the flags for "issues" in the config.
type issuesFlags struct {
	config.Issues
	// keepOldCode is the revision with the finished work, or empty. It is no key of the config:
	// before the work is committed, every change of old code would be an issue.
	keepOldCode string
}

const keepOldCodeFlag = "keep-old-code"

var diffFlags = []string{"new", "staged", "new-from-rev", "new-from-merge-base", "new-from-patch"}

func (f *issuesFlags) register(fs *pflag.FlagSet) {
	fs.BoolVar(&f.New, "new", false, "Report only issues in uncommitted changes, untracked files included")
	fs.BoolVar(&f.Staged, "staged", false, "Report only issues in the changes of the git index, for pre-commit hooks")
	fs.StringVar(&f.NewFromRev, "new-from-rev", "", "Report only issues in changes since this revision")
	fs.StringVar(&f.NewFromMergeBase, "new-from-merge-base", "", "Report only issues in changes since the merge base with this branch")
	fs.StringVar(&f.NewFromPatch, "new-from-patch", "", "Report only issues in the changes of this unified diff")
	fs.BoolVar(&f.WholeFiles, "whole-files", false, "With the flags above: report all issues of changed files")
	fs.StringVar(&f.keepOldCode, keepOldCodeFlag, "",
		"With --new-from-merge-base or --new-from-rev: also report changes since the last commit, or since\n"+
			"--keep-old-code=<rev>, of lines that are older than the branch")
	fs.Lookup(keepOldCodeFlag).NoOptDefVal = "HEAD"
	fs.BoolVar(&f.Fix, "fix", false, "Make the changes that linters and formatters suggest")
	fs.IntVar(&f.MaxPerLinter, "max-issues-per-linter", 0, "Most issues of one linter (0 = all)")
	fs.IntVar(&f.MaxSame, "max-same-issues", 0, "Most issues with the same text (0 = all)")
	fs.BoolVar(&f.UniqByLine, "uniq-by-line", false, "Report one issue per line")
}

// apply overrides the config with flags the user actually set. A diff mode replaces the one of the config.
func (f *issuesFlags) apply(fs *pflag.FlagSet, cfg *config.Config, wd string) error {
	var modes []string

	for _, name := range diffFlags {
		if fs.Changed(name) {
			modes = append(modes, "--"+name)
		}
	}

	if len(modes) > 1 {
		return fmt.Errorf("%s can't be used together", strings.Join(modes, " and "))
	}

	if len(modes) > 0 {
		cfg.Issues.ClearDiffMode()
		cfg.Issues.New, cfg.Issues.Staged = f.New, f.Staged
		cfg.Issues.NewFromRev, cfg.Issues.NewFromMergeBase = f.NewFromRev, f.NewFromMergeBase

		// A path in the config is relative to the config, one from a flag is not.
		if cfg.Issues.NewFromPatch = f.NewFromPatch; f.NewFromPatch != "" && !filepath.IsAbs(f.NewFromPatch) {
			cfg.Issues.NewFromPatch = filepath.Join(wd, f.NewFromPatch)
		}
	}

	for name, set := range map[string]func(){
		"whole-files":           func() { cfg.Issues.WholeFiles = f.WholeFiles },
		"fix":                   func() { cfg.Issues.Fix = f.Fix },
		"max-issues-per-linter": func() { cfg.Issues.MaxPerLinter = f.MaxPerLinter },
		"max-same-issues":       func() { cfg.Issues.MaxSame = f.MaxSame },
		"uniq-by-line":          func() { cfg.Issues.UniqByLine = f.UniqByLine },
	} {
		if fs.Changed(name) {
			set()
		}
	}

	if !fs.Changed(keepOldCodeFlag) {
		return nil
	}

	if f.keepOldCode == "" {
		return fmt.Errorf("--%s: the revision is empty", keepOldCodeFlag)
	}

	if cfg.Issues.NewFromRev == "" && cfg.Issues.NewFromMergeBase == "" {
		return fmt.Errorf("--%s needs --new-from-merge-base or --new-from-rev, which tell what code is old", keepOldCodeFlag)
	}

	return nil
}
