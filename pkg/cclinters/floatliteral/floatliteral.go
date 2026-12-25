// Package floatliteral is the float-literal linter: floating-point literals that are a double
// because they have no suffix, and points without a digit on each side.
//
// Any suffix is accepted, also those of extensions and user-defined literals. Not looked at are
// preprocessor lines other than #define, inline assembly, and operands of "##": the suffix may
// come from there.
package floatliteral

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// Name is the linter name.
const Name = "float-literal"

// New creates the linter; nil settings mean the defaults.
func New(settings *config.FloatLiteralSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.FloatLiteral
	}

	s := *settings

	return &ccanalysis.Analyzer{
		Name: Name,
		Doc:  "Reports floating-point literals without a suffix or a digit next to the point.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			run(p, s)
			return nil
		},
	}
}

func run(p *ccanalysis.Pass, s config.FloatLiteralSettings) {
	if !s.Suffix && !s.Digits {
		return
	}

	var code []ccsyntax.Token

	for _, t := range p.Tokens() {
		if !t.Directive && !t.IsComment() {
			code = append(code, t)
		}
	}

	checkAll(p, s, code)

	for _, d := range ccsyntax.Directives(p.Tokens(), p.Src) {
		if d.Name == "define" {
			checkAll(p, s, d.Args)
		}
	}
}

func checkAll(p *ccanalysis.Pass, s config.FloatLiteralSettings, code []ccsyntax.Token) {
	isPaste := func(i int) bool { return i >= 0 && i < len(code) && code[i].Is(p.Src, "##") }

	for i := 0; i < len(code); i++ {
		switch code[i].Kind {
		case ccsyntax.TokenIdent:
			i = skipAssembly(p.Src, code, i)
		case ccsyntax.TokenNumber:
			if !isPaste(i-1) && !isPaste(i+1) {
				check(p, s, code[i])
			}
		}
	}
}

// skipAssembly returns the index of the last token of the assembly that starts at i: a block, or
// the rest of the line. It returns i if there is none.
func skipAssembly(src []byte, code []ccsyntax.Token, i int) int {
	switch code[i].Text(src) {
	case "asm", "_asm", "__asm", "__asm__":
	default:
		return i
	}

	if i+1 == len(code) {
		return i
	}

	if !code[i+1].Is(src, "{") {
		line := code[i].Pos.Line
		for i+1 < len(code) && code[i+1].Pos.Line == line {
			i++
		}

		return i
	}

	depth := 0

	for i++; i < len(code); i++ {
		switch {
		case code[i].Is(src, "{"):
			depth++
		case code[i].Is(src, "}"):
			depth--
			if depth == 0 {
				return i
			}
		}
	}

	return i
}

var (
	decimal = regexp.MustCompile(`^([0-9]*)(?:(\.)([0-9]*))?([eE][+-]?[0-9]+)?([^0-9.+-][^.+-]*)?$`)
	// A hexadecimal one always has an exponent.
	hexadecimal = regexp.MustCompile(`^0[xX]([0-9a-fA-F]*)(?:(\.)([0-9a-fA-F]*))?([pP][+-]?[0-9]+)([^0-9.+-][^.+-]*)?$`)

	// Those of the standards and of GNU C. The value does not depend on how the digits are written,
	// while a user-defined literal may look at the text.
	builtinSuffix = regexp.MustCompile(`^(?i:f|l|bf16|f16|f32|f64|f128|f32x|f64x|d|df|dd|dl|d32|d64|d128|w|q)$`)

	splices    = strings.NewReplacer("\\\n", "", "\\\r\n", "")
	separators = strings.NewReplacer("'", "")
)

func check(p *ccanalysis.Pass, s config.FloatLiteralSettings, t ccsyntax.Token) {
	written := t.Text(p.Src)
	text := splices.Replace(written)
	plain := separators.Replace(text)

	m := hexadecimal.FindStringSubmatch(plain)
	if m == nil {
		m = decimal.FindStringSubmatch(plain)
	}

	// An integer, or something that is no number at all, such as 1.2.3.
	if m == nil || m[2] == "" && m[4] == "" || m[1] == "" && m[3] == "" {
		return
	}

	before, point, after, suffix := m[1], m[2] != "", m[3], m[5]
	builtin := builtinSuffix.MatchString(suffix)

	if suffix != "" && !builtin && (p.Lang != ccsyntax.CPP || suffix[0] != '_') {
		return // unknown, for example of a macro trick
	}

	noSuffix := s.Suffix && suffix == ""
	noDigit := s.Digits && point && (before == "" || after == "")
	better := text

	if noDigit {
		i := strings.IndexByte(text, '.')
		if after == "" {
			i++
		}

		better = text[:i] + "0" + text[i:]
	}

	side := "after"
	if before == "" {
		side = "before"
	}

	// No fix adds the suffix, because that changes the value and the type. If only the digit was
	// added, the issue would count as fixed, so there is no fix for both problems at once.
	switch {
	case noSuffix && noDigit:
		p.Reportf(t.Pos, "floating-point literal '%s' is a double and has no digit %s the point%s", text, side, advice(better))
	case noSuffix:
		p.Reportf(t.Pos, "floating-point literal '%s' has no suffix, so it is a double%s", text, advice(better))
	case noDigit:
		const format = "floating-point literal '%s' has no digit %s the point, write '%s'"

		if text == written && (suffix == "" || builtin) && (before != "" || separate(p.Src, t)) {
			p.ReportFix(t.Pos, t.Pos.Offset, t.End, better, format, text, side, better)
		} else {
			p.Reportf(t.Pos, format, text, side, better)
		}
	}
}

// advice suggests the "f" unless the value is out of the range of a float.
func advice(literal string) string {
	number := separators.Replace(literal)
	double, _ := strconv.ParseFloat(number, 64)

	if f := float64(float32(double)); math.IsInf(f, 0) || f == 0 && double != 0 {
		return ""
	}

	return ", write '" + literal + "f'"
}

// separate reports whether a digit can be put in front of the token. "return.5f" is valid, but
// "return0.5f" is a name.
func separate(src []byte, t ccsyntax.Token) bool {
	if t.Pos.Offset == 0 {
		return true
	}

	// After a line continuation, the token before may go on.
	if t.Pos.Column == 1 && !t.FirstOnLine {
		return false
	}

	return strings.IndexByte(" \t\r\n\f\v()[]{}<>;:?,=+-*/%&|^!~", src[t.Pos.Offset-1]) >= 0
}
