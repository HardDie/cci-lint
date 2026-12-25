// Package bidichars is the bidi-chars linter: hidden characters that change the direction of text
// (golangci-lint analog: bidichk).
//
// An editor shows the text after such a character in another order than the compiler reads it, so
// code can look like a comment and the other way around: CVE-2021-42574, "Trojan Source".
//
// The marks U+200E, U+200F and U+061C are not reported. They have no effect on other characters
// of a strong direction, and are common in Arabic and Hebrew text.
package bidichars

import (
	"bytes"
	"unicode/utf8"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// Name is the linter name.
const Name = "bidi-chars"

var names = map[rune]string{
	0x202A: "LEFT-TO-RIGHT EMBEDDING",
	0x202B: "RIGHT-TO-LEFT EMBEDDING",
	0x202C: "POP DIRECTIONAL FORMATTING",
	0x202D: "LEFT-TO-RIGHT OVERRIDE",
	0x202E: "RIGHT-TO-LEFT OVERRIDE",
	0x2066: "LEFT-TO-RIGHT ISOLATE",
	0x2067: "RIGHT-TO-LEFT ISOLATE",
	0x2068: "FIRST STRONG ISOLATE",
	0x2069: "POP DIRECTIONAL ISOLATE",
}

// lead has the bytes that all of them start with in UTF-8.
var lead = []byte("\xe2\x80")

// lead2 is the one of the isolates.
var lead2 = []byte("\xe2\x81")

// New creates the linter.
func New() *ccanalysis.Analyzer {
	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports hidden Unicode characters that change the direction of text.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			run(p)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass) {
	if !bytes.Contains(p.Src, lead) && !bytes.Contains(p.Src, lead2) {
		return
	}

	pos := ccsyntax.Position{Line: 1}

	// The whole file and not its tokens: the character is as bad between them.
	for i := 0; i < len(p.Src); {
		r, size := utf8.DecodeRune(p.Src[i:])

		if name := names[r]; name != "" {
			at := ccsyntax.Position{Offset: i, Line: pos.Line, Column: i - pos.Offset + 1}
			p.Reportf(at, "hidden character U+%04X (%s) changes the direction of the text after it", r, name)
		}

		i += size

		if r == '\n' {
			pos.Line++
			pos.Offset = i
		}
	}
}
