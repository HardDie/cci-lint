// Package misspell reports commonly misspelled English words in comments and strings
// (golangci-lint analog: misspell).
package misspell

import (
	"fmt"
	"maps"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/golangci/misspell"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
)

// mainWords has the corrections of the main list, neutral between American and British English.
//
// The replacer of the library is not used: it finds candidates inside of other words and then
// checks that they are whole ones, which a map does at once. The map is only read after it is built.
var mainWords = sync.OnceValue(func() map[string]string {
	words := make(map[string]string, len(misspell.DictMain)/2)
	known := make(map[string]bool, len(misspell.DictMain)/2)

	for i := 0; i+1 < len(misspell.DictMain); i += 2 {
		words[misspell.DictMain[i]] = misspell.DictMain[i+1]
		known[misspell.DictMain[i+1]] = true
	}

	// For some typos of a singular, the list has the plural.
	for typo, correction := range words {
		if strings.HasSuffix(typo, "s") {
			continue
		}

		for _, ending := range [][2]string{{"ies", "y"}, {"s", ""}, {"es", ""}} {
			stem, ok := strings.CutSuffix(correction, ending[0])
			if one := stem + ending[1]; ok && one != typo && known[one] {
				words[typo] = one
				break
			}
		}
	}

	for _, word := range fineWords {
		delete(words, word)
	}

	maps.Copy(words, betterCorrections)

	return words
})

// fineWords are in the main list, but are words, names or terms of programming.
//
//nolint:misspell // the words are the data
var fineWords = []string{"dyas", "ect", "exportfs", "hardlinked", "instituto", "rela", "sandstrom", "universite"}

// betterCorrections replace wrong ones of the main list.
//
//nolint:misspell // the words are the data
var betterCorrections = map[string]string{
	"alteast": "at least", "calcualtion": "calculation", "commense": "commence", "concatination": "concatenation",
	"contigious": "contiguous", "excluse": "exclude", "fininsh": "finish", "interace": "interface",
	"sould": "should", "transation": "transaction", "verisions": "versions",
}

// dictionary is the main list with the changes from the settings. The keys are in lower case.
type dictionary struct {
	extra   map[string]string
	ignored map[string]bool
}

// New returns the linter for the given settings.
func New(settings *config.MisspellSettings) *ccanalysis.Analyzer {
	if settings == nil {
		settings = &config.NewDefault().Linters.Settings.Misspell
	}

	var once sync.Once

	dict, badSettings := newDictionary(settings)

	return &ccanalysis.Analyzer{
		Name: "misspell",
		Doc:  "Reports commonly misspelled English words in comments and strings.",
		Load: ccanalysis.LoadTokens,
		Run: func(p *ccanalysis.Pass) error {
			if badSettings != nil {
				var err error

				once.Do(func() { err = badSettings }) // not again for every file

				return err
			}

			run(p, dict)

			return nil
		},
	}
}

func newDictionary(settings *config.MisspellSettings) (*dictionary, error) {
	d := &dictionary{extra: map[string]string{}, ignored: map[string]bool{}}

	for _, w := range settings.ExtraWords {
		if w.Typo == "" || w.Correction == "" {
			return nil, fmt.Errorf("extra-words: typo %q and correction %q must not be empty", w.Typo, w.Correction)
		}

		if strings.ContainsFunc(w.Typo, func(r rune) bool { return r > unicode.MaxASCII || !unicode.IsLetter(r) }) {
			return nil, fmt.Errorf("extra-words: typo %q must have only the letters a-z", w.Typo)
		}

		d.extra[strings.ToLower(w.Typo)] = w.Correction
	}

	for _, w := range settings.IgnoreWords {
		d.ignored[strings.ToLower(w)] = true
	}

	return d, nil
}

// correct returns the correction of word in the case of word, or "".
func (d *dictionary) correct(word string) string {
	style := misspell.CaseStyle(word)
	if style == misspell.CaseUnknown {
		return "" // camelCase
	}

	lower := strings.ToLower(word)

	res, ok := d.extra[lower]
	if !ok {
		res, ok = mainWords()[lower]
	}

	if !ok || d.ignored[lower] {
		return ""
	}

	switch style {
	case misspell.CaseUpper:
		res = strings.ToUpper(res)
	case misspell.CaseTitle:
		first, size := utf8.DecodeRuneInString(res)
		res = string(unicode.ToUpper(first)) + res[size:]
	}

	if res == word { // an extra word that is only about case, such as github -> GitHub
		return ""
	}

	return res
}

func run(p *ccanalysis.Pass, dict *dictionary) {
	var (
		buf       []byte
		directive string
		prev      ccsyntax.Token
		names     map[string]bool
	)

	const message = "`%s` is a misspelling of `%s`"

	// The correction in a comment is a fix, unless the code has the same typo as a name.
	comment := func(pos ccsyntax.Position, word, correction string) {
		if names == nil {
			names = identifiers(p)
		}

		if names[word] || strings.ContainsAny(correction, "*/\\\r\n") {
			p.Reportf(pos, message, word, correction)
			return
		}

		p.ReportFix(pos, pos.Offset, pos.Offset+len(word), correction, message, word, correction)
	}

	// No fix: the string is a part of what the program does.
	literal := func(pos ccsyntax.Position, word, correction string) { p.Reportf(pos, message, word, correction) }

	for _, tok := range p.Tokens() {
		switch {
		case tok.IsComment():
			buf = append(buf[:0], p.Src[tok.Pos.Offset:tok.End]...)
			blankCommentMarks(buf)
			checkText(tok.Pos, buf, dict, comment)

			continue
		case tok.Directive && tok.FirstOnLine && tok.Is(p.Src, "#"):
			directive = ""
		case tok.Directive && prev.FirstOnLine && prev.Is(p.Src, "#"):
			directive = tok.Text(p.Src)
		case tok.Kind == ccsyntax.TokenString && (!tok.Directive || hasProse(directive)):
			buf = append(buf[:0], p.Src[tok.Pos.Offset:tok.End]...)
			blankStringMarks(buf)
			checkText(tok.Pos, buf, dict, literal)
		}

		prev = tok
	}
}

func identifiers(p *ccanalysis.Pass) map[string]bool {
	res := map[string]bool{}

	for _, tok := range p.Tokens() {
		if tok.Kind == ccsyntax.TokenIdent {
			res[tok.Text(p.Src)] = true
		}
	}

	return res
}

// hasProse tells directives whose strings are for people from those with file names and the like.
func hasProse(directive string) bool {
	switch directive {
	case "define", "error", "warning":
		return true
	default:
		return false
	}
}
