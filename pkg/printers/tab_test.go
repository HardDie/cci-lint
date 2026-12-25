package printers

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/result"
)

func TestPrintTab(t *testing.T) {
	issues := []result.Issue{
		{FromLinter: "line-length", Text: "too long", Pos: result.Position{Filename: "src/main.c", Line: 120, Column: 81}},
		{FromLinter: "x", Text: "no column", Severity: "error", Pos: result.Position{Filename: "b.h", Line: 7}},
		{FromLinter: "cppcheck", Text: "a\ttab, a\nbreak, a\r\nbreak,\va\fpage", Pos: result.Position{Filename: "b.h", Line: 8, Column: 2}},
		{FromLinter: "typecheck", Text: `<script>"тест"`, Pos: result.Position{Filename: "дом/\tä.c"}},
	}

	var buf bytes.Buffer
	require.NoError(t, PrintTab(&buf, issues))
	htmlGolden(t, "tab.golden", buf.Bytes())
}

func TestPrintTab_InvalidUTF8(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintTab(&buf, []result.Issue{
		{FromLinter: "a", Text: "bad \xff byte", Pos: result.Position{Filename: "\xfe.c", Line: 1}},
	}))
	assert.Equal(t, "\xfe.c:1  a  bad \xff byte\n", buf.String())
}

func TestPrintTab_NoIssues(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintTab(&buf, nil))
	assert.Empty(t, buf.String())
}
