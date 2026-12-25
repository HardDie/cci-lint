package printers

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/result"
)

var sample = []result.Issue{
	{FromLinter: "line-length", Text: "too long", Pos: result.Position{Filename: "a.c", Line: 3, Column: 1}},
	{FromLinter: "other", Text: "no column", Severity: "warning", Pos: result.Position{Filename: "b.h", Line: 7}},
}

func TestPrintText(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintText(&buf, sample))

	assert.Equal(t, "a.c:3:1: too long (line-length)\nb.h:7: no column (other)\n", buf.String())
}

func TestPrintJSON(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintJSON(&buf, sample))

	assert.JSONEq(t, `{"Issues":[
		{"FromLinter":"line-length","Text":"too long","Pos":{"Filename":"a.c","Line":3,"Column":1}},
		{"FromLinter":"other","Text":"no column","Severity":"warning","Pos":{"Filename":"b.h","Line":7,"Column":0}}
	]}`, buf.String())
}

func TestPrintJSON_NoIssues(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintJSON(&buf, nil))
	assert.JSONEq(t, `{"Issues":[]}`, buf.String())
}

func TestPrinter_DefaultIsTextToStdout(t *testing.T) {
	var out, errOut bytes.Buffer
	require.NoError(t, NewPrinter(config.Formats{}, ToolInfo{}, &out, &errOut, t.TempDir()).Print(sample[:1]))

	assert.Equal(t, "a.c:3:1: too long (line-length)\n", out.String())
	assert.Empty(t, errOut.String())
}

func TestPrinter_Destinations(t *testing.T) {
	wd := t.TempDir()

	var out, errOut bytes.Buffer

	formats := config.Formats{
		Text: config.SimpleFormat{Path: config.OutStderr},
		JSON: config.SimpleFormat{Path: "reports/out.json"},
	}
	require.NoError(t, NewPrinter(formats, ToolInfo{}, &out, &errOut, wd).Print(sample[:1]))

	assert.Empty(t, out.String())
	assert.Equal(t, "a.c:3:1: too long (line-length)\n", errOut.String())

	data, err := os.ReadFile(filepath.Join(wd, "reports", "out.json"))
	require.NoError(t, err)
	assert.Contains(t, string(data), `"FromLinter":"line-length"`)
}

func TestPrinter_BadPath(t *testing.T) {
	wd := t.TempDir()
	blocker := filepath.Join(wd, "file")
	require.NoError(t, os.WriteFile(blocker, nil, 0o600))

	formats := config.Formats{JSON: config.SimpleFormat{Path: filepath.Join(blocker, "out.json")}}
	err := NewPrinter(formats, ToolInfo{}, &bytes.Buffer{}, &bytes.Buffer{}, wd).Print(sample)
	require.Error(t, err)
}
