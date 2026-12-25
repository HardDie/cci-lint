package printers

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/result"
)

func TestPrintCodeClimate(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintCodeClimate(&buf, sarifAwkward))

	sarifGolden(t, "codeclimate.json", buf.Bytes())
}

func TestPrintCodeClimate_NoIssues(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintCodeClimate(&buf, nil))
	assert.Equal(t, "[]\n", buf.String())
}

func TestCodeClimateFingerprint(t *testing.T) {
	fingerprints := func(issues ...result.Issue) []string {
		var buf bytes.Buffer
		require.NoError(t, PrintCodeClimate(&buf, issues))

		var entries []codeClimateIssue
		require.NoError(t, json.Unmarshal(buf.Bytes(), &entries))

		var res []string
		for _, e := range entries {
			res = append(res, e.Fingerprint)
		}

		return res
	}
	issue := func(linter, file, text string, line int) result.Issue {
		return result.Issue{FromLinter: linter, Text: text, Pos: result.Position{Filename: file, Line: line}}
	}

	before := fingerprints(issue("l", "a.c", "x", 1), issue("l", "a.c", "x", 5))
	moved := fingerprints(issue("l", "a.c", "x", 11), issue("l", "a.c", "x", 15))
	assert.Equal(t, before, moved, "lines do not matter")
	assert.NotEqual(t, before[0], before[1], "equal issues differ")

	all := fingerprints(
		issue("l", "a.c", "x", 1), issue("l", "a.c", "x", 1), issue("m", "a.c", "x", 1),
		issue("l", "b.c", "x", 1), issue("l", "a.c", "y", 1), issue("l", "a.cx", "", 1), issue("la", ".c", "x", 1),
	)
	unique := map[string]bool{}

	for _, f := range all {
		unique[f] = true
	}

	assert.Len(t, unique, len(all))
}

func TestCodeClimatePath(t *testing.T) {
	for _, tt := range []struct {
		name    string
		windows bool
		want    string
	}{
		{"", false, ""},
		{"./src/a b#.c", false, "src/a b#.c"},
		{`a\b.c`, false, `a\b.c`},
		{"/usr/a.h", false, "/usr/a.h"},
		{`.\src\a.c`, true, "src/a.c"},
		{`C:\src\a.c`, true, "C:/src/a.c"},
		{`\\server\share\a.c`, true, "//server/share/a.c"},
	} {
		assert.Equal(t, tt.want, codeClimatePath(tt.name, tt.windows), tt.name)
	}
}

func TestCodeClimateSeverity(t *testing.T) {
	for severity, want := range map[string]string{
		"blocker": "blocker", "fatal": "blocker",
		"critical": "critical", "error": "critical", "ERROR": "critical",
		"major": "major", "warning": "major", "performance": "major", "": "major", "whatever": "major",
		"minor": "minor", "note": "minor", "style": "minor",
		"info": "info", "information": "info", "remark": "info",
	} {
		assert.Equal(t, want, codeClimateSeverity(severity), severity)
	}
}
