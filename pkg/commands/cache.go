package commands

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/HardDie/cci-lint/pkg/cache"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/toolrun"
	"github.com/HardDie/cci-lint/pkg/tools"
)

func newCacheCommand(o *rootOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cache",
		Short: "Show or delete the cached results",
		Long: "Show or delete the results that \"run\" keeps for files that do not change.\n" +
			"The directory can be set with " + cache.EnvDir + ". Installed tools are not a part of it.",
	}

	cmd.AddCommand(
		&cobra.Command{
			Use:   "status",
			Short: "Print the directory and the size of the cache",
			Args:  cobra.NoArgs,
			RunE: func(*cobra.Command, []string) error {
				store, err := cache.Open(o.log())
				if err != nil {
					return exitcodes.New(exitcodes.Failure, err)
				}

				status, err := store.Status()
				if err != nil {
					return exitcodes.New(exitcodes.Failure, err)
				}

				_, _ = fmt.Fprintf(o.stdout, "Dir: %s\nResults: %d\nSize: %.1f MB\n",
					store.Dir(), status.Results, float64(status.Size)/1e6)

				return nil
			},
		},
		&cobra.Command{
			Use:   "clean",
			Short: "Delete the cached results",
			Args:  cobra.NoArgs,
			RunE: func(*cobra.Command, []string) error {
				store, err := cache.Open(o.log())
				if err == nil {
					err = store.Clean()
				}

				if err != nil {
					return exitcodes.New(exitcodes.Failure, err)
				}

				return nil
			},
		},
	)

	return cmd
}

// newCache returns the cache for a run, or nil without one. A problem with it is only a warning.
func newCache(cfg *config.Config, info BuildInfo, log logutils.Log) *toolrun.Cache {
	if !cfg.Run.Cache {
		return nil
	}

	log = log.Child("cache")

	store, err := cache.Open(log)
	if err != nil {
		log.Warnf("results are not cached: %v", err)
		return nil
	}

	program, err := programHash()
	if err != nil {
		log.Warnf("results are not cached: %v", err)
		return nil
	}

	settings, err := json.Marshal([]any{cfg.Linters.Settings, cfg.Linters.Custom, cfg.Run.Macros, cfg.Run.NoReturn})
	if err != nil {
		log.Warnf("results are not cached: %v", err)
		return nil
	}

	res := toolrun.NewCache(store, info.Version+" "+program, log)
	res.Settings = string(settings)

	return res
}

// programHash identifies this binary. The version does not: a development build and one with
// plugins may have the same one.
func programHash() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}

	f, err := os.Open(exe)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

// newPool returns the pool with the time limits of the config.
func newPool(cfg *config.Config, programs map[string]tools.Program) *toolrun.Pool {
	pool := toolrun.NewPool(cfg.Run.Concurrency)
	pool.Limits = toolrun.Limits{Default: cfg.Tools.Timeout, ByPath: map[string]time.Duration{}}

	for name, p := range programs {
		pool.Limits.ByPath[p.Path] = cfg.Tools.TimeoutOf(name)
	}

	return pool
}
