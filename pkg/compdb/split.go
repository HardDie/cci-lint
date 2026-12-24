package compdb

import (
	"errors"
	"strings"
)

// splitCommand splits the "command" of an entry into arguments.
//
// The quoting depends on the entry, not on the OS cci-lint runs on:
// a call made in a Windows directory ("C:\..." or "\\server\...") uses Windows rules,
// any other call uses POSIX shell rules.
func splitCommand(cmd string, windows bool) ([]string, error) {
	if windows {
		return splitWindows(cmd)
	}

	return splitPOSIX(cmd)
}

var errUnterminated = errors.New("unterminated quote")

// splitPOSIX splits like sh, without expansions.
func splitPOSIX(cmd string) ([]string, error) {
	var (
		args  []string
		cur   strings.Builder
		inArg bool
		quote byte // ', " or 0
	)

	for i := 0; i < len(cmd); i++ {
		c := cmd[i]

		switch {
		case quote == '\'':
			if c == quote {
				quote = 0
			} else {
				cur.WriteByte(c)
			}
		case c == '\\' && i+1 < len(cmd):
			next := cmd[i+1]
			if quote == '"' && strings.IndexByte("$`\"\\\n", next) < 0 {
				cur.WriteByte(c) // an ordinary character before anything else
				continue
			}

			i++

			if next != '\n' { // a line continuation
				cur.WriteByte(next)

				inArg = true
			}
		case quote == '"':
			if c == quote {
				quote = 0
			} else {
				cur.WriteByte(c)
			}
		case c == '\'' || c == '"':
			quote = c
			inArg = true
		case isSpace(c):
			if inArg {
				args = append(args, cur.String())
				cur.Reset()

				inArg = false
			}
		default:
			cur.WriteByte(c)

			inArg = true
		}
	}

	if quote != 0 {
		return nil, errUnterminated
	}

	if inArg {
		args = append(args, cur.String())
	}

	return args, nil
}

// splitWindows splits like the Microsoft C runtime:
// backslashes are special only before a double quote, single quotes never are.
func splitWindows(cmd string) ([]string, error) {
	var (
		args   []string
		cur    strings.Builder
		inArg  bool
		quoted bool
	)

	for i := 0; i < len(cmd); i++ {
		c := cmd[i]

		switch {
		case c == '\\':
			n := 1
			for i+n < len(cmd) && cmd[i+n] == '\\' {
				n++
			}

			i += n - 1
			inArg = true

			if i+1 == len(cmd) || cmd[i+1] != '"' {
				cur.WriteString(strings.Repeat(`\`, n))
				continue
			}

			// Pairs become one backslash; an odd one escapes the quote.
			cur.WriteString(strings.Repeat(`\`, n/2))

			if n%2 == 1 {
				cur.WriteByte('"')

				i++
			}
		case c == '"':
			inArg = true

			if quoted && i+1 < len(cmd) && cmd[i+1] == '"' { // "" inside quotes
				cur.WriteByte('"')

				i++

				continue
			}

			quoted = !quoted
		case isSpace(c) && !quoted:
			if inArg {
				args = append(args, cur.String())
				cur.Reset()

				inArg = false
			}
		default:
			cur.WriteByte(c)

			inArg = true
		}
	}

	if quoted {
		return nil, errUnterminated
	}

	if inArg {
		args = append(args, cur.String())
	}

	return args, nil
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}
