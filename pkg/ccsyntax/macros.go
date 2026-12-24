package ccsyntax

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Macro is a macro of the project that the grammar can't make sense of (ADR 002 item 8).
//
// Its uses are blanked with spaces before parsing. Nothing moves, so positions stay right.
type Macro struct {
	Name string
	// Call means that only uses with an argument list count.
	Call bool
	// Params name the arguments, in order. A call may have more or fewer.
	Params []string
	// Keep has the names that stay: parameters, and Name for a macro that stands for a type or a value.
	Keep []string
}

// ParseMacro reads "NAME", "NAME(...)", or "NAME(a, b)=a".
//
// All of the use is blanked but the names after "=": parameters, or the macro's own name.
func ParseMacro(spec string) (Macro, error) {
	head, keep, hasKeep := strings.Cut(spec, "=")
	head = strings.TrimSpace(head)

	bad := func(reason string) (Macro, error) {
		return Macro{}, fmt.Errorf("macro %q: %s", spec, reason)
	}

	name, params, call := strings.Cut(head, "(")
	m := Macro{Name: strings.TrimSpace(name), Call: call}

	if !isIdentifier(m.Name) {
		return bad("the name is not an identifier")
	}

	if call {
		list, ok := strings.CutSuffix(params, ")")
		if !ok {
			return bad(`")" is missing`)
		}

		if list = strings.TrimSpace(list); list != "" && list != "..." {
			for p := range strings.SplitSeq(list, ",") {
				p = strings.TrimSpace(p)
				if !isIdentifier(p) {
					return bad(fmt.Sprintf("parameter %q is not an identifier", p))
				}

				m.Params = append(m.Params, p)
			}
		}
	}

	if !hasKeep {
		return m, nil
	}

	for _, k := range strings.Fields(keep) {
		if k != m.Name && !slices.Contains(m.Params, k) {
			return bad(fmt.Sprintf("%q after \"=\" is neither a parameter nor the macro itself", k))
		}

		m.Keep = append(m.Keep, k)
	}

	return m, nil
}

func isIdentifier(s string) bool {
	if s == "" || !isIdentStart(s[0]) {
		return false
	}

	for i := range len(s) {
		if !isIdentPart(s[i]) {
			return false
		}
	}

	return true
}

// macroSets are the built-in sets by name.
var macroSets = map[string][]string{
	// Calling conventions and the like of the Windows headers.
	"windows": {
		"APIENTRY", "WINAPI", "WINAPIV", "CALLBACK", "PASCAL", "FAR", "NEAR", "APIPRIVATE", "STDMETHODCALLTYPE",
		"__RPC_FAR", "__RPC_STUB",
	},
	// Games and engines on id Tech 1 to 4.
	"idtech": {
		"QDECL", "ID_INLINE", "ID_STATIC_TEMPLATE", "ID_INLINE_EXTERN", "ID_FORCE_INLINE", "ID_FORCE_INLINE_EXTERN",
		"ID_FORCEINLINE", "VPCALL", "ALIGNTYPE16", "ALIGNTYPE128", "ALIGN16(x)=x", "VERIFY_FORMAT_STRING",
		"ABSTRACT_PROTOTYPE(...)", "CLASS_PROTOTYPE(...)", "CLASS_STATES_PROTOTYPE(...)",
		"ABSTRACT_DECLARATION(...)", "CLASS_DECLARATION(...)", "CLASS_STATES_DECLARATION(...)",
		"EVENT(...)", "END_CLASS", "STATE(...)", "END_STATES",
	},
}

// MacroSets returns the names of the built-in sets, sorted.
func MacroSets() []string { return slices.Sorted(maps.Keys(macroSets)) }

// MacroSet returns the macros of a built-in set.
func MacroSet(name string) ([]Macro, error) {
	specs, ok := macroSets[name]
	if !ok {
		return nil, fmt.Errorf("unknown macro set %q, want one of %s", name, strings.Join(MacroSets(), ", "))
	}

	res := make([]Macro, 0, len(specs))

	for _, s := range specs {
		m, err := ParseMacro(s)
		if err != nil {
			return nil, err
		}

		res = append(res, m)
	}

	return res, nil
}

// MacroTable is a set of macros, ready for use. The zero value is empty.
type MacroTable struct {
	byName map[string]Macro
}

// NewMacroTable returns the table of macros; the last one with a name wins.
func NewMacroTable(macros ...Macro) MacroTable {
	t := MacroTable{byName: make(map[string]Macro, len(macros))}
	for _, m := range macros {
		t.byName[m.Name] = m
	}

	return t
}

// blankMacros returns a copy of src without the macros of the table, or nil if there are none in it.
// Preprocessor lines stay as they are.
func blankMacros(src []byte, tokens []Token, table MacroTable) []byte {
	if len(table.byName) == 0 {
		return nil
	}

	var out []byte

	blank := func(t Token) {
		if out == nil {
			out = slices.Clone(src)
		}

		blankBytes(out[t.Pos.Offset:t.End])
	}

	// Code without comments and directives, which may stand between the parts of a call.
	code := codeTokens(tokens)

	for i, t := range code {
		if t.Kind != TokenIdent {
			continue
		}

		m, ok := table.byName[string(src[t.Pos.Offset:t.End])]
		if !ok {
			continue
		}

		var args [][]Token

		if m.Call {
			if args = callArgs(src, code[i+1:]); args == nil {
				continue
			}
		}

		if !slices.Contains(m.Keep, m.Name) {
			blank(t)
		}

		// args has the parentheses and commas at the odd places: "(" a "," b ")".
		for j, part := range args {
			if n := j / 2; j%2 == 1 && n < len(m.Params) && slices.Contains(m.Keep, m.Params[n]) {
				continue
			}

			for _, t := range part {
				blank(t)
			}
		}
	}

	return out
}

// callArgs splits the argument list that code starts with into "(", argument, ",", argument, ")".
// It returns nil if there is no complete list.
func callArgs(src []byte, code []Token) [][]Token {
	if len(code) == 0 || !code[0].Is(src, "(") {
		return nil
	}

	var (
		res   = [][]Token{code[:1]}
		depth = 1
		start = 1
	)

	for i := 1; i < len(code); i++ {
		if code[i].Kind != TokenPunct {
			continue
		}

		switch src[code[i].Pos.Offset] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth--; depth == 0 {
				return append(res, code[start:i], code[i:i+1])
			}
		case ',':
			if depth == 1 {
				res = append(res, code[start:i], code[i:i+1])
				start = i + 1
			}
		case ';':
			if depth == 1 {
				return nil // not a call: do not run through the rest of the file
			}
		}
	}

	return nil
}

// codeTokens returns the tokens without comments and preprocessor lines.
func codeTokens(tokens []Token) []Token {
	res := make([]Token, 0, len(tokens))

	for _, t := range tokens {
		if !t.Directive && !t.IsComment() {
			res = append(res, t)
		}
	}

	return res
}

// blankBytes replaces all but line breaks by spaces.
func blankBytes(b []byte) {
	for i, c := range b {
		if c != '\n' && c != '\r' {
			b[i] = ' '
		}
	}
}
