package linter

import (
	"context"
	"errors"
	"slices"

	"github.com/HardDie/cci-lint/pkg/result"
)

// Group is one linter that several tools check: see ADR 020. Its parts have the same name.
type Group struct {
	Parts []*Config
}

// Combine returns the entry for a linter that has a part in each of the entries.
func Combine(parts ...*Config) *Config {
	c := *parts[0]
	c.Linter = &Group{Parts: parts}
	c.Tools = nil

	for _, p := range parts {
		c.Tools = append(c.Tools, p.Tools...)
		c.UsesFlags = c.UsesFlags || p.UsesFlags
	}

	return &c
}

// Name returns the name of the linter.
func (g *Group) Name() string { return g.Parts[0].Name() }

// Desc returns the description of the first part.
func (g *Group) Desc() string { return g.Parts[0].Linter.Desc() }

// Run runs the parts one after the other. "run" uses Split instead, so that they share processes with others.
func (g *Group) Run(ctx context.Context, lc *Context) ([]result.Issue, error) {
	var (
		issues []result.Issue
		errs   []error
	)

	for _, p := range g.Parts {
		found, err := p.Linter.Run(ctx, lc)
		issues, errs = append(issues, found...), append(errs, err)
	}

	return issues, errors.Join(errs...)
}

// Split replaces groups with their parts, so that the package of each tool can merge its own.
func Split(lcs []*Config) []*Config {
	var res []*Config

	for _, lc := range lcs {
		if g, ok := lc.Linter.(*Group); ok {
			res = slices.Concat(res, g.Parts)
		} else {
			res = append(res, lc)
		}
	}

	return res
}
