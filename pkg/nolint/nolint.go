// Package nolint reads "// nolint:name // reason" directives (see ADR 007).
//
// NOLINT and its relatives belong to clang-tidy and are ignored here.
package nolint

import (
	"bytes"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

const (
	// LinterName is the linter that checks the directives. Only a directive with this name suppresses it.
	LinterName = "nolintlint"

	keyword = "nolint"
	allName = "all"
)

// Directive is one comment that is, or was meant to be, a nolint directive.
type Directive struct {
	Pos ccsyntax.Position
	// Block is set for /* */.
	Block bool
	// All is set for a directive without names, and for the name "all".
	All bool
	// Names are as written; their case does not matter. In "nolint:" with nothing after it there are none.
	Names []string
	// Reason is the text after the names.
	Reason string
	// BareReason is set if a line comment has no "//" before the reason.
	BareReason bool
	// Suspect has the words of a comment such as "nolint foo". It is a directive with a typo if they
	// are names of linters, and prose otherwise. It suppresses nothing.
	Suspect []string

	// From and To are the lines that the directive covers.
	From, To int
	// Understood means that the parser had no problem with these lines and the function around them,
	// so the native linters have checked them.
	Understood bool
	// Conditional is set if some of the lines are in an #if: a compiler may have skipped them.
	Conditional bool
}

// Empty reports whether it is a "nolint:" without names. It suppresses nothing.
func (d *Directive) Empty() bool { return !d.All && len(d.Names) == 0 && len(d.Suspect) == 0 }

// Covers reports whether an issue of the linter at the line is suppressed.
func (d *Directive) Covers(linter string, line int) bool {
	if line < d.From || line > d.To {
		return false
	}

	return d.All && linter != LinterName || contains(d.Names, linter)
}

// String returns the directive without its reason, for messages.
func (d *Directive) String() string {
	s := keyword

	switch {
	case len(d.Suspect) > 0:
		s += " " + strings.Join(d.Suspect, ",")
	case !d.All:
		s += ":" + strings.Join(d.Names, ",")
	}

	if d.Block {
		return "/* " + s + " */"
	}

	return "// " + s
}

// Scan returns the directives among tokens, which come from ccsyntax.Lex(_, src).
// It does not set the lines they cover.
func Scan(tokens []ccsyntax.Token, src []byte) []Directive {
	ds, _ := scan(tokens, src)
	return ds
}

// scan also returns the index of the token of each directive.
func scan(tokens []ccsyntax.Token, src []byte) (ds []Directive, at []int) {
	if !bytes.Contains(src, []byte(keyword)) {
		return nil, nil
	}

	for i, tok := range tokens {
		if !tok.IsComment() {
			continue
		}

		if d, ok := parseComment(tok.Text(src)); ok {
			d.Pos = tok.Pos
			ds = append(ds, d)
			at = append(at, i)
		}
	}

	return ds, at
}

const space = " \t\r\n\f\v"

// splices removes the line continuations, which a line comment may have too.
var splices = strings.NewReplacer("\\\n", " ", "\\\r\n", " ")

func parseComment(text string) (Directive, bool) {
	d := Directive{Block: strings.HasPrefix(text, "/*")}

	text = splices.Replace(text[2:])
	if d.Block {
		text = strings.TrimSuffix(text, "*/")
	}

	rest, ok := strings.CutPrefix(strings.TrimLeft(text, space), keyword)
	if !ok {
		return d, false
	}

	trimmed := strings.TrimLeft(rest, space)

	switch {
	case trimmed == "", strings.HasPrefix(trimmed, "//"):
		d.All = true
		d.Reason = reason(trimmed)

		return d, true
	case rest[0] == ':':
		names, after := parseNames(rest[1:])
		d.Names = names
		d.Reason = reason(after)
		d.BareReason = !d.Block && d.Reason != "" && !strings.HasPrefix(after, "//")

		if contains(d.Names, allName) {
			d.All = true

			if d.Names = nil; contains(names, LinterName) {
				d.Names = []string{LinterName}
			}
		}

		return d, true
	}

	// "nolint foo", "nolint(foo)", "nolint : foo", "nolint=foo"
	list := strings.TrimLeft(trimmed, "(:=")
	if len(list) == len(rest) {
		return d, false // the word goes on, or there is other punctuation
	}

	if trimmed[0] == '(' {
		list = strings.Replace(list, ")", " ", 1)
	}

	names, after := parseNames(list)
	if after != "" && !strings.HasPrefix(after, "//") {
		return d, false
	}

	d.Suspect = names

	return d, len(names) > 0
}

// parseNames reads "a, b" and returns what follows, without white space in front.
func parseNames(s string) (names []string, rest string) {
	for {
		s = strings.TrimLeft(s, space+",")

		end := strings.IndexAny(s, space+",")
		if end < 0 {
			end = len(s)
		}

		if i := strings.Index(s[:end], "//"); i >= 0 {
			end = i
		}

		if end == 0 {
			return names, s
		}

		if name := s[:end]; !contains(names, name) {
			names = append(names, name)
		}

		s = strings.TrimLeft(s[end:], space)
		if !strings.HasPrefix(s, ",") {
			return names, s
		}
	}
}

func reason(s string) string { return strings.Trim(s, space+"/*") }

func contains(names []string, name string) bool {
	return slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, name) })
}
