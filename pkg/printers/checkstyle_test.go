package printers

import (
	"bytes"
	"encoding/xml"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/result"
)

// checkstyleAwkward is input that is hard to escape; the junit and teamcity tests use it too.
var checkstyleAwkward = []result.Issue{
	{FromLinter: "line-length", Text: "too long", Pos: result.Position{Filename: "src/z.c", Line: 3, Column: 1}},
	{
		FromLinter: "cppcheck", Severity: "style", Text: "quotes \" ' <a & b> [x] | ]]> end",
		Pos: result.Position{Filename: "src/a.c", Line: 9, Column: 2},
	},
	{
		FromLinter: "cppcheck", Severity: "warning", Text: "first\nsecond\r\nthird\ttab",
		Pos: result.Position{Filename: "src/a.c", Line: 7},
	},
	{
		FromLinter: "cppcheck", Severity: "warning", Text: "same place",
		Pos: result.Position{Filename: "src/a.c", Line: 7},
	},
	{
		FromLinter: "typecheck", Severity: "error", Text: "bell \a, nul \x00, bad \xff\xfe, \uFFFF",
		Pos: result.Position{Filename: "src/файл & 'co'.h"},
	},
	{
		FromLinter: "misspell", Severity: "strange", Text: "привет 😀",
		Pos: result.Position{Filename: "src/z.c", Line: 1, Column: 5},
	},
}

// checkstyleGolden compares got with a file in testdata; UPDATE_GOLDEN=1 rewrites the file.
func checkstyleGolden(t *testing.T, name string, got []byte) {
	t.Helper()

	path := filepath.Join("testdata", name)
	if os.Getenv("UPDATE_GOLDEN") != "" {
		require.NoError(t, os.WriteFile(path, got, 0o600))
	}

	want, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, string(want), string(got))
}

func TestPrintCheckstyle(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintCheckstyle(&buf, checkstyleAwkward))
	checkstyleGolden(t, "checkstyle.xml", buf.Bytes())

	var doc checkstyleDoc
	require.NoError(t, xml.Unmarshal(buf.Bytes(), &doc))
	require.Len(t, doc.Files, 3)

	assert.Equal(t, "src/a.c", doc.Files[0].Name)
	assert.Equal(t, "src/z.c", doc.Files[1].Name)
	assert.Equal(t, "src/файл & 'co'.h", doc.Files[2].Name)

	require.Len(t, doc.Files[0].Errors, 3)
	assert.Equal(t, checkstyleErrorXML{
		Column: 2, Line: 9, Message: checkstyleAwkward[1].Text, Severity: "info", Source: "cppcheck",
	}, doc.Files[0].Errors[0])
	assert.Equal(t, checkstyleAwkward[2].Text, doc.Files[0].Errors[1].Message)
	assert.Equal(t, "bell \uFFFD, nul \uFFFD, bad \uFFFD\uFFFD, \uFFFD", doc.Files[2].Errors[0].Message)
}

func TestPrintCheckstyle_NoIssues(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintCheckstyle(&buf, nil))

	assert.Equal(t, xml.Header+"<checkstyle version=\"5.0\"></checkstyle>\n", buf.String())
}

func TestCheckstyleSeverity(t *testing.T) {
	for in, want := range map[string]string{
		"": "error", "error": "error", "ignore": "ignore", "info": "info", "Warning": "warning",
		"note": "info", "information": "info", "style": "info", "portability": "warning",
		"fatal error": "error", "strange": "error",
	} {
		assert.Equal(t, want, checkstyleSeverity(in), in)
	}
}

func TestCheckstylePath(t *testing.T) {
	assert.Equal(t, "src/sub/a.c", checkstylePath(filepath.Join("src", "sub", "a.c")))
}
