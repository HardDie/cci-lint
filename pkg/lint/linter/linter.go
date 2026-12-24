// Package linter defines the interface every linter implements (see ADR 005).
package linter

import (
	"context"

	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
)

// Linter is a native analyzer or a wrapped external tool.
type Linter interface {
	Name() string
	Desc() string
	Run(ctx context.Context, lc *Context) ([]result.Issue, error)
}

// Context is what a linter gets for one run.
type Context struct {
	// Files are absolute paths of the C/C++ files to lint, sorted.
	Files []string
	Log   logutils.Log
}
