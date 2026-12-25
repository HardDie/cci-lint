// Package printers writes issues in the configured output formats.
package printers

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/result"
)

// Printer writes issues to every enabled format.
type Printer struct {
	formats config.Formats
	info    ToolInfo
	stdout  io.Writer
	stderr  io.Writer
	wd      string
}

// NewPrinter returns a printer; relative file paths resolve against wd.
func NewPrinter(formats config.Formats, info ToolInfo, stdout, stderr io.Writer, wd string) *Printer {
	if formats.IsEmpty() {
		formats.Text.Path = config.OutStdout
	}

	return &Printer{formats: formats, info: info, stdout: stdout, stderr: stderr, wd: wd}
}

// Print writes issues in each enabled format.
func (p *Printer) Print(issues []result.Issue) error {
	var (
		lines = newLineReader(p.wd)
		print = map[string]func(io.Writer) error{
			"text": func(w io.Writer) error { return PrintText(w, issues) },
			"tab":  func(w io.Writer) error { return PrintTab(w, issues) },
			"json": func(w io.Writer) error { return PrintJSON(w, issues) },
			"html": func(w io.Writer) error { return PrintHTML(w, issues, p.info, lines.line) },
			"sarif": func(w io.Writer) error {
				return PrintSarif(w, utf16Columns(issues, lines.line), p.info)
			},
			"checkstyle":   func(w io.Writer) error { return PrintCheckstyle(w, issues) },
			"code-climate": func(w io.Writer) error { return PrintCodeClimate(w, issues) },
			"junit-xml":    func(w io.Writer) error { return PrintJUnitXML(w, issues, p.formats.JUnitXML.Extended) },
			"teamcity":     func(w io.Writer) error { return PrintTeamCity(w, issues, p.info) },
		}
		errs []error
	)

	for _, format := range p.formats.Paths() {
		if *format.Path == "" {
			continue
		}

		if err := p.write(*format.Path, print[format.Name]); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", format.Name, err))
		}
	}

	return errors.Join(errs...)
}

// utf16Columns returns issues with columns that count UTF-16 units, as SARIF does, and not bytes.
func utf16Columns(issues []result.Issue, readLine func(file string, line int) (string, bool)) []result.Issue {
	res := slices.Clone(issues)

	for i := range res {
		pos := &res[i].Pos

		text, ok := readLine(pos.Filename, pos.Line)
		if !ok || pos.Column < 1 || pos.Column > len(text)+1 {
			continue
		}

		units := 0

		for _, r := range text[:pos.Column-1] {
			units++

			if r > 0xFFFF {
				units++
			}
		}

		pos.Column = units + 1
	}

	return res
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
