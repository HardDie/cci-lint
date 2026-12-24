package processors

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
)

// lines returns "file:line linter" for each issue.
func lines(issues []result.Issue) string {
	var res []string
	for _, i := range issues {
		res = append(res, filepath.Base(i.Pos.Filename)+":"+string(rune('0'+i.Pos.Line))+" "+i.FromLinter)
	}

	return strings.Join(res, ", ")
}

func TestExclusions(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "old"), 0o750))

	a, b := filepath.Join(dir, "a.c"), filepath.Join(dir, "old", "b.c")
	require.NoError(t, os.WriteFile(a, []byte("int a;\r\nASSERT(x);\n"), 0o600))

	in := func() []result.Issue {
		return []result.Issue{
			issue(a, 1, 1, "x"), issue(a, 2, 1, "x"), issue(a, 2, 1, "y"), issue(b, 1, 1, "x"), issue(b, 9, 1, "y"),
		}
	}

	rule := func(m config.IssueMatch) config.Exclusions {
		return config.Exclusions{Rules: []config.ExclusionRule{{IssueMatch: m}}, WarnUnused: true}
	}

	for name, tt := range map[string]struct {
		cfg  config.Exclusions
		want string
		log  string
	}{
		"none":   {config.Exclusions{}, "a.c:1 x, a.c:2 x, a.c:2 y, b.c:1 x, b.c:9 y", ""},
		"paths":  {config.Exclusions{Paths: []string{"^old/"}}, "a.c:1 x, a.c:2 x, a.c:2 y", ""},
		"linter": {rule(config.IssueMatch{Linters: []string{"x"}, Path: `\.c$`}), "a.c:2 y, b.c:9 y", ""},
		"except": {rule(config.IssueMatch{Linters: []string{"x"}, PathExcept: "^old/"}), "a.c:2 y, b.c:1 x, b.c:9 y", ""},
		"source": {rule(config.IssueMatch{Source: `^ASSERT.*;$`, Text: "t"}), "a.c:1 x, b.c:1 x, b.c:9 y", ""},
		"text":   {rule(config.IssueMatch{Path: "a", Text: "nope"}), "a.c:1 x, a.c:2 x, a.c:2 y, b.c:1 x, b.c:9 y", "rule #1 matches no issue"},
		"unused": {
			config.Exclusions{
				Paths: []string{"^old/", "^new/"}, WarnUnused: true,
				Rules: []config.ExclusionRule{{IssueMatch: config.IssueMatch{Path: "^old/", Linters: []string{"y"}}}},
			},
			"a.c:1 x, a.c:2 x, a.c:2 y", `"^new/" matches no issue`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			var log bytes.Buffer

			p, err := NewExclusions(tt.cfg, dir, logutils.NewStderrLog(&log, false))
			require.NoError(t, err)

			got, err := p.Process(in())
			require.NoError(t, err)
			assert.Equal(t, tt.want, lines(got))

			if tt.log == "" {
				assert.Empty(t, log.String())
				return
			}

			assert.Contains(t, log.String(), tt.log)
			assert.Equal(t, 1, strings.Count(log.String(), "\n"))
		})
	}
}

func TestBadRegexes(t *testing.T) {
	bad := config.IssueMatch{Text: "("}

	_, err := NewExclusions(config.Exclusions{Paths: []string{"("}}, "", nil)
	require.Error(t, err)
	_, err = NewExclusions(config.Exclusions{Rules: []config.ExclusionRule{{IssueMatch: bad}}}, "", nil)
	require.Error(t, err)
	_, err = NewSeverity(config.Severity{Rules: []config.SeverityRule{{IssueMatch: bad}}}, "")
	require.Error(t, err)
}

func TestSeverity(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Severity{Default: "error", Rules: []config.SeverityRule{
		{IssueMatch: config.IssueMatch{Linters: []string{"x"}}, Severity: "info"},
		{IssueMatch: config.IssueMatch{Linters: []string{"x", "y"}}, Severity: config.SeverityLinter},
	}}

	in := []result.Issue{
		issue(filepath.Join(dir, "a.c"), 1, 1, "x"), issue(filepath.Join(dir, "a.c"), 1, 1, "y"), issue(filepath.Join(dir, "a.c"), 1, 1, "z"),
	}
	in[1].Severity = "warning"

	severities := func(cfg config.Severity) []string {
		p, err := NewSeverity(cfg, dir)
		require.NoError(t, err)

		got, err := p.Process(append([]result.Issue(nil), in...))
		require.NoError(t, err)

		var res []string
		for _, i := range got {
			res = append(res, i.Severity)
		}

		return res
	}

	assert.Equal(t, []string{"info", "warning", "error"}, severities(cfg))
	assert.Equal(t, []string{"", "warning", ""}, severities(config.NewDefault().Severity))
}

func TestUniqByLine(t *testing.T) {
	in := []result.Issue{
		issue("a.c", 1, 1, "x"), issue("a.c", 1, 2, "y"), issue("a.c", 1, 3, "z"), issue("a.c", 2, 1, "y"), issue("b.c", 1, 1, "y"),
	}
	in[1].Severity, in[2].Severity = "error", "error"

	got, err := NewUniqByLine().Process(in)
	require.NoError(t, err)
	assert.Equal(t, "a.c:1 y, a.c:2 y, b.c:1 y", lines(got))
}

func TestLimits(t *testing.T) {
	in := func() []result.Issue {
		res := []result.Issue{
			issue("a.c", 1, 1, "x"), issue("a.c", 2, 1, "x"), issue("a.c", 3, 1, "y"), issue("a.c", 4, 1, "x"), issue("a.c", 5, 1, "x"),
		}
		res[4].Text = "other"

		return res
	}

	for _, tt := range []struct {
		limit func(int, logutils.Log) *Limit
		max   int
		want  string
		log   string
	}{
		{NewMaxPerLinter, 0, "a.c:1 x, a.c:2 x, a.c:3 y, a.c:4 x, a.c:5 x", ""},
		{NewMaxPerLinter, 2, "a.c:1 x, a.c:2 x, a.c:3 y", "2 more issues are hidden by issues.max-issues-per-linter: 2"},
		{NewMaxSame, 1, "a.c:1 x, a.c:3 y, a.c:5 x", "use --max-same-issues=0 to see all"},
		{NewMaxSame, 3, "a.c:1 x, a.c:2 x, a.c:3 y, a.c:4 x, a.c:5 x", ""},
	} {
		var log bytes.Buffer

		got, err := tt.limit(tt.max, logutils.NewStderrLog(&log, false)).Process(in())
		require.NoError(t, err)
		assert.Equal(t, tt.want, lines(got))

		if tt.log == "" {
			assert.Empty(t, log.String())
		} else {
			assert.Contains(t, log.String(), tt.log)
		}
	}
}
