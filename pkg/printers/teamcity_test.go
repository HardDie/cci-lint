package printers

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/result"
)

func TestPrintTeamCity(t *testing.T) {
	info := ToolInfo{Linters: []LinterInfo{
		{Name: "cppcheck", Desc: "Static analysis [C/C++], it's wrapped"},
		{Name: "line-length"},
		{Name: "unused", Desc: "Has no issues"},
	}}

	var buf bytes.Buffer
	require.NoError(t, PrintTeamCity(&buf, checkstyleAwkward, info))
	checkstyleGolden(t, "teamcity.txt", buf.Bytes())

	assert.Equal(t, 4, strings.Count(buf.String(), "##teamcity[inspectionType "))
	assert.Equal(t, len(checkstyleAwkward), strings.Count(buf.String(), "##teamcity[inspection "))
}

func TestPrintTeamCity_NoIssues(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintTeamCity(&buf, nil, ToolInfo{Linters: []LinterInfo{{Name: "cppcheck"}}}))
	assert.Empty(t, buf.String())
}

func TestPrintTeamCity_LongLinterName(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintTeamCity(&buf, []result.Issue{{FromLinter: strings.Repeat("x", 300)}}, ToolInfo{}))

	id := strings.Repeat("x", 255)
	assert.Contains(t, buf.String(), " id='"+id+"' name='"+id+"' ")
	assert.Contains(t, buf.String(), " typeId='"+id+"' ")
}

func TestTeamCityValue(t *testing.T) {
	for _, tt := range []struct {
		name, in, want string
		limit          int
	}{
		{"plain", "a b\tc", "a b\tc", 100},
		{"special", "|'[]\n\r", "|||'|[|]|n|r", 100},
		{"non-ASCII", "é\u2028\x7f", "|0x00E9|0x2028|0x007F", 100},
		{"surrogate pair", "😀", "|0xD83D|0xDE00", 100},
		{"control and invalid", "\x00\xff", "|0xFFFD|0xFFFD", 100},
		{"exact limit", "abc", "abc", 3},
		{"cut", "abcd", "abc", 3},
		{"cut before an escape", "ab|", "ab", 3},
		{"cut before a code", "aéb", "a", 7},
		{"cut before a pair", "a😀", "a", 14},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, teamCityValue(tt.in, tt.limit))
		})
	}
}

func TestTeamCitySeverity(t *testing.T) {
	for in, want := range map[string]string{
		"": "ERROR", "error": "ERROR", "strange": "ERROR", "warning": "WARNING",
		"note": "INFO", "ignore": "INFO", "Weak Warning": "WEAK WARNING",
	} {
		assert.Equal(t, want, teamCitySeverity(in), in)
	}
}
