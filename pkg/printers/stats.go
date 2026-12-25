package printers

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"text/tabwriter"
	"time"

	"github.com/HardDie/cci-lint/pkg/result"
)

// PrintStats writes the number of issues per linter, most first.
func PrintStats(w io.Writer, issues []result.Issue) error {
	if len(issues) == 0 {
		_, err := fmt.Fprintln(w, "0 issues.")
		return err
	}

	counts := map[string]int{}
	for _, i := range issues {
		counts[i.FromLinter]++
	}

	if _, err := fmt.Fprintf(w, "%d issues:\n", len(issues)); err != nil {
		return err
	}

	for _, name := range byValue(counts) {
		if _, err := fmt.Fprintf(w, "* %s: %d\n", name, counts[name]); err != nil {
			return err
		}
	}

	return nil
}

// PrintTiming writes the time of each linter, longest first. Linters work on several files at
// once, so their sum is more than the time of the whole run.
func PrintTiming(w io.Writer, total time.Duration, linters map[string]time.Duration) error {
	var sum time.Duration
	for _, d := range linters {
		sum += d
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	_, _ = fmt.Fprintf(tw, "Run time: %s\nWork of the linters, all files together: %s\n", round(total), round(sum))

	for _, name := range byValue(linters) {
		_, _ = fmt.Fprintf(tw, "* %s\t%s\t%.1f%%\n", name, round(linters[name]), 100*float64(linters[name])/float64(max(sum, 1)))
	}

	return tw.Flush()
}

func round(d time.Duration) time.Duration {
	if d < time.Second {
		return d.Round(time.Millisecond / 10)
	}

	return d.Round(10 * time.Millisecond)
}

func byValue[V cmp.Ordered](m map[string]V) []string {
	return slices.SortedFunc(maps.Keys(m), func(a, b string) int {
		return cmp.Or(cmp.Compare(m[b], m[a]), cmp.Compare(a, b))
	})
}
