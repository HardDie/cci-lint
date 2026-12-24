package commands

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/signal"
	"path"
	"slices"
	"strings"
	"syscall"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/tools"
)

var errInterrupted = errors.New("interrupted")

// notifyContext returns a context that ends with SIGINT or SIGTERM.
func notifyContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
}

// newToolResolver returns a resolver that prints its downloads to stderr.
func (o *rootOptions) newToolResolver(cfg *config.Config, wd string, log logutils.Log) (*tools.Resolver, *tools.Store, error) {
	manifest, err := o.loadManifest()
	if err != nil {
		return nil, nil, err
	}

	store, err := tools.OpenStore(log.Child("tools"))
	if err != nil {
		return nil, nil, err
	}

	r := tools.NewResolver(manifest, store, cfg, wd)
	r.OnDownload = func(p tools.Program, f tools.File) { printDownload(o.stderr, p, f) }

	return r, store, nil
}

func printDownload(w io.Writer, p tools.Program, f tools.File) {
	_, _ = fmt.Fprintf(w, "Downloading %s %s: %s (%.1f MB)\n", p.Name, p.Wanted, path.Base(f.URL), float64(f.Size)/1e6)
}

// prepareTools returns the programs that the enabled linters need, by tool name.
// It installs missing ones if the config allows that.
//
// Without such linters it does nothing at all: problems with tools must not matter then.
func prepareTools(
	ctx context.Context, o *rootOptions, cfg *config.Config, wd string, enabled []*linter.Config, log logutils.Log,
) (map[string]tools.Program, error) {
	users := map[string][]string{} // linters by tool

	for _, lc := range enabled {
		for _, name := range lc.Tools {
			users[name] = append(users[name], lc.Name())
		}
	}

	if len(users) == 0 {
		return nil, nil
	}

	// Only here: linters don't watch for the end of ctx in all places, and the default
	// reaction to a signal stops them at once.
	ctx, stop := notifyContext(ctx)
	defer stop()

	resolver, _, err := o.newToolResolver(cfg, wd, log)
	if err != nil {
		return nil, err
	}

	var (
		names    = slices.Sorted(maps.Keys(users))
		programs = make(map[string]tools.Program, len(names))
		errs     []error
	)

	// Look at all the tools before a long download that may be in vain.
	for _, name := range names {
		p := resolver.Resolve(ctx, name)
		programs[name] = p

		if isBroken(p, cfg) {
			errs = append(errs, toolError(p, users[name]))
		}
	}

	for _, name := range names {
		if len(errs) > 0 || ctx.Err() != nil {
			break
		}

		if programs[name].Status == tools.StatusMissing {
			programs[name] = resolver.Install(ctx, name)
		}

		if p := programs[name]; !p.Usable() {
			errs = append(errs, toolError(p, users[name]))
		} else if p.Err != nil {
			log.Warnf("%s (%s): %v", name, p.Path, p.Err)
		}
	}

	if ctx.Err() != nil {
		return nil, errInterrupted // or the timeout, which the caller checks
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	return programs, nil
}

func toolError(p tools.Program, linters []string) error {
	return fmt.Errorf("%s, needed by %s: %w", p.Name, strings.Join(linters, ", "), p.Err)
}
