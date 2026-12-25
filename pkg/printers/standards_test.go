package printers

import (
	"bytes"
	"encoding/json"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/standards"
)

var (
	ruleA = result.Rule{Standard: "a", ID: "EXP33-C", Label: "A EXP33-C"}
	ruleB = result.Rule{Standard: "b", ID: "10.4", Label: "B:2012 10.4"}

	twoStandards = []*standards.Standard{
		{
			Name: "a", Title: "Standard A", Label: "A", Organization: "Org A", URL: "https://example.com/a", Version: "2016",
			Rules: []standards.Rule{
				{ID: "ARR30-C", Title: "never named"}, {ID: "EXP33-C", Title: "read only set <values>"}, {ID: "STR31-C", Title: "room for strings"},
			},
		},
		{
			Name: "b", Title: "Standard B", Label: "B:2012", Organization: "Org B", URL: "https://example.com/b",
			Rules: []standards.Rule{{ID: "10.4", Title: "same types"}},
		},
		{Name: "c", Title: "Standard C", Label: "C", Organization: "Org C", URL: "https://example.com/c"},
	}
)

func withRules(rules ...result.Rule) []result.Issue {
	return []result.Issue{{
		FromLinter: "clang-tidy", Text: "x is not set (some-check)",
		Pos: result.Position{Filename: "src/a.c", Line: 3, Column: 5}, Rules: rules,
	}}
}

func TestPrintSarif_Standards(t *testing.T) {
	issues := append(withRules(ruleB, result.Rule{Standard: "a", ID: "STR31-C", Label: "A STR31-C"}), withRules(ruleA)...)
	issues = append(issues, withRules()...)
	issues = append(issues, withRules(result.Rule{Standard: "gone", ID: "1", Label: "GONE 1"})...)

	var buf bytes.Buffer
	require.NoError(t, PrintSarif(&buf, issues, ToolInfo{Version: "v1", Standards: twoStandards}))

	sarifGolden(t, "sarif_standards.json", buf.Bytes())
}

// Every format names the rules, and JSON has them apart from the text.
func TestRuleLabels(t *testing.T) {
	issues := withRules(ruleA, ruleB)
	info := ToolInfo{Standards: twoStandards}

	for name, tt := range map[string]struct {
		print func(w io.Writer) error
		want  string
	}{
		"text": {
			func(w io.Writer) error { return PrintText(w, issues) },
			"src/a.c:3:5: x is not set (some-check) [A EXP33-C] [B:2012 10.4] (clang-tidy)\n",
		},
		"tab": {
			func(w io.Writer) error { return PrintTab(w, issues) },
			"src/a.c:3:5  clang-tidy  x is not set (some-check) [A EXP33-C] [B:2012 10.4]\n",
		},
		"html": {
			func(w io.Writer) error {
				return PrintHTML(w, issues, info, func(string, int) (string, bool) { return "", false })
			},
			"x is not set (some-check) [A EXP33-C] [B:2012 10.4]<",
		},
		"checkstyle": {
			func(w io.Writer) error { return PrintCheckstyle(w, issues) },
			`message="x is not set (some-check) [A EXP33-C] [B:2012 10.4]"`,
		},
		"junit-xml": {
			func(w io.Writer) error { return PrintJUnitXML(w, issues, false) },
			`message="src/a.c:3:5: x is not set (some-check) [A EXP33-C] [B:2012 10.4]"`,
		},
		"code-climate": {
			func(w io.Writer) error { return PrintCodeClimate(w, issues) },
			`"description":"clang-tidy: x is not set (some-check) [A EXP33-C] [B:2012 10.4]"`,
		},
		"teamcity": {
			func(w io.Writer) error { return PrintTeamCity(w, issues, info) },
			`message='x is not set (some-check) |[A EXP33-C|] |[B:2012 10.4|]'`,
		},
		"sarif": {
			func(w io.Writer) error { return PrintSarif(w, issues, info) },
			`"message":{"text":"x is not set (some-check) [A EXP33-C] [B:2012 10.4]"}`,
		},
		"json": {
			func(w io.Writer) error { return PrintJSON(w, issues) },
			`"Rules":[{"Standard":"a","ID":"EXP33-C","Label":"A EXP33-C"},{"Standard":"b","ID":"10.4","Label":"B:2012 10.4"}]`,
		},
	} {
		var buf bytes.Buffer
		require.NoError(t, tt.print(&buf), name)
		assert.Contains(t, buf.String(), tt.want, name)
	}
}

// GitLab would show every old issue as a new one if a preset or a new coverage map changed fingerprints.
func TestCodeClimateFingerprint_Rules(t *testing.T) {
	fingerprint := func(issues []result.Issue) string {
		var buf bytes.Buffer
		require.NoError(t, PrintCodeClimate(&buf, issues))

		var entries []codeClimateIssue
		require.NoError(t, json.Unmarshal(buf.Bytes(), &entries))
		require.Len(t, entries, 1)

		return entries[0].Fingerprint
	}

	assert.Equal(t, fingerprint(withRules()), fingerprint(withRules(ruleA)))
}
