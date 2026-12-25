package bannedapi

import (
	"regexp"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

type identifier struct {
	pattern *regexp.Regexp
	message string
}

var joinLines = strings.NewReplacer("\\\r\n", "", "\\\n", "")

// checkIdentifiers reports the banned names among the tokens, but not at the offsets in reported.
func (c *checker) checkIdentifiers(p *ccanalysis.Pass, tokens []ccsyntax.Token, reported map[int]bool) {
	var (
		// texts has the issue text for each name seen so far, "" for an allowed one.
		texts = map[string]string{}
		// hash means that the last token is the "#" of a directive, prose that its line has no code.
		hash, prose bool
	)

	for _, t := range tokens {
		if t.IsComment() {
			continue
		}

		if !t.Directive {
			hash, prose = false, false
		} else if t.FirstOnLine && t.Is(p.Src, "#") {
			hash, prose = true, false
			continue
		}

		if hash {
			hash = false

			switch t.Text(p.Src) {
			case "error", "warning", "pragma":
				prose = true
			}

			continue
		}

		if prose || t.Kind != ccsyntax.TokenIdent || reported[t.Pos.Offset] {
			continue
		}

		text, seen := texts[string(p.Src[t.Pos.Offset:t.End])]
		if !seen {
			text = c.identifierText(joinLines.Replace(t.Text(p.Src)))
			texts[t.Text(p.Src)] = text
		}

		if text != "" {
			p.Reportf(t.Pos, "%s", text)
		}
	}
}

func (c *checker) identifierText(name string) string {
	for _, i := range c.identifiers {
		if i.pattern.MatchString(name) {
			return "use of banned name '" + name + "'" + suffix(i.message)
		}
	}

	return ""
}
