// Package toolrun runs external tools for linters: processes, their limit and their output (see ADR 005).
package toolrun

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/HardDie/cci-lint/pkg/result"
)

// waitDelay is how long to wait for the output of a killed tool, which its children may hold.
const waitDelay = 2 * time.Second

// Cmd is one call of a tool.
type Cmd struct {
	Path string
	Args []string
	// Dir is the working directory; "" means the current one.
	Dir string
	// Env is added to the environment of cci-lint.
	Env   []string
	Stdin []byte
	// Timeout replaces the limit that the pool has for the program; NoTimeout means none.
	Timeout time.Duration
}

// NoTimeout is for a Cmd whose work grows with the project, not with one file.
const NoTimeout time.Duration = -1

// ErrTimeout is in the error of a process that took longer than its limit.
var ErrTimeout = errors.New("killed after the time limit")

// Output is what a finished tool left.
type Output struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

// Pool limits how many tool processes run at once, across all linters of a run.
// A nil Pool has the limit of the number of CPUs per ForEach.
type Pool struct {
	// Exec starts the process; tests replace it.
	Exec func(ctx context.Context, cmd Cmd) (*Output, error)
	// Limits tell how long one process may take.
	Limits Limits

	sem chan struct{}
}

// Limits are the times that one process may take, without the wait for a slot; 0 means any time.
type Limits struct {
	Default time.Duration
	// ByPath replaces Default for programs.
	ByPath map[string]time.Duration
}

func (l *Limits) of(cmd *Cmd) time.Duration {
	if cmd.Timeout != 0 {
		return max(cmd.Timeout, 0)
	}

	if d, ok := l.ByPath[cmd.Path]; ok {
		return d
	}

	return l.Default
}

// NewPool returns a pool; size <= 0 means the number of CPUs.
func NewPool(size int) *Pool {
	if size <= 0 {
		size = runtime.NumCPU()
	}

	return &Pool{Exec: execute, sem: make(chan struct{}, size)}
}

// Observe returns a pool with the same slots that calls fn with the time of each process,
// without the wait for a slot.
func (p *Pool) Observe(fn func(time.Duration)) *Pool {
	if p == nil {
		return nil
	}

	return &Pool{sem: p.sem, Limits: p.Limits, Exec: func(ctx context.Context, cmd Cmd) (*Output, error) {
		start := time.Now()
		defer func() { fn(time.Since(start)) }()

		return p.Exec(ctx, cmd)
	}}
}

func (p *Pool) size() int {
	if p == nil {
		return runtime.NumCPU()
	}

	return cap(p.sem)
}

// Run waits for a free slot and runs cmd to its end.
//
// Any exit code is a result, not an error: most linters exit with 1 when they find something.
// An error means that the tool did not start, was killed by a signal, or that ctx is done.
func (p *Pool) Run(ctx context.Context, cmd Cmd) (*Output, error) {
	if p == nil {
		return execute(ctx, cmd)
	}

	release, err := p.acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer release()

	limit := p.Limits.of(&cmd)
	if limit <= 0 {
		return p.Exec(ctx, cmd)
	}

	limited, cancel := context.WithTimeout(ctx, limit)
	defer cancel()

	out, err := p.Exec(limited, cmd)
	if err != nil && ctx.Err() == nil && limited.Err() != nil {
		return nil, fmt.Errorf("%s: %w of %s", filepath.Base(cmd.Path), ErrTimeout, limit)
	}

	return out, err
}

// Do waits for a free slot and calls fn. It is for work of cci-lint itself, so that it counts for
// the limit like a process. fn must not use the pool: it would wait for its own slot.
func (p *Pool) Do(ctx context.Context, fn func()) error {
	if p != nil {
		release, err := p.acquire(ctx)
		if err != nil {
			return err
		}
		defer release()
	}

	fn()

	return nil
}

func (p *Pool) acquire(ctx context.Context) (release func(), err error) {
	select {
	case p.sem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	if err := ctx.Err(); err != nil {
		<-p.sem
		return nil, err
	}

	return func() { <-p.sem }, nil
}

func execute(ctx context.Context, cmd Cmd) (*Output, error) {
	c := exec.CommandContext(ctx, cmd.Path, cmd.Args...)
	c.Dir = cmd.Dir
	c.WaitDelay = waitDelay
	// Messages are parsed, so they must not be translated.
	c.Env = slices.Concat(os.Environ(), []string{"LC_ALL=C"}, cmd.Env)

	if cmd.Stdin != nil {
		c.Stdin = bytes.NewReader(cmd.Stdin)
	}

	var stdout, stderr bytes.Buffer
	c.Stdout, c.Stderr = &stdout, &stderr

	err := c.Run()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	out := &Output{Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.Exited() {
		out.ExitCode = exitErr.ExitCode()
		return out, nil
	}

	if err != nil {
		return nil, fmt.Errorf("can't run %s: %w%s", cmd.Path, err, hint(out.Stderr))
	}

	return out, nil
}

// Failure is the error for a tool that ended without a usable result.
func (o *Output) Failure(tool string) error {
	text := o.Stderr
	if len(bytes.TrimSpace(text)) == 0 {
		text = o.Stdout
	}

	return fmt.Errorf("%s failed with exit code %d%s", tool, o.ExitCode, hint(text))
}

// hint is the start of the output of a failed tool, for an error message.
func hint(out []byte) string {
	const maxLines = 5

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return ""
	}

	if len(lines) > maxLines {
		lines = append(lines[:maxLines], "...")
	}

	return ": " + strings.Join(lines, "\n")
}

// ForEach calls fn for all items in parallel and collects the issues in the order of the items.
// A failed item does not stop the others; the errors are joined. When ctx is done, it stops.
func ForEach[T any](
	ctx context.Context, p *Pool, items []T, fn func(ctx context.Context, item T) ([]result.Issue, error),
) ([]result.Issue, error) {
	return ForEachBy(ctx, p, items, nil, fn)
}

// ForEachBy is ForEach that starts with the items of the highest cost. A long one that starts
// last would run alone at the end, while the other slots are empty.
func ForEachBy[T any](
	ctx context.Context, p *Pool, items []T, cost func(item T) int64,
	fn func(ctx context.Context, item T) ([]result.Issue, error),
) ([]result.Issue, error) {
	var (
		wg     sync.WaitGroup
		issues = make([][]result.Issue, len(items))
		errs   = make([]error, len(items))
		next   = make(chan int)
	)

	for range min(p.size(), len(items)) {
		wg.Go(func() {
			for i := range next {
				if ctx.Err() == nil {
					issues[i], errs[i] = fn(ctx, items[i])
				}
			}
		})
	}

	for _, i := range startOrder(ctx, p, items, cost) {
		next <- i
	}

	close(next)
	wg.Wait()

	if err := ctx.Err(); err != nil {
		return slices.Concat(issues...), err // not one error per item
	}

	return slices.Concat(issues...), errors.Join(errs...)
}

// startOrder returns the indexes of items, highest cost first. Equal ones keep their order.
func startOrder[T any](ctx context.Context, p *Pool, items []T, cost func(item T) int64) []int {
	order := make([]int, len(items))
	for i := range order {
		order[i] = i
	}

	if cost == nil || len(items) < 2 {
		return order
	}

	var (
		wg    sync.WaitGroup
		costs = make([]int64, len(items))
		next  = make(chan int)
	)

	for range min(p.size(), len(items)) {
		wg.Go(func() {
			for i := range next {
				if ctx.Err() == nil {
					costs[i] = cost(items[i])
				}
			}
		})
	}

	for i := range items {
		next <- i
	}

	close(next)
	wg.Wait()

	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(costs[b], costs[a]) })

	return order
}
