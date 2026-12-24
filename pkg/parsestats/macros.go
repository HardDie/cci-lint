package parsestats

import (
	"bytes"
	"fmt"
	"strings"
)

// Macro is a user-given macro that is expanded before parsing.
//
// It is a measuring aid for the parse spike, not a preprocessor.
// The spike uses it to see how many problems known macros cause,
// e.g. calling conventions (`APIENTRY`, `QDECL`) or inline keywords (`ID_INLINE`).
type Macro struct {
	Name string
	// Params is nil for an object-like macro.
	Params []string
	Body   string
}

// ParseMacro reads `NAME`, `NAME=BODY` or `NAME(a,b)=BODY`.
//
// Without `=BODY` the macro expands to nothing (unlike the compiler's -D, which gives 1).
func ParseMacro(spec string) (Macro, error) {
	head, body, _ := strings.Cut(spec, "=")

	m := Macro{Name: head, Body: body}

	if i := strings.IndexByte(head, '('); i >= 0 {
		if !strings.HasSuffix(head, ")") {
			return Macro{}, fmt.Errorf("macro %q: missing ')'", spec)
		}

		m.Name = head[:i]
		m.Params = []string{}

		if list := strings.TrimSpace(head[i+1 : len(head)-1]); list != "" {
			for _, p := range strings.Split(list, ",") {
				p = strings.TrimSpace(p)
				if !isIdent(p) {
					return Macro{}, fmt.Errorf("macro %q: bad parameter %q", spec, p)
				}

				m.Params = append(m.Params, p)
			}
		}
	}

	if !isIdent(m.Name) {
		return Macro{}, fmt.Errorf("macro %q: bad name", spec)
	}

	return m, nil
}

func isIdent(s string) bool {
	if s == "" || isDigit(s[0]) {
		return false
	}

	for i := 0; i < len(s); i++ {
		if !isIdentByte(s[i]) {
			return false
		}
	}

	return true
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isIdentByte(c byte) bool {
	return c == '_' || isDigit(c) || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// ExpandMacros replaces uses of the macros in src and reports whether anything changed.
//
// Comments, string and character literals, and preprocessor lines are copied as they are.
// A function-like macro expands only where its name is followed by `(`.
// Arguments are substituted as text; the result is not rescanned.
// Line breaks inside a replaced call are kept, so later line numbers do not move.
func ExpandMacros(src []byte, macros []Macro) ([]byte, bool) {
	if len(macros) == 0 {
		return src, false
	}

	defs := make(map[string]Macro, len(macros))
	for _, m := range macros {
		defs[m.Name] = m
	}

	var (
		out     = make([]byte, 0, len(src))
		changed bool
		bol     = true // only blanks since the last line break
	)

	for i := 0; i < len(src); {
		c := src[i]

		switch {
		case c == '\n':
			out = append(out, c)
			bol = true
			i++

			continue
		case c == ' ' || c == '\t' || c == '\r' || c == '\f' || c == '\v':
			out = append(out, c)
			i++

			continue
		case c == '#' && bol:
			end := directiveEnd(src, i)
			out = append(out, src[i:end]...)
			i = end

			continue
		}

		bol = false

		switch {
		case c == '/' && i+1 < len(src) && (src[i+1] == '/' || src[i+1] == '*'):
			end := commentEnd(src, i)
			out = append(out, src[i:end]...)
			i = end
		case c == '"' || c == '\'':
			end := literalEnd(src, i)
			out = append(out, src[i:end]...)
			i = end
		case isIdentByte(c) && !isDigit(c):
			end := i
			for end < len(src) && isIdentByte(src[end]) {
				end++
			}

			m, ok := defs[string(src[i:end])]
			if !ok {
				out = append(out, src[i:end]...)
				i = end

				continue
			}

			if m.Params == nil {
				out = append(out, m.Body...)
				i = end
				changed = true

				continue
			}

			args, after, ok := callArgs(src, end)
			if !ok {
				out = append(out, src[i:end]...)
				i = end

				continue
			}

			text := substitute(m, args)
			out = append(out, text...)

			// Keep line numbers: re-add line breaks the expansion dropped.
			if lost := bytes.Count(src[i:after], []byte{'\n'}) - strings.Count(text, "\n"); lost > 0 {
				out = append(out, bytes.Repeat([]byte{'\n'}, lost)...)
			}

			i = after
			changed = true
		case isDigit(c):
			// A number such as 1e10f: copy it whole, so its suffix is not read as a name.
			end := i
			for end < len(src) && (isIdentByte(src[end]) || src[end] == '.') {
				end++
			}

			out = append(out, src[i:end]...)
			i = end
		default:
			out = append(out, c)
			i++
		}
	}

	if !changed {
		return src, false
	}

	return out, true
}

// directiveEnd returns the end of the preprocessor line at i, with backslash continuations.
func directiveEnd(src []byte, i int) int {
	for i < len(src) {
		switch {
		case src[i] == '\\' && i+1 < len(src) && src[i+1] == '\n':
			i += 2
		case src[i] == '\\' && i+2 < len(src) && src[i+1] == '\r' && src[i+2] == '\n':
			i += 3
		case src[i] == '\n':
			return i
		default:
			i++
		}
	}

	return i
}

// commentEnd returns the end of the comment that starts at i.
func commentEnd(src []byte, i int) int {
	if src[i+1] == '/' {
		if j := bytes.IndexByte(src[i:], '\n'); j >= 0 {
			return i + j
		}

		return len(src)
	}

	if j := bytes.Index(src[i+2:], []byte("*/")); j >= 0 {
		return i + 2 + j + 2
	}

	return len(src)
}

// literalEnd returns the end of the string or character literal that starts at i.
func literalEnd(src []byte, i int) int {
	q := src[i]

	for j := i + 1; j < len(src); j++ {
		switch src[j] {
		case '\\':
			j++
		case q:
			return j + 1
		case '\n':
			return j
		}
	}

	return len(src)
}

// callArgs reads `( a, b )` after a macro name.
// It returns the arguments, the end of the call, and false if there is no call.
func callArgs(src []byte, i int) ([]string, int, bool) {
	for i < len(src) && (src[i] == ' ' || src[i] == '\t' || src[i] == '\r' || src[i] == '\n') {
		i++
	}

	if i >= len(src) || src[i] != '(' {
		return nil, 0, false
	}

	var (
		args  []string
		depth = 0
		start = i + 1
	)

	for j := i; j < len(src); j++ {
		switch src[j] {
		case '"', '\'':
			j = literalEnd(src, j) - 1
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				args = append(args, strings.TrimSpace(string(src[start:j])))
				return args, j + 1, true
			}
		case ',':
			if depth == 1 {
				args = append(args, strings.TrimSpace(string(src[start:j])))
				start = j + 1
			}
		}
	}

	return nil, 0, false
}

// substitute puts the arguments into the macro body, by whole identifiers.
func substitute(m Macro, args []string) string {
	if len(m.Params) == 0 || m.Body == "" {
		return m.Body
	}

	idx := make(map[string]int, len(m.Params))
	for k, p := range m.Params {
		idx[p] = k
	}

	var b strings.Builder

	body := m.Body
	for i := 0; i < len(body); {
		if !isIdentByte(body[i]) || isDigit(body[i]) {
			b.WriteByte(body[i])
			i++

			continue
		}

		end := i
		for end < len(body) && isIdentByte(body[end]) {
			end++
		}

		if k, ok := idx[body[i:end]]; ok {
			if k < len(args) {
				b.WriteString(args[k])
			}
		} else {
			b.WriteString(body[i:end])
		}

		i = end
	}

	return b.String()
}
