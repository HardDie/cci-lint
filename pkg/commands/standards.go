package commands

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/HardDie/cci-lint/pkg/exitcodes"
	"github.com/HardDie/cci-lint/pkg/standards"
)

const (
	formatText     = "text"
	formatJSON     = "json"
	formatMarkdown = "markdown"
)

func newStandardsCommand(o *rootOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "standards",
		Short: "Show which rules of coding standards are checked",
		Args:  cobra.NoArgs,
	}

	cmd.AddCommand(newStandardsListCommand(o), newStandardsCoverageCommand(o))

	return cmd
}

func newStandardsListCommand(o *rootOptions) *cobra.Command {
	var format string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the coding standards with the number of checked rules",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			if err := checkFormat(format); err != nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			var all []*standards.Standard

			for _, name := range standards.Names() {
				s, err := standards.Load(name)
				if err != nil {
					return exitcodes.New(exitcodes.Failure, err)
				}

				all = append(all, s)
			}

			return printStandards(o.stdout, all, format)
		},
	}

	registerFormat(cmd, &format)

	return cmd
}

func newStandardsCoverageCommand(o *rootOptions) *cobra.Command {
	var (
		format string
		filter standards.Filter
	)

	cmd := &cobra.Command{
		Use:   "coverage <name>",
		Short: "Print each rule of a coding standard with its checks",
		Long: "Print each rule of a coding standard with the checks for it, and the rules left for manual review.\n" +
			"The counts at the end are about all rules, also with a filter.",
		Example: "  cci-lint standards coverage cert-c --status none\n" +
			"  cci-lint standards coverage misra-c-2012 --format markdown > coverage.md",
		ValidArgs: standards.Names(),
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("want the name of one standard: %s", strings.Join(standards.Names(), ", "))
			}

			return nil
		},
		RunE: func(_ *cobra.Command, args []string) error {
			if err := printCoverage(o.stdout, args[0], filter, format); err != nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			return nil
		},
	}

	registerFormat(cmd, &format)
	cmd.Flags().StringSliceVar(&filter.Coverage, "status", nil, "Show only rules with this coverage: full, partial, none")
	cmd.Flags().StringSliceVar(&filter.Category, "category", nil, "Show only rules of this category of the standard")

	return cmd
}

func registerFormat(cmd *cobra.Command, format *string) {
	cmd.Flags().StringVar(format, "format", formatText, "Output format: text, json, markdown")
}

func checkFormat(format string) error {
	if !slices.Contains([]string{formatText, formatJSON, formatMarkdown}, format) {
		return fmt.Errorf("unknown format %q, want one of text, json, markdown", format)
	}

	return nil
}

func printCoverage(w io.Writer, name string, filter standards.Filter, format string) error {
	if err := checkFormat(format); err != nil {
		return err
	}

	s, err := standards.Load(name)
	if err != nil {
		return err
	}

	report, err := standards.NewReport(s, filter)
	if err != nil {
		return err
	}

	switch format {
	case formatJSON:
		return report.WriteJSON(w)
	case formatMarkdown:
		return report.WriteMarkdown(w, 1)
	default:
		return report.WriteText(w)
	}
}

type standardInfo struct {
	Name    string           `json:"name"`
	Title   string           `json:"title"`
	Rules   standards.Counts `json:"rules"`
	Presets []string         `json:"presets"`
}

func printStandards(w io.Writer, all []*standards.Standard, format string) error {
	infos := make([]standardInfo, 0, len(all))
	rows := make([][]string, 0, len(all))

	for _, s := range all {
		c := s.Count("")
		infos = append(infos, standardInfo{Name: s.Name, Title: s.Title, Rules: c, Presets: s.Presets})
		rows = append(rows, []string{
			s.Name, s.Title, fmt.Sprint(c.Full), fmt.Sprint(c.Partial), fmt.Sprint(c.None), strings.Join(s.Presets, ", "),
		})
	}

	header := []string{"Name", "Title", "Full", "Partial", "None", "Presets"}

	switch format {
	case formatJSON:
		return standards.WriteIndentedJSON(w, struct {
			Standards []standardInfo `json:"standards"`
		}{infos})
	case formatMarkdown:
		standards.WriteMarkdownTable(w, header, rows)
		return nil
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, err := fmt.Fprintln(tw, strings.ToUpper(strings.Join(header, "\t")))
	errs := []error{err}

	for _, row := range rows {
		_, err := fmt.Fprintln(tw, strings.Join(row, "\t"))
		errs = append(errs, err)
	}

	return errors.Join(append(errs, tw.Flush())...)
}
