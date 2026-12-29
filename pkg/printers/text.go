package printers

import (
	"fmt"
	"io"
	"os"

	"github.com/HardDie/cci-lint/pkg/result"
)

// PrintText writes one line per issue: "file:line:col: text (linter)".
// The column is left out when unknown.
//
// On a terminal, messages without a linter are yellow.
func PrintText(w io.Writer, issues []result.Issue) error {
	return printText(w, issues, isTerminal(w))
}

const (
	yellow     = "\x1b[33m"
	resetColor = "\x1b[0m"
	noRule     = "[no rule for this message yet]"
)

// isTerminal follows https://no-color.org too.
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok || os.Getenv("NO_COLOR") != "" {
		return false
	}

	info, err := f.Stat()

	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func printText(w io.Writer, issues []result.Issue, color bool) error {
	for _, i := range issues {
		pos := fmt.Sprintf("%s:%d", i.Pos.Filename, i.Pos.Line)
		if i.Pos.Column > 0 {
			pos = fmt.Sprintf("%s:%d", pos, i.Pos.Column)
		}

		line := fmt.Sprintf("%s: %s (%s)", pos, i.TextWithRules(), i.FromLinter)
		if i.NoRule {
			line += " " + noRule
			if color {
				line = yellow + line + resetColor
			}
		}

		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}

	return nil
}
