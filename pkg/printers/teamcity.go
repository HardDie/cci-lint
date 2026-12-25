package printers

import (
	"cmp"
	"fmt"
	"io"
	"strings"
	"unicode/utf16"

	"github.com/HardDie/cci-lint/pkg/result"
)

// Limits of attribute values: https://www.jetbrains.com/help/teamcity/service-messages.html
// The page does not say if they are for escaped values, so escaped values are kept within them.
const (
	teamCitySmallLimit = 255
	teamCityLargeLimit = 4000
)

const teamCityCategory = "cci-lint reports"

// PrintTeamCity writes issues as TeamCity service messages: an inspectionType before the first issue
// of each linter, and an inspection per issue. Without issues it writes nothing.
func PrintTeamCity(w io.Writer, issues []result.Issue, info ToolInfo) error {
	descriptions := make(map[string]string, len(info.Linters))
	for _, l := range info.Linters {
		descriptions[l.Name] = l.Desc
	}

	seen := map[string]bool{}

	for _, i := range issues {
		id := teamCityValue(i.FromLinter, teamCitySmallLimit)

		if !seen[id] {
			seen[id] = true

			_, err := fmt.Fprintf(w, "##teamcity[inspectionType id='%s' name='%s' description='%s' category='%s']\n",
				id, id, teamCityValue(cmp.Or(descriptions[i.FromLinter], i.FromLinter), teamCityLargeLimit), teamCityCategory)
			if err != nil {
				return err
			}
		}

		line := ""
		if i.Pos.Line > 0 {
			line = fmt.Sprintf(" line='%d'", i.Pos.Line)
		}

		_, err := fmt.Fprintf(w, "##teamcity[inspection typeId='%s' message='%s' file='%s'%s SEVERITY='%s']\n",
			id, teamCityValue(i.TextWithRules(), teamCityLargeLimit), teamCityValue(checkstylePath(i.Pos.Filename), teamCityLargeLimit),
			line, teamCitySeverity(i.Severity))
		if err != nil {
			return err
		}
	}

	return nil
}

func teamCitySeverity(severity string) string {
	if strings.EqualFold(strings.TrimSpace(severity), "weak warning") {
		return "WEAK WARNING"
	}

	switch checkstyleSeverity(severity) {
	case checkstyleIgnore, checkstyleInfo:
		return "INFO"
	case checkstyleWarning:
		return "WARNING"
	default:
		return "ERROR"
	}
}

// teamCityValue escapes s and cuts it to limit characters, between whole escaped characters.
func teamCityValue(s string, limit int) string {
	var b strings.Builder

	// TeamCity keeps values in XML too, so they can't have control characters either.
	for _, r := range checkstyleText(s) {
		escaped := teamCityEscape(r)
		if b.Len()+len(escaped) > limit {
			break
		}

		b.WriteString(escaped)
	}

	return b.String()
}

// teamCityEscape returns r as ASCII text for a service message.
func teamCityEscape(r rune) string {
	switch r {
	case '\n':
		return "|n"
	case '\r':
		return "|r"
	case '|', '\'', '[', ']':
		return "|" + string(r)
	}

	if r < 0x7F {
		return string(r)
	}

	// The escape has four digits: characters above U+FFFF take two, as in Java strings.
	var b strings.Builder
	for _, unit := range utf16.Encode([]rune{r}) {
		fmt.Fprintf(&b, "|0x%04X", unit)
	}

	return b.String()
}
