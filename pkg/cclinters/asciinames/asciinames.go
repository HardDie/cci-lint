// Package asciinames is the ascii-names linter: identifiers with other letters than those of ASCII
// (golangci-lint analogs: asciicheck, gosmopolitan).
//
// Such a letter may look like an ASCII one, and then two names that look the same are different.
// Each name is reported where it is first in the file.
//
// Comments are the work of comment-style with its setting scripts.
package asciinames

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "ascii-names"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.ASCIINamesSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.ASCIINames
	}

	inStrings := settings.Strings

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports identifiers with characters that are not ASCII.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			run(p, inStrings)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass, inStrings bool) {
	var (
		seen = map[string]bool{}
		// hash means that the last token is the "#" of a directive, prose that its line has no code.
		hash, prose bool
	)

	for _, t := range p.Tokens() {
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

		if prose {
			continue
		}

		text := p.Src[t.Pos.Offset:t.End]

		at := firstOther(text)
		if at < 0 {
			continue
		}

		switch t.Kind {
		case ccsyntax.TokenIdent:
			if name := string(text); !seen[name] {
				seen[name] = true
				p.Reportf(t.Pos, "name '%s' has the non-ASCII character %s", visible(name), describe(text[at:]))
			}
		case ccsyntax.TokenString, ccsyntax.TokenChar:
			if inStrings {
				p.Reportf(move(t.Pos, text[:at]), "%s has the non-ASCII character %s", kindOf(t), describe(text[at:]))
			}
		}
	}
}

func kindOf(t ccsyntax.Token) string {
	if t.Kind == ccsyntax.TokenChar {
		return "character literal"
	}

	return "string"
}

// firstOther returns the index of the first byte that is not ASCII, or -1.
func firstOther(text []byte) int {
	for i, c := range text {
		if c >= utf8.RuneSelf {
			return i
		}
	}

	return -1
}

// move returns the position after text, which starts at pos.
func move(pos ccsyntax.Position, text []byte) ccsyntax.Position {
	for _, c := range text {
		pos.Offset++
		pos.Column++

		if c == '\n' {
			pos.Line++
			pos.Column = 1
		}
	}

	return pos
}

// visible escapes characters that can't be seen, or that would change how the message looks.
func visible(name string) string {
	quoted := strconv.QuoteToGraphic(name)
	return quoted[1 : len(quoted)-1]
}

// describe names the character at the start of text, such as "U+0430 (Cyrillic)".
func describe(text []byte) string {
	r, size := utf8.DecodeRune(text)
	if r == utf8.RuneError && size <= 1 {
		return fmt.Sprintf("0x%02X, which is not UTF-8", text[0])
	}

	res := fmt.Sprintf("U+%04X", r)
	if script := scriptOf(r); script != "" {
		res += " (" + strings.ReplaceAll(script, "_", " ") + ")"
	}

	return res
}

// scriptOf returns "" for characters that belong to no script in particular.
func scriptOf(r rune) string {
	if unicode.In(r, unicode.Common, unicode.Inherited) {
		return ""
	}

	for name, table := range unicode.Scripts {
		if unicode.Is(table, r) {
			return name
		}
	}

	return ""
}
