package standards

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var sample = &Standard{
	Name: "std", Title: "The Standard", Label: "STD", Organization: "Org", URL: "https://example.com", Version: "1",
	Presets: []string{"std"},
	Rules: []Rule{
		{ID: "1.1", Title: "one | <a_b>", Category: "Required", Coverage: Full, Checks: []string{"x:a*", "y"}},
		{ID: "1.2", Title: "two", Category: "Advisory", Coverage: None, Note: "Read the\n docs."},
		{ID: "2.1", Title: "three", Category: "Required", Coverage: Partial, Checks: []string{"y"}, Note: "Not in macros."},
	},
}

func newTestReport(t *testing.T, f Filter) *Report {
	t.Helper()

	r, err := NewReport(sample, f)
	require.NoError(t, err)

	return r
}

func TestReport_Text(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, newTestReport(t, Filter{}).WriteText(&buf))
	assert.Equal(t, `The Standard
https://example.com

Rules with checks:
RULE  CATEGORY  COVERAGE  CHECKS  TITLE
1.1   Required  full      x:a*    one | <a_b>
                          y
2.1   Required  partial   y       three. Not in macros.

Rules without checks, for manual review:
RULE  CATEGORY  TITLE
1.2   Advisory  two. Read the docs.

All rules of the standard by coverage:
CATEGORY  FULL  PARTIAL  NONE  TOTAL
Required  1     1        0     2
Advisory  0     0        1     1
all       1     1        1     3

`+disclaimer+"\n", buf.String())
}

func TestReport_Markdown(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, newTestReport(t, Filter{}).WriteMarkdown(&buf, 2))
	assert.Equal(t, `## The Standard

<https://example.com>

`+disclaimer+`

### Summary

| Category | Full | Partial | None | Total |
|---|---|---|---|---|
| Required | 1 | 1 | 0 | 2 |
| Advisory | 0 | 0 | 1 | 1 |
| all | 1 | 1 | 1 | 3 |

### Rules with checks

| Rule | Category | Coverage | Checks | Title |
|---|---|---|---|---|
| 1.1 | Required | full | `+"`x:a*`, `y`"+` | one \| &lt;a\_b&gt; |
| 2.1 | Required | partial | `+"`y`"+` | three. Not in macros. |

### Rules without checks, for manual review

| Rule | Category | Title |
|---|---|---|
| 1.2 | Advisory | two. Read the docs. |
`, buf.String())
}

func TestReport_JSON(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, newTestReport(t, Filter{Coverage: []string{"none", "partial"}}).WriteJSON(&buf))
	assert.JSONEq(t, `{
  "name": "std", "title": "The Standard", "version": "1", "organization": "Org", "url": "https://example.com",
  "presets": ["std"],
  "summary": {"full": 1, "partial": 1, "none": 1, "total": 3, "categories": [
    {"category": "Required", "full": 1, "partial": 1, "none": 0, "total": 2},
    {"category": "Advisory", "full": 0, "partial": 0, "none": 1, "total": 1}
  ]},
  "rules": [
    {"id": "1.2", "title": "two", "category": "Advisory", "coverage": "none", "checks": [], "note": "Read the\n docs."},
    {"id": "2.1", "title": "three", "category": "Required", "coverage": "partial", "checks": ["y"], "note": "Not in macros."}
  ],
  "note": "`+disclaimer+`"
}`, buf.String())
}

func TestReport_Filter(t *testing.T) {
	for _, tt := range []struct {
		filter Filter
		want   []string
	}{
		{Filter{}, []string{"1.1", "2.1", "1.2"}},
		{Filter{Coverage: []string{"FULL", " none"}}, []string{"1.1", "1.2"}},
		{Filter{Category: []string{"required"}}, []string{"1.1", "2.1"}},
		{Filter{Coverage: []string{"none"}, Category: []string{"required"}}, nil},
	} {
		r := newTestReport(t, tt.filter)

		var ids []string
		for _, rule := range append(r.covered, r.manual...) {
			ids = append(ids, rule.ID)
		}

		assert.Equal(t, tt.want, ids)
	}

	_, err := NewReport(sample, Filter{Coverage: []string{"some"}})
	require.EqualError(t, err, `unknown status "some", want one of full, partial, none`)

	_, err = NewReport(sample, Filter{Category: []string{"x"}})
	require.EqualError(t, err, `unknown category "x", want one of Required, Advisory`)

	var buf bytes.Buffer
	require.NoError(t, newTestReport(t, Filter{Coverage: []string{"none"}, Category: []string{"required"}}).WriteText(&buf))
	assert.Contains(t, buf.String(), "\nNo rules to show.\n")
}
