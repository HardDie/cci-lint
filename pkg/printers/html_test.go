package printers

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/result"
)

// htmlGolden compares with a file in testdata; UPDATE_GOLDEN=1 rewrites it.
func htmlGolden(t *testing.T, name string, got []byte) {
	t.Helper()

	path := filepath.Join("testdata", name)
	if os.Getenv("UPDATE_GOLDEN") != "" {
		require.NoError(t, os.WriteFile(path, got, 0o600))
	}

	want, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, string(want), string(got))
}

var htmlInfo = ToolInfo{
	Version: "1.2.3 <dev>",
	Linters: []LinterInfo{
		{Name: "cppcheck", Desc: `Static analysis of C & C++ "code"`, URL: "https://cppcheck.sourceforge.io/?a=1&b=2"},
		{Name: "evil", Desc: "</style><script>alert(1)</script>", URL: "javascript:alert(1)"},
		{Name: "mail", URL: "mailto:a@example.com"},
		{Name: "quiet", URL: "https://example.com/quiet"},
	},
}

var htmlIssues = []result.Issue{
	{
		FromLinter: "cppcheck", Severity: "error", Text: `Array "buf[8]" accessed at index 8`,
		Pos: result.Position{Filename: "src/main.c", Line: 12, Column: 5},
	},
	{
		FromLinter: "evil", Severity: "warning", Text: "<script>alert('x')</script>\n\tsecond line",
		Pos: result.Position{Filename: `src/<img src=x onerror="y">.c`, Line: 3},
	},
	{FromLinter: "mail", Severity: `"><b>odd`, Text: "bad \xff byte, тест", Pos: result.Position{Filename: "дом/ä.c", Line: 1, Column: 1}},
	{FromLinter: "typecheck", Text: "whole file", Pos: result.Position{Filename: "src/main.c"}},
	{FromLinter: "cppcheck", Severity: "info", Text: "no such line", Pos: result.Position{Filename: "src/main.c", Line: 99}},
	{FromLinter: "typecheck", Text: "no file at all"},
}

func htmlReadLine(file string, line int) (string, bool) {
	switch {
	case file == "src/main.c" && line == 12:
		return "\tbuf[8] = a < b && c > d ? '\"' : 0;\r\n", true
	case line == 1:
		return "\ufeff// caf\xe9 </code></pre><script>", true
	case line <= 0:
		panic("asked for a line that can't exist")
	}

	return "", false
}

func htmlRender(t *testing.T, issues []result.Issue, info ToolInfo) string {
	t.Helper()

	var buf bytes.Buffer
	require.NoError(t, PrintHTML(&buf, issues, info, htmlReadLine))
	require.True(t, utf8.Valid(buf.Bytes()))

	return buf.String()
}

func TestPrintHTML(t *testing.T) {
	htmlGolden(t, "html.golden.html", []byte(htmlRender(t, htmlIssues, htmlInfo)))
}

func TestPrintHTML_NoIssues(t *testing.T) {
	htmlGolden(t, "html_no_issues.golden.html", []byte(htmlRender(t, nil, htmlInfo)))
	assert.Contains(t, htmlRender(t, nil, ToolInfo{}), "There is nothing to report.")
}

func TestPrintHTML_LoadsNothing(t *testing.T) {
	page := htmlRender(t, htmlIssues, htmlInfo)

	// Values are escaped, so what looks like a tag here is a tag of the page.
	assert.NotRegexp(t, `(?i)<(script|link|img|iframe|object|embed|base|form|svg|video|audio)\b`, page)
	assert.NotRegexp(t, `(?i)<[^>]*\s(src|srcset|style|on\w+)\s*=`, page)
	assert.NotRegexp(t, `(?i)@import|@font-face|url\(`, page)
	assert.Contains(t, page, `content="default-src 'none';`)

	// The only addresses are links that the reader may follow.
	for _, m := range regexp.MustCompile(`href="([^"]*)"`).FindAllStringSubmatch(page, -1) {
		assert.Equal(t, "https://cppcheck.sourceforge.io/?a=1&amp;b=2", m[1])
	}

	assert.Equal(t, strings.Count(page, "https://"), strings.Count(page, `<a href="https://`))
}

func TestPrintHTML_NoSeverities(t *testing.T) {
	page := htmlRender(t, []result.Issue{{FromLinter: "a", Text: "b", Pos: result.Position{Filename: "c.c", Line: 2}}}, ToolInfo{})

	assert.NotContains(t, page, "Severity")
	assert.Contains(t, page, "<p>1 issue in 1 file.</p>")
}

func TestPrintHTML_NilReadLine(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintHTML(&buf, htmlIssues, htmlInfo, nil))
	assert.NotContains(t, buf.String(), "<pre>")
}

func TestPrintHTML_ManyIssuesAreFolded(t *testing.T) {
	issues := make([]result.Issue, 5000)
	for i := range issues {
		issues[i] = result.Issue{FromLinter: "a", Text: "b", Pos: result.Position{Filename: fmt.Sprintf("%d.c", i%200), Line: i + 1}}
	}

	page := htmlRender(t, issues, ToolInfo{})
	assert.Equal(t, 200, strings.Count(page, "<details>"))
	assert.NotContains(t, page, "<details open>")

	assert.Contains(t, htmlRender(t, issues[:htmlOpenLimit], ToolInfo{}), "<details open>")
}

func TestHTMLSourceLine_Long(t *testing.T) {
	pos := result.Position{Filename: "a.c", Line: 1}

	for _, char := range []string{"x", "я", "😀"} {
		read := func(n int) string {
			return htmlSourceLine(pos, func(string, int) (string, bool) { return strings.Repeat(char, n), true })
		}

		assert.Equal(t, strings.Repeat(char, htmlSourceLimit), read(htmlSourceLimit))
		assert.Equal(t, strings.Repeat(char, htmlSourceLimit)+"…", read(htmlSourceLimit+1))
		assert.Equal(t, strings.Repeat(char, htmlSourceLimit)+"…", read(100*htmlSourceLimit))
	}
}

type htmlBrokenWriter struct{}

func (htmlBrokenWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestPrintTabAndHTML_WriteError(t *testing.T) {
	require.ErrorContains(t, PrintHTML(htmlBrokenWriter{}, nil, ToolInfo{}, nil), "disk full")
	require.ErrorContains(t, PrintTab(htmlBrokenWriter{}, sample), "disk full")
}
