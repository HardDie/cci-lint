package printers

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/HardDie/cci-lint/pkg/result"
)

// tabCell keeps a value inside its cell: tabwriter gives a meaning to all of these characters.
var tabCell = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ", "\t", " ", "\v", " ", "\f", " ")

// PrintTab writes one line per issue in aligned columns: position, linter, text.
// The column number is left out when unknown.
func PrintTab(w io.Writer, issues []result.Issue) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	for _, i := range issues {
		pos := fmt.Sprintf("%s:%d", tabCell.Replace(i.Pos.Filename), i.Pos.Line)
		if i.Pos.Column > 0 {
			pos = fmt.Sprintf("%s:%d", pos, i.Pos.Column)
		}

		_, err := fmt.Fprintf(tw, "%s\t%s\t%s\n", pos, tabCell.Replace(i.FromLinter), tabCell.Replace(i.TextWithRules()))
		if err != nil {
			return err
		}
	}

	return tw.Flush()
}
