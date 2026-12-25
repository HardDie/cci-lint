package declarationplace

import (
	"sort"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// kind is what the words before the name of a function make of it.
type kind struct {
	inline bool
	// fixed means that the body must be in the header: a template or a constexpr function.
	fixed bool
	// keyword means that there is a real inline, and not only a macro or an attribute like it.
	keyword bool
	static  bool
	// unsure means that a word may stand for static or changes what inline means.
	unsure bool
}

func (k kind) or(other kind) kind {
	return kind{
		inline: k.inline || other.inline, fixed: k.fixed || other.fixed, keyword: k.keyword || other.keyword,
		static: k.static || other.static, unsure: k.unsure || other.unsure,
	}
}

// words looks at the tokens of a file. The tree is not enough: the parser may have left out macros.
type words struct {
	src []byte
	// code has no comments and no directives, so it has the words of all #if branches.
	code []ccsyntax.Token
	// macros are those that the file defines with one of the words.
	macros map[string]kind
}

func newWords(p *ccanalysis.Pass) *words {
	w := &words{src: p.Src, macros: map[string]kind{}}

	for _, t := range p.Tokens() {
		if !t.IsComment() && !t.Directive {
			w.code = append(w.code, t)
		}
	}

	for _, d := range ccsyntax.Directives(p.Tokens(), p.Src) {
		if d.Name != "define" || len(d.Args) < 2 {
			continue
		}

		var k kind
		for _, a := range d.Args[1:] {
			k = k.or(w.kind(a.Text(p.Src)))
		}

		if k != (kind{}) {
			name := d.Args[0].Text(p.Src)
			w.macros[name] = w.macros[name].or(k)
		}
	}

	return w
}

// before returns what the words of a declaration say, which starts at start or, with macros that
// the parser has left out, before it. The name is at the offset name.
func (w *words) before(start, name int) kind {
	var (
		k kind
		i = sort.Search(len(w.code), func(i int) bool { return w.code[i].Pos.Offset >= name }) - 1
	)

	for ; i >= 0; i-- {
		text := w.code[i].Text(w.src)

		if w.code[i].Pos.Offset < start && (text == ";" || text == "{" || text == "}") {
			break
		}

		// "template <>" is a function and not a template.
		if text == "template" && (i+2 >= len(w.code) || !w.code[i+2].Is(w.src, ">")) {
			k.fixed = true
		}

		k = k.or(w.kind(text))
	}

	return k
}

func (w *words) kind(word string) kind {
	switch strings.Trim(word, "_") {
	case "inline":
		return kind{inline: true, keyword: true}
	case "static":
		return kind{static: true}
	case "gnu_inline":
		return kind{unsure: true}
	case "forceinline", "force_inline", "always_inline":
		return kind{inline: true}
	case "constexpr", "consteval":
		return kind{fixed: true}
	}

	inline := strings.Contains(word, "INLINE") &&
		!strings.Contains(word, "NOINLINE") && !strings.Contains(word, "NO_INLINE")
	known, defined := w.macros[word]

	return known.or(kind{inline: inline, fixed: strings.Contains(word, "CONSTEXPR"), unsure: inline && !defined})
}

// classes returns the code between the braces of classes. The tree is not enough here either: in a
// header of C++ that is read as C, and after an error, methods stand outside of any class.
//
// Any brace after "struct" counts, also that of a function which returns one. There is no harm in
// it, as nothing in a function is at file scope.
func (w *words) classes() []span {
	var (
		res   []span
		open  []int // the starts of the classes around, -1 for other braces
		class bool
	)

	for _, t := range w.code {
		switch t.Text(w.src) {
		case "class", "struct", "union":
			class = true
		case ";":
			class = false
		case "{":
			start := -1
			if class {
				start = t.Pos.Offset
			}

			open, class = append(open, start), false
		case "}":
			class = false

			if len(open) == 0 {
				continue
			}

			if start := open[len(open)-1]; start >= 0 {
				res = append(res, span{start, t.Pos.Offset})
			}

			open = open[:len(open)-1]
		}
	}

	for _, start := range open {
		if start >= 0 {
			res = append(res, span{start, len(w.src)})
		}
	}

	return res
}
