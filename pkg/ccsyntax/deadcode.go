package ccsyntax

import (
	"bytes"
	"strings"
)

// BlankConstantConditionals blanks code that `#if 0` and `#if 1 ... #else` disable.
//
// It is a measuring aid for the parse spike, not a preprocessor.
// Dead lines and the directives that disable them become spaces.
// Line breaks are kept, so line numbers do not move.
// An `#elif` after `#if 0` becomes `#if`, so its branch stays live.
// Other conditionals are left as they are.
// The result reports whether anything changed.
func BlankConstantConditionals(src []byte) ([]byte, bool) {
	const (
		kindOther = iota
		kindZero
		kindOne
	)

	type frame struct {
		outerDead bool
		kind      int
		dead      bool
	}

	var (
		stack   []frame
		out     = make([]byte, 0, len(src))
		changed bool
	)

	curDead := func() bool {
		if len(stack) == 0 {
			return false
		}

		top := stack[len(stack)-1]

		return top.outerDead || top.dead
	}

	for rest := src; len(rest) > 0; {
		var line []byte

		if i := bytes.IndexByte(rest, '\n'); i >= 0 {
			line, rest = rest[:i+1], rest[i+1:]
		} else {
			line, rest = rest, nil
		}

		blank := curDead()
		kw, expr, kwAt := directive(line)

		switch kw {
		case "if", "ifdef", "ifndef":
			k := kindOther

			if kw == "if" {
				switch expr {
				case "0":
					k = kindZero
				case "1":
					k = kindOne
				}
			}

			outer := curDead()
			stack = append(stack, frame{outerDead: outer, kind: k, dead: k == kindZero})
			blank = outer || k != kindOther
		case "elif", "elifdef", "elifndef", "else":
			if len(stack) == 0 {
				break
			}

			top := &stack[len(stack)-1]
			blank = top.outerDead

			switch top.kind {
			case kindZero:
				if top.dead && kw != "else" && !top.outerDead {
					// "#elif X" -> "#if   X": same length, opens a normal conditional.
					line = append([]byte(nil), line...)
					copy(line[kwAt:], strings.TrimPrefix(kw, "el")+"  ")

					top.kind = kindOther
					top.dead = false
					changed = true

					break
				}

				top.dead = false
				blank = true
			case kindOne:
				top.dead = true
				blank = true
			}
		case "endif":
			if len(stack) == 0 {
				break
			}

			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			blank = top.outerDead || top.kind != kindOther
		}

		if blank {
			changed = true

			for _, b := range line {
				if b == '\n' || b == '\r' {
					out = append(out, b)
				} else {
					out = append(out, ' ')
				}
			}

			continue
		}

		out = append(out, line...)
	}

	return out, changed
}

// directive parses a preprocessor line into its keyword and expression.
//
// kwAt is the byte offset of the keyword in line.
// Comments after the expression are dropped.
func directive(line []byte) (kw, expr string, kwAt int) {
	i := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}

	if i >= len(line) || line[i] != '#' {
		return "", "", 0
	}

	i++
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}

	kwAt = i
	for i < len(line) && (line[i] >= 'a' && line[i] <= 'z') {
		i++
	}

	kw = string(line[kwAt:i])
	expr = string(line[i:])

	if j := strings.Index(expr, "//"); j >= 0 {
		expr = expr[:j]
	}

	if j := strings.Index(expr, "/*"); j >= 0 {
		expr = expr[:j]
	}

	return kw, strings.TrimSpace(expr), kwAt
}
