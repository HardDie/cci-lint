// Package ccformatters has the formatters: the registry, and what "fmt" and "run" do with them (see ADR 005).
package ccformatters

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/HardDie/cci-lint/pkg/ccformatters/clangformat"
	"github.com/HardDie/cci-lint/pkg/ccformatters/layout"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

// Formatter rewrites source code.
type Formatter interface {
	Name() string
	Desc() string
	// Tools are the names of the external tools that Format takes from linter.Context.
	Tools() []string
	// Format returns the new content of file, an absolute path. It must not change src.
	//
	// The error should not name the file: equal errors of many files are reported once.
	Format(ctx context.Context, lc *linter.Context, file string, src []byte) ([]byte, error)
}

// Builder returns all formatters, configured from cfg.
type Builder func(cfg *config.Config) []Formatter

// Build returns the built-in formatters. Keep them in alphabetical order.
func Build(cfg *config.Config) []Formatter {
	return []Formatter{
		clangformat.New(&cfg.Formatters.Settings.ClangFormat),
		layout.New(&cfg.Formatters.Settings.Layout),
	}
}

// Enabled returns the formatters of all that "formatters.enable" names, in the order of all.
func Enabled(cfg *config.Config, all []Formatter) ([]Formatter, error) {
	for key, names := range map[string][]string{"enable": cfg.Formatters.Enable, "disable": cfg.Formatters.Disable} {
		for _, name := range names {
			if !Has(all, name) {
				return nil, fmt.Errorf("formatters.%s: unknown formatter %q", key, name)
			}
		}
	}

	for _, name := range cfg.Formatters.Disable {
		if slices.Contains(cfg.Formatters.Enable, name) {
			return nil, fmt.Errorf("formatter %q is both enabled and disabled", name)
		}
	}

	if err := cfg.Formatters.Validate(); err != nil {
		return nil, err
	}

	var res []Formatter

	for _, f := range all {
		if slices.Contains(cfg.Formatters.Enable, f.Name()) {
			res = append(res, f)
		}
	}

	return res, nil
}

// Has reports whether there is a formatter with that name.
func Has(all []Formatter, name string) bool {
	return slices.ContainsFunc(all, func(f Formatter) bool { return f.Name() == name })
}

// Change is a file that formatting changes.
type Change struct {
	File     string
	Old, New []byte
}

// Format runs the formatters, one after another, on each of lc.Files. It writes nothing.
//
// Changes come in the order of the files. Files that failed are left out and described by the error.
func Format(ctx context.Context, lc *linter.Context, formatters []Formatter) ([]Change, error) {
	var (
		changes = make([]*Change, len(lc.Files))
		errs    = make([]error, len(lc.Files))
		indexes = make([]int, len(lc.Files))
	)

	for i := range indexes {
		indexes[i] = i
	}

	_, err := toolrun.ForEach(ctx, lc.Pool, indexes, func(ctx context.Context, i int) ([]result.Issue, error) {
		changes[i], errs[i] = formatFile(ctx, lc, formatters, lc.Files[i])
		return nil, nil
	})
	if err == nil {
		err = joinErrors(lc.Files, errs)
	}

	var res []Change

	for _, c := range changes {
		if c != nil {
			res = append(res, *c)
		}
	}

	return res, err
}

// formatFile returns nil if the file stays as it is.
func formatFile(ctx context.Context, lc *linter.Context, formatters []Formatter, file string) (*Change, error) {
	src, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	res := src

	for _, f := range formatters {
		out, err := f.Format(ctx, lc, file, res)
		if err != nil {
			return nil, err
		}

		if len(out) == 0 && len(res) > 0 {
			return nil, fmt.Errorf("%s returned nothing", f.Name())
		}

		res = out
	}

	if bytes.Equal(src, res) {
		return nil, nil
	}

	return &Change{File: file, Old: src, New: res}, nil
}

// joinErrors reports each message once: a bad style fails in the same way for every file.
func joinErrors(files []string, errs []error) error {
	const maxMessages = 10

	type group struct {
		file  string
		err   error
		count int
	}

	var (
		groups []*group
		byText = map[string]*group{}
	)

	for i, err := range errs {
		if err == nil {
			continue
		}

		g := byText[err.Error()]
		if g == nil {
			g = &group{file: files[i], err: err}
			byText[err.Error()] = g
			groups = append(groups, g)
		}

		g.count++
	}

	var res []error

	for i, g := range groups {
		if i == maxMessages {
			res = append(res, fmt.Errorf("and %d more errors", len(groups)-i))
			break
		}

		if g.count > 1 {
			res = append(res, fmt.Errorf("%s and %d more: %w", g.file, g.count-1, g.err))
		} else {
			res = append(res, fmt.Errorf("%s: %w", g.file, g.err))
		}
	}

	return errors.Join(res...)
}
