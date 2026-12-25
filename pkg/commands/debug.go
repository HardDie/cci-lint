package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
	"github.com/HardDie/cci-lint/pkg/fsutils"
	"github.com/HardDie/cci-lint/pkg/parsestats"
)

// newDebugCommand holds hidden developer commands; they are not a stable interface.
func newDebugCommand(o *rootOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:    "debug",
		Short:  "Developer tools (unstable)",
		Hidden: true,
	}

	cmd.AddCommand(newDebugParseCommand(o))

	return cmd
}

type debugParseOptions struct {
	headerLang string
	live       bool
	out        string
	format     string
	headerPath []string
	exclude    []string
	macros     []string
	known      []string
	macroSets  []string
	split      bool
	guess      bool
	define     []string
	undefine   []string
	top        int
}

func newDebugParseCommand(o *rootOptions) *cobra.Command {
	var opts debugParseOptions

	cmd := &cobra.Command{
		Use:   "parse [paths...]",
		Short: "Parse files with tree-sitter and report ERROR/MISSING nodes and parse time",
		RunE: func(_ *cobra.Command, args []string) error {
			return o.debugParse(opts, args)
		},
	}

	fs := cmd.Flags()
	fs.StringVar(&opts.headerLang, "h-lang", "c", "Grammar for .h files: c or c++")
	fs.BoolVar(&opts.live, "live", false, "Also parse with #if 0 code blanked")
	fs.StringVarP(&opts.out, "out", "o", "", "Write per-file results to this file")
	fs.StringVar(&opts.format, "format", "", "Per-file format: json or csv (default: from --out extension, else json)")
	fs.StringArrayVar(&opts.headerPath, "h-lang-path", nil, "REGEX=LANG: grammar for .h files whose path matches; first match wins")
	fs.StringArrayVar(&opts.exclude, "exclude", nil, "Skip files whose path matches this regex")
	fs.StringArrayVar(&opts.macros, "macro", nil, "Expand NAME, NAME=BODY or NAME(a,b)=BODY before parsing")
	fs.StringArrayVar(&opts.known, "known-macro", nil, "Entry of run.macros.known, e.g. ALIGN16(x)=x")
	fs.StringArrayVar(&opts.macroSets, "macro-set", nil, "Built-in macro set: "+strings.Join(ccsyntax.MacroSets(), ", "))
	fs.BoolVar(&opts.split, "split-conditionals", false, "Keep one branch of conditionals that cut through a statement")
	fs.BoolVar(&opts.guess, "guess-macros", false, "Guess unknown macros where the file does not parse, as run does")
	fs.StringArrayVarP(&opts.define, "define", "D", nil, "Defined macro, NAME or NAME=VALUE, to choose that branch")
	fs.StringArrayVarP(&opts.undefine, "undefine", "U", nil, "Undefined macro")
	fs.IntVar(&opts.top, "top", 0, "Also list the N worst files")

	return cmd
}

func (o *rootOptions) debugParse(opts debugParseOptions, args []string) error {
	hl, err := ccsyntax.ParseLanguage(opts.headerLang)
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	format := opts.format
	if format == "" {
		format = "json"
		if strings.EqualFold(filepath.Ext(opts.out), ".csv") {
			format = "csv"
		}
	}

	if format != "json" && format != "csv" {
		return exitcodes.New(exitcodes.Failure, fmt.Errorf("unknown format %q, want json or csv", format))
	}

	wd, err := os.Getwd()
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	src, err := fsutils.FindSources(wd, args, fsutils.Options{})
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	popts, exclude, err := opts.parseOptions(hl)
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	results := make([]parsestats.File, 0, len(src.Files))
	skipped := 0

	for _, p := range src.Files {
		name := p
		if r, err := filepath.Rel(wd, p); err == nil {
			name = r
		}

		if excluded(filepath.ToSlash(name), exclude) {
			skipped++
			continue
		}

		results = append(results, parsestats.AnalyzeFile(p, name, popts))
	}

	summary := parsestats.Summarize(results, popts)
	summary.FilesExcluded = skipped

	if opts.out != "" {
		if err := writeParseResults(opts.out, format, summary, results); err != nil {
			return exitcodes.New(exitcodes.Failure, err)
		}
	}

	if err := parsestats.WriteText(o.stdout, summary); err != nil {
		return err
	}

	return parsestats.WriteTop(o.stdout, results, opts.top)
}

func (opts debugParseOptions) parseOptions(hl ccsyntax.Language) (parsestats.Options, []*regexp.Regexp, error) {
	popts := parsestats.Options{HeaderLang: hl, Live: opts.live}

	for _, spec := range opts.headerPath {
		r, err := parsestats.ParseHeaderRule(spec)
		if err != nil {
			return popts, nil, err
		}

		popts.HeaderRules = append(popts.HeaderRules, r)
	}

	for _, spec := range opts.macros {
		m, err := parsestats.ParseMacro(spec)
		if err != nil {
			return popts, nil, err
		}

		popts.Macros = append(popts.Macros, m)
	}

	var err error
	if popts.Syntax, err = opts.syntaxOptions(); err != nil {
		return popts, nil, err
	}

	exclude := make([]*regexp.Regexp, 0, len(opts.exclude))

	for _, spec := range opts.exclude {
		re, err := regexp.Compile(spec)
		if err != nil {
			return popts, nil, fmt.Errorf("exclude %q: %w", spec, err)
		}

		exclude = append(exclude, re)
	}

	return popts, exclude, nil
}

func (opts debugParseOptions) syntaxOptions() (ccsyntax.Options, error) {
	var macros []ccsyntax.Macro

	for _, name := range opts.macroSets {
		set, err := ccsyntax.MacroSet(name)
		if err != nil {
			return ccsyntax.Options{}, err
		}

		macros = append(macros, set...)
	}

	for _, spec := range opts.known {
		m, err := ccsyntax.ParseMacro(spec)
		if err != nil {
			return ccsyntax.Options{}, err
		}

		macros = append(macros, m)
	}

	defines := ccsyntax.Defines{}

	for _, d := range opts.define {
		name, value, ok := strings.Cut(d, "=")
		if !ok {
			value = "1"
		}

		defines[name] = &value
	}

	for _, name := range opts.undefine {
		defines[name] = nil
	}

	return ccsyntax.Options{
		Macros: ccsyntax.NewMacroTable(macros...), SplitConditionals: opts.split, Defines: defines, GuessMacros: opts.guess,
	}, nil
}

func excluded(name string, res []*regexp.Regexp) bool {
	for _, re := range res {
		if re.MatchString(name) {
			return true
		}
	}

	return false
}

func writeParseResults(path, format string, s parsestats.Summary, files []parsestats.File) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}

	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()

	if format == "csv" {
		return parsestats.WriteCSV(f, files)
	}

	return parsestats.WriteJSON(f, parsestats.Report{Summary: s, Files: files})
}
