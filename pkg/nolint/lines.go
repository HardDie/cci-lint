package nolint

import (
	"bytes"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

// Parse returns the directives of a file with the lines they cover.
//
//   - After code: the line, and to their end the declarations and statements that start on it.
//   - On its own line: from the directive to the end of the next declaration or statement.
//   - At or above a preprocessor directive: that directive with its continuation lines. The body of
//     an #if is not covered, and neither is that of a namespace or an extern "C" block.
//   - Before any code: also the lines above, because issues about a whole file are on line 1.
//
// Where the parser did not understand the code, only the line itself is covered.
func Parse(lang ccsyntax.Language, src []byte, opts ccsyntax.Options) []Directive {
	if !bytes.Contains(src, []byte(keyword)) {
		return nil
	}

	tokens := ccsyntax.Lex(lang, src)

	ds, at := scan(tokens, src)
	if len(ds) == 0 {
		return nil
	}

	r := &resolver{src: src, tokens: tokens, ends: map[int]int{}}
	r.readTree(lang, opts)
	r.readConditionals()

	for i := range ds {
		r.resolve(&ds[i], at[i])
	}

	return ds
}

type lineRange struct{ from, to int }

type resolver struct {
	src    []byte
	tokens []ccsyntax.Token
	// ends has the last line of what starts on a line.
	ends map[int]int
	// functions are those without a problem. They matter only if the file has one.
	functions    []lineRange
	clean        bool
	conditionals []lineRange
}

// transparent are the nodes that only group declarations: a directive must not cover, for example,
// all of a header because it stands above the include guard.
var transparent = map[string]bool{
	"preproc_if": true, "preproc_ifdef": true, "preproc_else": true, "preproc_elif": true, "preproc_elifdef": true,
	"namespace_definition": true, "linkage_specification": true, "declaration_list": true,
}

func (r *resolver) readTree(lang ccsyntax.Language, opts ccsyntax.Options) {
	tree, err := ccsyntax.ParseWith(lang, r.src, opts)
	if err != nil {
		return // only the lines themselves are covered
	}
	defer tree.Close()

	r.clean = !tree.HasError()

	tree.Reliable(func(n ccsyntax.Node) {
		kind := n.Kind()
		if !n.IsNamed() || transparent[kind] || kind == "comment" || n.Parent().IsZero() {
			return
		}

		from, end := n.Pos().Line, n.End()
		if end.Column == 1 {
			end.Line-- // it ends with a line break
		}

		r.ends[from] = max(r.ends[from], end.Line)

		if kind == "function_definition" {
			r.functions = append(r.functions, lineRange{from, end.Line})
		}
	})
}

func (r *resolver) readConditionals() {
	depth, start := 0, 0

	for _, d := range ccsyntax.Directives(r.tokens, r.src) {
		switch {
		case strings.HasPrefix(d.Name, "if"):
			if depth == 0 {
				start = d.Hash.Pos.Line
			}

			depth++
		case d.Name == "endif" && depth > 0:
			if depth--; depth == 0 {
				r.conditionals = append(r.conditionals, lineRange{start, d.Hash.Pos.Line})
			}
		}
	}

	if depth > 0 {
		r.conditionals = append(r.conditionals, lineRange{start, r.lastLine(len(r.tokens) - 1)})
	}
}

func (r *resolver) resolve(d *Directive, at int) {
	d.From, d.To = r.tokens[at].Pos.Line, r.lastLine(at)
	if len(d.Suspect) > 0 || d.Empty() {
		return
	}

	code := lineRange{d.From, d.From}
	parsed := false

	if target := r.target(at); target >= 0 {
		tok := r.tokens[target]
		code = lineRange{tok.Pos.Line, tok.Pos.Line}

		switch end, ok := r.ends[tok.Pos.Line]; {
		case tok.Directive:
			code, parsed = r.preprocessorLine(target), true
		case target > at && tok.Is(r.src, "}"): // nothing follows in this block
		case ok:
			code.to, parsed = end, true
		}
	}

	d.From, d.To = min(d.From, code.from), max(d.To, code.to)

	if r.firstCodeLine() >= r.tokens[at].Pos.Line {
		d.From = 1
	}

	for _, c := range r.conditionals {
		d.Conditional = d.Conditional || c.from <= code.to && code.from <= c.to
	}

	// In an #if the parser may have left this branch out.
	d.Understood = r.clean && (parsed || !d.Conditional)
	for _, f := range r.functions {
		d.Understood = d.Understood || parsed && f.from <= code.from && code.to <= f.to
	}
}

// target returns the token whose line the directive is for, or -1 at the end of the file.
func (r *resolver) target(at int) int {
	if tok := r.tokens[at]; tok.Directive || !tok.FirstOnLine {
		return at
	}

	for i := at + 1; i < len(r.tokens); i++ {
		if !r.tokens[i].IsComment() {
			return i
		}
	}

	return -1
}

// preprocessorLine returns the lines of the preprocessor directive that token i is in.
func (r *resolver) preprocessorLine(i int) lineRange {
	starts := func(i int) bool { return r.tokens[i].FirstOnLine && r.tokens[i].Is(r.src, "#") }

	first, last := i, i
	for first > 0 && !starts(first) {
		first--
	}

	for last+1 < len(r.tokens) && r.tokens[last+1].Directive && !starts(last+1) {
		last++
	}

	return lineRange{r.tokens[first].Pos.Line, r.lastLine(last)}
}

func (r *resolver) firstCodeLine() int {
	for _, t := range r.tokens {
		if !t.IsComment() {
			return t.Pos.Line
		}
	}

	return r.lastLine(len(r.tokens) - 1)
}

func (r *resolver) lastLine(i int) int {
	t := r.tokens[i]
	return t.Pos.Line + bytes.Count(r.src[t.Pos.Offset:t.End], []byte("\n"))
}
