// Package lint runs the enabled linters.
package lint

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"runtime/debug"
	"sync"
	"time"

	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
)

// Runner schedules linters and collects their issues.
type Runner struct {
	log         logutils.Log
	concurrency int
}

// NewRunner returns a runner; concurrency <= 0 means the number of CPUs.
func NewRunner(log logutils.Log, concurrency int) *Runner {
	if concurrency <= 0 {
		concurrency = runtime.NumCPU()
	}

	return &Runner{log: log, concurrency: concurrency}
}

// Run executes every linter and returns all issues found.
// A failing linter does not stop the others; its error is joined into the returned error.
// Issues returned by a failing linter are kept.
func (r *Runner) Run(ctx context.Context, lcs []*linter.Config, lctx *linter.Context) ([]result.Issue, error) {
	var (
		mu     sync.Mutex
		wg     sync.WaitGroup
		issues []result.Issue
		errs   []error
	)

	sem := make(chan struct{}, r.concurrency)

	for _, lc := range lcs {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()

			found, err := r.runLinter(ctx, lc, lctx)

			mu.Lock()
			defer mu.Unlock()

			issues = append(issues, found...)

			if err != nil {
				errs = append(errs, fmt.Errorf("linter %s: %w", lc.Name(), err))
			}
		})
	}

	wg.Wait()

	return issues, errors.Join(errs...)
}

func (r *Runner) runLinter(ctx context.Context, lc *linter.Config, lctx *linter.Context) (issues []result.Issue, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
			r.log.Debugf("panic in linter %s: %v\n%s", lc.Name(), p, debug.Stack())
		}
	}()

	r.log.Debugf("running linter %s", lc.Name())

	child := *lctx
	child.Log = r.log.Child(lc.Name())

	if lctx.Timing != nil {
		child.Pool = lctx.Pool.Observe(func(d time.Duration) { lctx.Timing.Add(lc.Name(), d) })
	}

	return lc.Linter.Run(ctx, &child)
}
