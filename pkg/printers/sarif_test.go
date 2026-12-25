package printers

import (
	"bytes"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/result"
)

// sarifAwkward is shared with the Code Climate tests. The paths are valid on every OS.
var sarifAwkward = []result.Issue{
	{FromLinter: "line-length", Text: "too long", Severity: "error", Pos: result.Position{Filename: "src/a.c", Line: 3, Column: 81}},
	{FromLinter: "naming", Text: `name "größe" isn't <ok> & 'fine'`, Pos: result.Position{Filename: "src/dir with space/größe#1.c", Line: 7}},
	{FromLinter: "naming", Text: "first\nsecond\tline\r\n", Severity: "style", Pos: result.Position{Filename: "./100%/c++.h", Line: 2, Column: 1}},
	{FromLinter: "typecheck", Text: "bad byte \xff here", Severity: "@odd", Pos: result.Position{Filename: "a.c"}},
	{FromLinter: "line-length", Text: "too long", Severity: "warning", Pos: result.Position{Filename: "src/a.c", Line: 9, Column: 81}},
}

// sarifGolden compares JSON, indented for reading, with a golden file.
// UPDATE_GOLDEN=1 rewrites the file.
func sarifGolden(t *testing.T, name string, got []byte) {
	t.Helper()

	var buf bytes.Buffer
	require.NoError(t, json.Indent(&buf, got, "", "  "))

	p := filepath.Join("testdata", name)
	if os.Getenv("UPDATE_GOLDEN") != "" {
		require.NoError(t, os.WriteFile(p, buf.Bytes(), 0o600))
	}

	want, err := os.ReadFile(p)
	require.NoError(t, err)
	assert.Equal(t, string(want), buf.String())
}

func TestPrintSarif(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintSarif(&buf, sarifAwkward, ToolInfo{
		Version: "v0.1.0",
		Linters: []LinterInfo{
			{Name: "whitespace", Desc: "Finds trailing whitespace"},
			{Name: "line-length", Desc: "Checks the length of lines", URL: "https://example.com/line-length"},
			{Name: "line-length", Desc: "twice"},
		},
	}))

	sarifGolden(t, "sarif.json", buf.Bytes())
}

func TestPrintSarif_NoIssues(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintSarif(&buf, nil, ToolInfo{}))

	sarifGolden(t, "sarif_empty.json", buf.Bytes())
}

func TestSarifLevel(t *testing.T) {
	for severity, want := range map[string]string{
		"error": "error", "Error": "error", "fatal": "error", "critical": "error",
		"warning": "warning", "performance": "warning", "portability": "warning", "": "warning", "whatever": "warning",
		"note": "note", "info": "note", "information": "note", "style": "note", "remark": "note", "none": "note",
	} {
		assert.Equal(t, want, sarifLevel(severity), severity)
	}
}

func TestSarifLocations(t *testing.T) {
	assert.Nil(t, sarifLocations(result.Position{Line: 3}, false))

	for _, tt := range []struct {
		line, column int
		want         sarifRegion
	}{
		{3, 5, sarifRegion{StartLine: 3, StartColumn: 5}},
		{3, 0, sarifRegion{StartLine: 3}},
		{0, 0, sarifRegion{StartLine: 1}},
		{0, 5, sarifRegion{StartLine: 1}},
		{-1, -1, sarifRegion{StartLine: 1}},
		{3, -1, sarifRegion{StartLine: 3}},
	} {
		got := sarifLocations(result.Position{Filename: "a.c", Line: tt.line, Column: tt.column}, false)
		require.Len(t, got, 1)
		assert.Equal(t, tt.want, got[0].PhysicalLocation.Region)
	}
}

func TestSarifURI(t *testing.T) {
	for _, tt := range []struct {
		name    string
		windows bool
		want    string
	}{
		{"src/a.c", false, "src/a.c"},
		{"./src//a.c", false, "src/a.c"},
		{"../a.c", false, "../a.c"},
		{"a b#c?d%20.c", false, "a%20b%23c%3Fd%2520.c"},
		{"größe.c", false, "gr%C3%B6%C3%9Fe.c"},
		{"bad\xff.c", false, "bad%FF.c"},
		{"c++/[x].h", false, "c++/%5Bx%5D.h"},
		{"c:x/a.c", false, "c%3Ax/a.c"},
		{`a\b.c`, false, "a%5Cb.c"},
		{"/usr/my inc/a.h", false, "file:///usr/my%20inc/a.h"},
		{"//usr/a.h", false, "file:///usr/a.h"},

		{`src\a.c`, true, "src/a.c"},
		{`.\src\a b.c`, true, "src/a%20b.c"},
		{`..\a.c`, true, "../a.c"},
		{`C:\my src\a#.c`, true, "file:///C:/my%20src/a%23.c"},
		{"d:/src/a.c", true, "file:///d:/src/a.c"},
		{`\\server\share\größe.c`, true, "file://server/share/gr%C3%B6%C3%9Fe.c"},
		{`\\?\C:\src\a.c`, true, "file:///C:/src/a.c"},
		{`\\?\UNC\server\share\a.c`, true, "file://server/share/a.c"},
	} {
		got := sarifURI(tt.name, tt.windows)
		assert.Equal(t, tt.want, got, tt.name)

		_, err := url.Parse(got)
		require.NoError(t, err, tt.name)
	}
}
