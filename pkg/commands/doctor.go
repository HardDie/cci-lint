package commands

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
	"github.com/HardDie/cci-lint/pkg/tools"
)

func newDoctorCommand(o *rootOptions) *cobra.Command {
	var install bool

	cmd := &cobra.Command{
		Use:   "doctor [tools...]",
		Short: "Show the external tools that linters run, and install them",
		Long: `Show the external tools that linters run: their versions, paths and status.

With --install, download missing managed tools first. Without it, nothing is downloaded.
With no tool names, all tools are handled.

The exit code is 3 if a download fails, or if a tool that is named in the config or
on the command line can't be used. A missing tool counts only if tools.auto-install
is off, because "cci-lint run" installs it otherwise.`,
		Example: `  cci-lint doctor
  cci-lint doctor --install clang-tidy`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDoctor(cmd, o, args, install)
		},
	}

	cmd.Flags().BoolVar(&install, "install", false, "Download missing managed tools")

	return cmd
}

func runDoctor(cmd *cobra.Command, o *rootOptions, args []string, install bool) error {
	cfg, wd, err := o.loadConfig()
	if err != nil {
		return err
	}

	resolver, store, err := o.newToolResolver(cfg, wd, o.log())
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	names, err := doctorTools(resolver.Names(), args)
	if err != nil {
		return exitcodes.New(exitcodes.Failure, err)
	}

	ctx, stop := notifyContext(cmd.Context())
	defer stop()

	programs := make([]tools.Program, 0, len(names))

	var bad []string

	for _, name := range names {
		p := resolver.Resolve(ctx, name)
		failed := false

		// The tools don't depend on each other: a failed one doesn't stop the rest.
		if install && p.Status == tools.StatusMissing {
			p = resolver.Install(ctx, name)
			failed = !p.Usable()
		}

		p = resolver.Check(ctx, p)

		if ctx.Err() != nil {
			return exitcodes.New(exitcodes.Failure, errInterrupted)
		}

		if failed || (len(args) > 0 || isConfigured(cfg, name)) && isBroken(p, cfg) {
			bad = append(bad, name)
		}

		programs = append(programs, p)
	}

	printDoctor(o.stdout, store.Dir(), programs)

	if len(bad) > 0 {
		return exitcodes.New(exitcodes.Failure, fmt.Errorf("can't use %s", strings.Join(bad, ", ")))
	}

	return nil
}

// doctorTools returns the tools to handle, in the order of all.
func doctorTools(all, args []string) ([]string, error) {
	if len(args) == 0 {
		return all, nil
	}

	asked := map[string]bool{}
	for _, name := range args {
		asked[name] = true
	}

	var names []string

	for _, name := range all {
		if asked[name] {
			names = append(names, name)
			delete(asked, name)
		}
	}

	for _, name := range args {
		if asked[name] {
			return nil, fmt.Errorf("unknown tool %q, available: %s", name, strings.Join(all, ", "))
		}
	}

	return names, nil
}

// isConfigured tells whether the config file names the tool. The defaults ask for all tools,
// also for those that have no builds, and that is not a fault of the user.
func isConfigured(cfg *config.Config, name string) bool {
	_, ok := cfg.Tools.ByName[name]
	return ok
}

// isBroken tells whether "run" could not use the program.
func isBroken(p tools.Program, cfg *config.Config) bool {
	return !p.Usable() && (p.Status != tools.StatusMissing || !cfg.Tools.AutoInstall)
}

func printDoctor(w io.Writer, cache string, programs []tools.Program) {
	_, _ = fmt.Fprintf(w, "Cache: %s\n\n", cache)

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "TOOL\tSOURCE\tWANTED\tFOUND\tSTATUS\tPATH")

	var notes []string

	for _, p := range programs {
		wanted := p.Wanted
		if wanted == "" && p.Source != config.SourceManaged {
			wanted = "any"
		}

		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n",
			p.Name, p.Source, orDash(wanted), orDash(p.Found), p.Status, orDash(p.Path))

		if p.Err != nil {
			notes = append(notes, fmt.Sprintf("%s: %v", p.Name, p.Err))
		}
	}

	_ = tw.Flush()

	if len(notes) > 0 {
		_, _ = fmt.Fprintf(w, "\n%s\n", strings.Join(notes, "\n"))
	}
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}

	return s
}
