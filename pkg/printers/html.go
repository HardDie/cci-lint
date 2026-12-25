package printers

import (
	"bufio"
	"cmp"
	_ "embed"
	"html/template"
	"io"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/HardDie/cci-lint/pkg/result"
)

const (
	// htmlOpenLimit is the number of issues up to which the files start unfolded.
	htmlOpenLimit = 100
	// htmlSourceLimit cuts source lines, in runes: one line of a generated file can be megabytes long.
	htmlSourceLimit = 300
)

//go:embed html.tmpl
var htmlSource string

var htmlTemplate = template.Must(template.New("html").Parse(htmlSource))

type htmlPage struct {
	Version    string
	Ran        int
	Total      int
	Open       bool
	Linters    []htmlTotal
	Severities []htmlTotal
	Files      []*htmlFile
}

// htmlTotal is a row of a totals table; URL and Desc are for linters only.
type htmlTotal struct {
	Name  string
	Desc  string
	URL   string
	Class string
	Count int
}

type htmlFile struct {
	Name   string
	Issues []htmlIssue
}

type htmlIssue struct {
	Pos      string
	Linter   htmlTotal
	Severity string
	Class    string
	Text     string
	Source   string
}

// PrintHTML writes a self-contained page: it has no scripts and loads nothing.
// readLine returns a line of a source file; nil leaves the source lines out.
func PrintHTML(
	w io.Writer, issues []result.Issue, info ToolInfo, readLine func(file string, line int) (string, bool),
) error {
	bw := bufio.NewWriter(w)

	if err := htmlTemplate.Execute(bw, newHTMLPage(issues, info, readLine)); err != nil {
		return err
	}

	return bw.Flush()
}

func newHTMLPage(
	issues []result.Issue, info ToolInfo, readLine func(file string, line int) (string, bool),
) htmlPage {
	page := htmlPage{
		Version: htmlText(info.Version),
		Ran:     len(info.Linters),
		Total:   len(issues),
		Open:    len(issues) <= htmlOpenLimit,
	}

	known := make(map[string]LinterInfo, len(info.Linters))
	for _, l := range info.Linters {
		known[l.Name] = l
	}

	files := map[string]*htmlFile{}
	linters := map[string]int{}
	severities := map[string]int{}

	for _, i := range issues {
		file, ok := files[i.Pos.Filename]
		if !ok {
			file = &htmlFile{Name: htmlText(i.Pos.Filename)}
			files[i.Pos.Filename] = file
			page.Files = append(page.Files, file)
		}

		linters[i.FromLinter]++
		severities[i.Severity]++

		file.Issues = append(file.Issues, htmlIssue{
			Pos:      htmlPosition(i.Pos),
			Linter:   htmlLinter(i.FromLinter, known),
			Severity: htmlText(i.Severity),
			Class:    htmlSeverityClass(i.Severity),
			Text:     htmlText(i.TextWithRules()),
			Source:   htmlSourceLine(i.Pos, readLine),
		})
	}

	page.Linters = htmlLinterTotals(linters, known)
	page.Severities = htmlSeverityTotals(severities)

	return page
}

func htmlLinter(name string, known map[string]LinterInfo) htmlTotal {
	return htmlTotal{Name: htmlText(name), Desc: htmlText(known[name].Desc), URL: htmlURL(known[name].URL)}
}

// htmlLinterTotals puts the linters with the most issues first.
func htmlLinterTotals(counts map[string]int, known map[string]LinterInfo) []htmlTotal {
	totals := make([]htmlTotal, 0, len(counts))

	for name, count := range counts {
		total := htmlLinter(name, known)
		total.Count = count
		totals = append(totals, total)
	}

	slices.SortFunc(totals, func(a, b htmlTotal) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Name, b.Name))
	})

	return totals
}

// htmlSeverityTotals puts the worst severity first and issues without one last.
// It returns nil if no issue has a severity: the table would only repeat the total.
func htmlSeverityTotals(counts map[string]int) []htmlTotal {
	if len(counts) == 1 && counts[""] > 0 {
		return nil
	}

	totals := make([]htmlTotal, 0, len(counts))
	for name, count := range counts {
		totals = append(totals, htmlTotal{Name: htmlText(name), Class: htmlSeverityClass(name), Count: count})
	}

	rank := func(t htmlTotal) int {
		switch {
		case t.Name == "":
			return 3
		case t.Class == "error":
			return 0
		case t.Class == "warning":
			return 1
		default:
			return 2
		}
	}

	slices.SortFunc(totals, func(a, b htmlTotal) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(a.Name, b.Name))
	})

	return totals
}

// htmlSeverityClass returns the CSS class; severities are free text in the config.
func htmlSeverityClass(severity string) string {
	switch strings.ToLower(severity) {
	case "error", "fatal", "critical", "blocker", "high":
		return "error"
	case "warning", "major", "medium":
		return "warning"
	default:
		return "other"
	}
}

// htmlPosition returns "line:col", "line", or "" for an issue about the whole file.
func htmlPosition(pos result.Position) string {
	switch {
	case pos.Line <= 0:
		return ""
	case pos.Column <= 0:
		return strconv.Itoa(pos.Line)
	default:
		return strconv.Itoa(pos.Line) + ":" + strconv.Itoa(pos.Column)
	}
}

// htmlURL returns the URL if it is a web address, else "".
func htmlURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}

	return raw
}

func htmlSourceLine(pos result.Position, readLine func(file string, line int) (string, bool)) string {
	if readLine == nil || pos.Filename == "" || pos.Line <= 0 {
		return ""
	}

	line, ok := readLine(pos.Filename, pos.Line)
	if !ok {
		return ""
	}

	// Cut by bytes first, so that the work does not depend on the length of the line.
	line = strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
	cut := len(line) > htmlSourceLimit*utf8.UTFMax

	if cut {
		line = line[:htmlSourceLimit*utf8.UTFMax]
	}

	if runes := []rune(line); len(runes) > htmlSourceLimit {
		line, cut = string(runes[:htmlSourceLimit]), true
	}

	line = htmlText(line)
	if cut {
		line += "…"
	}

	return line
}

// htmlText makes the text valid UTF-8, as the page says it is; the template does the escaping.
func htmlText(s string) string { return strings.ToValidUTF8(s, "\uFFFD") }
