package standards

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"text/tabwriter"
)

// disclaimer ends every report: a map says what is checked, and no more (see ADR 011).
const disclaimer = "This is what cci-lint checks, and no statement of compliance: " +
	"code without issues can still break these rules."

// Filter chooses rules of a report; an empty list takes all.
type Filter struct {
	Coverage []string
	Category []string
}

// Report is the coverage map of a standard for people and for scripts.
type Report struct {
	standard *Standard
	// covered and manual are the chosen rules with and without checks.
	covered, manual []Rule
}

// NewReport returns the report about the rules of s that filter chooses.
func NewReport(s *Standard, filter Filter) (*Report, error) {
	coverages, err := known("status", filter.Coverage, []string{string(Full), string(Partial), string(None)})
	if err != nil {
		return nil, err
	}

	categories, err := known("category", filter.Category, s.categories())
	if err != nil {
		return nil, err
	}

	res := &Report{standard: s}

	for _, r := range s.Rules {
		switch {
		case !slices.Contains(coverages, string(r.Coverage)) || !slices.Contains(categories, r.Category):
		case r.Coverage == None:
			res.manual = append(res.manual, r)
		default:
			res.covered = append(res.covered, r)
		}
	}

	return res, nil
}

// known returns the values of all that names ask for in any case, or all of them without names.
func known(what string, names, all []string) ([]string, error) {
	if len(names) == 0 {
		return all, nil
	}

	var res []string

	for _, name := range names {
		i := slices.IndexFunc(all, func(v string) bool { return strings.EqualFold(v, strings.TrimSpace(name)) })
		if i < 0 {
			return nil, fmt.Errorf("unknown %s %q, want one of %s", what, name, strings.Join(all, ", "))
		}

		res = append(res, all[i])
	}

	return res, nil
}

// categories returns the categories of the rules in the order of the map.
func (s *Standard) categories() []string {
	var res []string

	for _, r := range s.Rules {
		if !slices.Contains(res, r.Category) {
			res = append(res, r.Category)
		}
	}

	return res
}

// Counts are numbers of rules by coverage.
type Counts struct {
	Full    int `json:"full"`
	Partial int `json:"partial"`
	None    int `json:"none"`
	Total   int `json:"total"`
}

// Count counts the rules of a category, or all rules if it is empty.
func (s *Standard) Count(category string) Counts {
	var res Counts

	for _, r := range s.Rules {
		if category != "" && r.Category != category {
			continue
		}

		res.Total++

		switch r.Coverage {
		case Full:
			res.Full++
		case Partial:
			res.Partial++
		case None:
			res.None++
		}
	}

	return res
}

type jsonReport struct {
	Name         string      `json:"name"`
	Title        string      `json:"title"`
	Version      string      `json:"version"`
	Organization string      `json:"organization"`
	URL          string      `json:"url"`
	Presets      []string    `json:"presets"`
	Summary      jsonSummary `json:"summary"`
	Rules        []jsonRule  `json:"rules"`
	Note         string      `json:"note"`
}

// jsonSummary is about all rules of the standard, also if a filter left some out.
type jsonSummary struct {
	Counts

	Categories []jsonCategory `json:"categories"`
}

type jsonCategory struct {
	Category string `json:"category"`
	Counts
}

type jsonRule struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Category string   `json:"category"`
	Coverage Coverage `json:"coverage"`
	Checks   []string `json:"checks"`
	Note     string   `json:"note,omitempty"`
}

// WriteJSON writes the report as one JSON object, with the rules in the order of the map.
func (r *Report) WriteJSON(w io.Writer) error {
	s := r.standard
	doc := jsonReport{
		Name: s.Name, Title: s.Title, Version: s.Version, Organization: s.Organization, URL: s.URL,
		Presets: s.Presets, Note: disclaimer,
		Summary: jsonSummary{Counts: s.Count(""), Categories: []jsonCategory{}},
		Rules:   []jsonRule{},
	}

	for _, c := range s.categories() {
		doc.Summary.Categories = append(doc.Summary.Categories, jsonCategory{Category: c, Counts: s.Count(c)})
	}

	chosen := map[string]bool{}
	for _, rule := range slices.Concat(r.covered, r.manual) {
		chosen[rule.ID] = true
	}

	for _, rule := range s.Rules {
		if chosen[rule.ID] {
			doc.Rules = append(doc.Rules, jsonRule{
				ID: rule.ID, Title: rule.Title, Category: rule.Category, Coverage: rule.Coverage,
				Checks: append([]string{}, rule.Checks...), Note: rule.Note,
			})
		}
	}

	return WriteIndentedJSON(w, doc)
}

// WriteIndentedJSON writes v for people and scripts alike.
func WriteIndentedJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")

	return enc.Encode(v)
}

// WriteText writes the report as tables for a terminal. A rule with several checks takes several lines.
func (r *Report) WriteText(w io.Writer) error {
	var b strings.Builder

	fmt.Fprintf(&b, "%s\n%s\n", r.standard.Title, r.standard.URL)

	if len(r.covered)+len(r.manual) == 0 {
		b.WriteString("\nNo rules to show.\n")
	}

	if len(r.covered) > 0 {
		b.WriteString("\nRules with checks:\n")

		rows := [][]string{{"RULE", "CATEGORY", "COVERAGE", "CHECKS", "TITLE"}}

		for _, rule := range r.covered {
			rows = append(rows, []string{rule.ID, rule.Category, string(rule.Coverage), rule.Checks[0], textTitle(rule)})

			for _, check := range rule.Checks[1:] {
				rows = append(rows, []string{"", "", "", check, ""})
			}
		}

		writeColumns(&b, rows)
	}

	if len(r.manual) > 0 {
		b.WriteString("\nRules without checks, for manual review:\n")

		rows := [][]string{{"RULE", "CATEGORY", "TITLE"}}
		for _, rule := range r.manual {
			rows = append(rows, []string{rule.ID, rule.Category, textTitle(rule)})
		}

		writeColumns(&b, rows)
	}

	b.WriteString("\nAll rules of the standard by coverage:\n")
	writeColumns(&b, append([][]string{{"CATEGORY", "FULL", "PARTIAL", "NONE", "TOTAL"}}, r.standard.summary()...))
	b.WriteString("\n" + disclaimer + "\n")

	_, err := io.WriteString(w, b.String())

	return err
}

// WriteMarkdown writes the report with a heading of the given level, for documents of an audit.
func (r *Report) WriteMarkdown(w io.Writer, level int) error {
	var (
		b       strings.Builder
		heading = strings.Repeat("#", level)
	)

	fmt.Fprintf(&b, "%s %s\n\n<%s>\n\n%s\n", heading, r.standard.Title, r.standard.URL, disclaimer)

	fmt.Fprintf(&b, "\n%s# Summary\n\n", heading)
	WriteMarkdownTable(&b, []string{"Category", "Full", "Partial", "None", "Total"}, r.standard.summary())

	if len(r.covered) > 0 {
		var rows [][]string

		for _, rule := range r.covered {
			checks := make([]string, len(rule.Checks))
			for i, check := range rule.Checks {
				checks[i] = "`" + check + "`"
			}

			rows = append(rows, []string{
				rule.ID, rule.Category, string(rule.Coverage), strings.Join(checks, ", "), markdownTitle(rule),
			})
		}

		fmt.Fprintf(&b, "\n%s# Rules with checks\n\n", heading)
		WriteMarkdownTable(&b, []string{"Rule", "Category", "Coverage", "Checks", "Title"}, rows)
	}

	if len(r.manual) > 0 {
		var rows [][]string
		for _, rule := range r.manual {
			rows = append(rows, []string{rule.ID, rule.Category, markdownTitle(rule)})
		}

		fmt.Fprintf(&b, "\n%s# Rules without checks, for manual review\n\n", heading)
		WriteMarkdownTable(&b, []string{"Rule", "Category", "Title"}, rows)
	}

	_, err := io.WriteString(w, b.String())

	return err
}

// summary returns a row of counts per category and one for all.
func (s *Standard) summary() [][]string {
	var res [][]string

	add := func(name string, c Counts) {
		res = append(res, []string{
			name, fmt.Sprint(c.Full), fmt.Sprint(c.Partial), fmt.Sprint(c.None), fmt.Sprint(c.Total),
		})
	}

	for _, c := range s.categories() {
		add(c, s.Count(c))
	}

	add("all", s.Count(""))

	return res
}

// textTitle returns the title with the note behind it. Notes are sentences.
func textTitle(r Rule) string {
	if r.Note == "" {
		return r.Title
	}

	return r.Title + ". " + strings.Join(strings.Fields(r.Note), " ")
}

// writeColumns aligns the cells of rows. No line ends with spaces.
func writeColumns(b *strings.Builder, rows [][]string) {
	var table strings.Builder

	tw := tabwriter.NewWriter(&table, 0, 0, 2, ' ', 0)
	for _, row := range rows {
		_, _ = fmt.Fprintln(tw, strings.Join(row, "\t"))
	}

	_ = tw.Flush()

	for line := range strings.Lines(table.String()) {
		b.WriteString(strings.TrimRight(line, " \n") + "\n")
	}
}

var markdownText = strings.NewReplacer(
	`\`, `\\`, "`", "\\`", "*", `\*`, "_", `\_`, "<", "&lt;", ">", "&gt;", "[", `\[`, "]", `\]`, "#", `\#`,
)

func markdownTitle(r Rule) string { return markdownText.Replace(textTitle(r)) }

// WriteMarkdownTable writes a table. The cells are Markdown, but may have "|" and line endings.
func WriteMarkdownTable(w io.Writer, header []string, rows [][]string) {
	line := func(cells []string) {
		for _, c := range cells {
			c = cmp.Or(strings.Join(strings.Fields(c), " "), " ")
			_, _ = fmt.Fprintf(w, "| %s ", strings.ReplaceAll(c, "|", `\|`))
		}

		_, _ = fmt.Fprintln(w, "|")
	}

	line(header)
	_, _ = fmt.Fprintln(w, strings.Repeat("|---", len(header))+"|")

	for _, row := range rows {
		line(row)
	}
}
