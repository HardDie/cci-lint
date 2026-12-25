package printers

import (
	"cmp"
	"encoding/json"
	"io"
	"net/url"
	"path"
	"runtime"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/standards"
)

const (
	sarifVersion   = "2.1.0"
	sarifSchemaURI = "https://json.schemastore.org/sarif-2.1.0.json"
	sarifToolName  = "cci-lint"
	sarifToolURI   = "https://github.com/HardDie/cci-lint"
)

const (
	sarifLevelError   = "error"
	sarifLevelWarning = "warning"
	sarifLevelNote    = "note"
)

// The types follow https://docs.oasis-open.org/sarif/sarif/v2.1.0/, as far as GitHub code scanning uses it.
type sarifLog struct {
	Version string     `json:"version"`
	Schema  string     `json:"$schema"`
	Runs    []sarifRun `json:"runs"`
}

// sarifRun has no columnKind: our columns count bytes, and SARIF has no name for that.
type sarifRun struct {
	Tool       sarifTool       `json:"tool"`
	Taxonomies []sarifTaxonomy `json:"taxonomies,omitempty"`
	Results    []sarifResult   `json:"results"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name           string      `json:"name"`
	Version        string      `json:"version,omitempty"`
	InformationURI string      `json:"informationUri"`
	Rules          []sarifRule `json:"rules"`
	// SupportedTaxonomies refers to the taxonomies of the run.
	SupportedTaxonomies []sarifComponentRef `json:"supportedTaxonomies,omitempty"`
}

// sarifTaxonomy is a coding standard. It has only the rules that results name, and so is not
// "comprehensive"; "cci-lint standards coverage" prints the whole map.
type sarifTaxonomy struct {
	Name             string       `json:"name"`
	Version          string       `json:"version,omitempty"`
	Organization     string       `json:"organization"`
	InformationURI   string       `json:"informationUri"`
	ShortDescription sarifMessage `json:"shortDescription"`
	Taxa             []sarifTaxon `json:"taxa,omitempty"`
}

type sarifTaxon struct {
	ID               string       `json:"id"`
	ShortDescription sarifMessage `json:"shortDescription"`
}

// sarifTaxonRef refers to a taxon by its ID and its index in the taxonomy.
type sarifTaxonRef struct {
	ID            string            `json:"id"`
	Index         int               `json:"index"`
	ToolComponent sarifComponentRef `json:"toolComponent"`
}

// sarifComponentRef refers to a taxonomy by its name and its index in the run.
type sarifComponentRef struct {
	Name  string `json:"name"`
	Index int    `json:"index"`
}

type sarifRule struct {
	ID               string       `json:"id"`
	ShortDescription sarifMessage `json:"shortDescription"`
	FullDescription  sarifMessage `json:"fullDescription"`
	HelpURI          string       `json:"helpUri,omitempty"`
	Help             sarifMessage `json:"help"`
}

// sarifResult has no partialFingerprints: GitHub's upload action computes them from the sources.
type sarifResult struct {
	RuleID    string          `json:"ruleId"`
	RuleIndex int             `json:"ruleIndex"`
	Level     string          `json:"level"`
	Message   sarifMessage    `json:"message"`
	Locations []sarifLocation `json:"locations,omitempty"`
	Taxa      []sarifTaxonRef `json:"taxa,omitempty"`
}

type sarifMessage struct {
	Text string `json:"text"`
}

type sarifLocation struct {
	PhysicalLocation sarifPhysicalLocation `json:"physicalLocation"`
}

type sarifPhysicalLocation struct {
	ArtifactLocation sarifArtifactLocation `json:"artifactLocation"`
	Region           sarifRegion           `json:"region"`
}

type sarifArtifactLocation struct {
	URI string `json:"uri"`
}

type sarifRegion struct {
	StartLine   int `json:"startLine"`
	StartColumn int `json:"startColumn,omitempty"`
}

// PrintSarif writes issues as a SARIF 2.1.0 log with one run, on one line.
func PrintSarif(w io.Writer, issues []result.Issue, info ToolInfo) error {
	rules, index := sarifRules(issues, info.Linters)
	taxonomies, supported, taxa := sarifTaxonomies(issues, info.Standards)
	results := make([]sarifResult, 0, len(issues))

	for i := range issues {
		issue := &issues[i]

		var refs []sarifTaxonRef

		for _, r := range issue.Rules {
			if ref, ok := taxa[sarifTaxonKey{r.Standard, r.ID}]; ok {
				refs = append(refs, ref)
			}
		}

		results = append(results, sarifResult{
			RuleID:    issue.FromLinter,
			RuleIndex: index[issue.FromLinter],
			Level:     sarifLevel(issue.Severity),
			// GitHub ignores taxa, so the text names the rules too.
			Message:   sarifMessage{Text: issue.TextWithRules()},
			Locations: sarifLocations(issue.Pos, runtime.GOOS == "windows"),
			Taxa:      refs,
		})
	}

	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)

	return enc.Encode(sarifLog{
		Version: sarifVersion,
		Schema:  sarifSchemaURI,
		Runs: []sarifRun{{
			Tool: sarifTool{Driver: sarifDriver{
				Name:           sarifToolName,
				Version:        info.Version,
				InformationURI: sarifToolURI,
				Rules:          rules,

				SupportedTaxonomies: supported,
			}},
			Taxonomies: taxonomies,
			Results:    results,
		}},
	})
}

// sarifRules returns a rule per linter that ran or has issues, sorted by name, and the index of each.
func sarifRules(issues []result.Issue, linters []LinterInfo) ([]sarifRule, map[string]int) {
	index := map[string]int{}
	rules := make([]sarifRule, 0, len(linters))

	add := func(l LinterInfo) {
		if _, ok := index[l.Name]; ok {
			return
		}

		index[l.Name] = 0
		// GitHub wants all three texts.
		desc := sarifMessage{Text: cmp.Or(l.Desc, l.Name)}
		help := desc

		if l.URL != "" {
			help.Text += "\n\n" + l.URL
		}

		rules = append(rules, sarifRule{
			ID: l.Name, ShortDescription: desc, FullDescription: desc, HelpURI: l.URL, Help: help,
		})
	}

	for _, l := range linters {
		add(l)
	}

	for i := range issues {
		add(LinterInfo{Name: issues[i].FromLinter})
	}

	slices.SortFunc(rules, func(a, b sarifRule) int { return cmp.Compare(a.ID, b.ID) })

	for i := range rules {
		index[rules[i].ID] = i
	}

	return rules, index
}

type sarifTaxonKey struct{ standard, rule string }

// sarifTaxonomies returns a taxonomy per standard with the rules that issues name, in the order
// of the coverage map, the references to the taxonomies, and those to the rules.
func sarifTaxonomies(
	issues []result.Issue, active []*standards.Standard,
) ([]sarifTaxonomy, []sarifComponentRef, map[sarifTaxonKey]sarifTaxonRef) {
	named := map[sarifTaxonKey]bool{}

	for i := range issues {
		for _, r := range issues[i].Rules {
			named[sarifTaxonKey{r.Standard, r.ID}] = true
		}
	}

	var (
		taxonomies []sarifTaxonomy
		components []sarifComponentRef
		taxa       = map[sarifTaxonKey]sarifTaxonRef{}
	)

	for i, s := range active {
		component := sarifComponentRef{Name: s.Name, Index: i}
		taxonomy := sarifTaxonomy{
			Name: s.Name, Version: s.Version, Organization: s.Organization, InformationURI: s.URL,
			ShortDescription: sarifMessage{Text: s.Title},
		}

		for _, r := range s.Rules {
			key := sarifTaxonKey{s.Name, r.ID}
			if !named[key] {
				continue
			}

			taxa[key] = sarifTaxonRef{ID: r.ID, Index: len(taxonomy.Taxa), ToolComponent: component}
			taxonomy.Taxa = append(taxonomy.Taxa, sarifTaxon{ID: r.ID, ShortDescription: sarifMessage{Text: r.Title}})
		}

		taxonomies = append(taxonomies, taxonomy)
		components = append(components, component)
	}

	return taxonomies, components, taxa
}

// sarifLevel maps a severity, which may be any word from the config, to a level that GitHub shows.
// Unknown and empty ones are warnings, the default of SARIF: errors fail GitHub's check of a pull request.
func sarifLevel(severity string) string {
	switch strings.ToLower(severity) {
	case "error", "fatal", "critical", "blocker", "high":
		return sarifLevelError
	case "note", "none", "info", "information", "remark", "hint", "style", "minor", "low":
		return sarifLevelNote
	default: // also "performance" and "portability"
		return sarifLevelWarning
	}
}

func sarifLocations(pos result.Position, windows bool) []sarifLocation {
	if pos.Filename == "" {
		return nil
	}

	region := sarifRegion{StartLine: 1}
	if pos.Line > 0 {
		region = sarifRegion{StartLine: pos.Line, StartColumn: max(0, pos.Column)}
	}

	return []sarifLocation{{PhysicalLocation: sarifPhysicalLocation{
		ArtifactLocation: sarifArtifactLocation{URI: sarifURI(pos.Filename, windows)},
		Region:           region,
	}}}
}

// sarifURI returns a relative URI for a relative path and a file:// URI for an absolute one.
func sarifURI(name string, windows bool) string {
	name = sarifSlashPath(name, windows)

	switch {
	case windows && strings.HasPrefix(name, "//"): // UNC: the server is the host
		return "file:" + sarifEscapePath(name)
	case windows && sarifHasDrive(name):
		return "file:///" + name[:2] + sarifEscapePath(name[2:])
	case strings.HasPrefix(name, "/"):
		return "file://" + sarifEscapePath(name)
	default:
		return sarifEscapePath(name)
	}
}

// sarifSlashPath cleans a path and gives it forward slashes. On other systems than Windows
// a backslash is a normal character of a file name.
func sarifSlashPath(name string, windows bool) string {
	if !windows {
		return path.Clean(name)
	}

	name = strings.ReplaceAll(name, `\`, "/")
	// The prefix of long paths: \\?\C:\dir or \\?\UNC\server\share.
	if rest, ok := strings.CutPrefix(name, "//?/"); ok {
		name = rest
		if share, ok := strings.CutPrefix(rest, "UNC/"); ok {
			name = "//" + share
		}
	}

	if strings.HasPrefix(name, "//") {
		return "/" + path.Clean(name)
	}

	return path.Clean(name)
}

// sarifHasDrive tells if a path with forward slashes starts with a drive and a root, like "C:/".
func sarifHasDrive(name string) bool {
	if len(name) < 3 || name[1] != ':' || name[2] != '/' {
		return false
	}

	c := name[0] | 0x20 // lower case

	return c >= 'a' && c <= 'z'
}

func sarifEscapePath(name string) string {
	parts := strings.Split(name, "/")
	for i, p := range parts {
		// A colon in the first part of a relative URI would end a scheme.
		parts[i] = strings.ReplaceAll(url.PathEscape(p), ":", "%3A")
	}

	return strings.Join(parts, "/")
}
