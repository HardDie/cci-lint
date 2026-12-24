// Package printers writes issues in the configured output formats.
package printers

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/result"
)

// Printer writes issues to every enabled format.
type Printer struct {
	formats config.Formats
	stdout  io.Writer
	stderr  io.Writer
	wd      string
}

// NewPrinter returns a printer; relative file paths resolve against wd.
func NewPrinter(formats config.Formats, stdout, stderr io.Writer, wd string) *Printer {
	if formats.IsEmpty() {
		formats.Text.Path = config.OutStdout
	}

	return &Printer{formats: formats, stdout: stdout, stderr: stderr, wd: wd}
}

// Print writes issues in each enabled format.
func (p *Printer) Print(issues []result.Issue) error {
	var errs []error

	if p.formats.Text.Path != "" {
		errs = append(errs, p.write(p.formats.Text.Path, func(w io.Writer) error {
			return PrintText(w, issues)
		}))
	}

	if p.formats.JSON.Path != "" {
		errs = append(errs, p.write(p.formats.JSON.Path, func(w io.Writer) error {
			return PrintJSON(w, issues)
		}))
	}

	return errors.Join(errs...)
}

func (p *Printer) write(path string, fn func(io.Writer) error) error {
	switch path {
	case config.OutStdout:
		return fn(p.stdout)
	case config.OutStderr:
		return fn(p.stderr)
	}

	if !filepath.IsAbs(path) {
		path = filepath.Join(p.wd, path)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("can't create output file: %w", err)
	}

	return errors.Join(fn(f), f.Close())
}
