package commands

import (
	"fmt"
	"io"
	"time"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/printers"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/standards"
)

// report writes what "run" found, and its statistics.
type report struct {
	printer *printers.Printer
	stderr  io.Writer
	output  config.Output
	start   time.Time
	timing  *linter.Timing // nil if not asked for
}

func (r *report) print(issues []result.Issue) error {
	if err := r.printer.Print(issues); err != nil {
		return fmt.Errorf("can't print issues: %w", err)
	}

	// On stderr, because stdout may be read by a program.
	if r.output.ShowStats {
		if err := printers.PrintStats(r.stderr, issues); err != nil {
			return err
		}
	}

	if r.output.ShowTiming {
		return printers.PrintTiming(r.stderr, time.Since(r.start), r.timing.All())
	}

	return nil
}

func toolInfo(version string, enabled []*linter.Config, active []*standards.Standard) printers.ToolInfo {
	info := printers.ToolInfo{Version: version, Standards: active}
	for _, lc := range enabled {
		info.Linters = append(info.Linters, printers.LinterInfo{Name: lc.Name(), Desc: lc.Linter.Desc(), URL: lc.URL})
	}

	return info
}
