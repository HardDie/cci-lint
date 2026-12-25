package printers

import (
	"fmt"
	"io"

	"github.com/HardDie/cci-lint/pkg/result"
)

// PrintText writes one line per issue: "file:line:col: text (linter)".
// The column is left out when unknown.
func PrintText(w io.Writer, issues []result.Issue) error {
	for _, i := range issues {
		pos := fmt.Sprintf("%s:%d", i.Pos.Filename, i.Pos.Line)
		if i.Pos.Column > 0 {
			pos = fmt.Sprintf("%s:%d", pos, i.Pos.Column)
		}

		if _, err := fmt.Fprintf(w, "%s: %s (%s)\n", pos, i.TextWithRules(), i.FromLinter); err != nil {
			return err
		}
	}

	return nil
}
