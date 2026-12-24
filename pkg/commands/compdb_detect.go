package commands

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"

	"github.com/HardDie/cci-lint/pkg/buildsys"
	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
)

var errNoBuildSystem = errors.New("no known build system found; " +
	"run \"cci-lint compdb synth\" to write a database from the fallback flags in the config, " +
	"or \"cci-lint compdb wrap -- <build command>\" to record your own build")

func newCompdbDetectCommand(o *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "detect [directory]",
		Short: "Find the build system and print how to export a database from it",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			dir := "."
			if len(args) > 0 {
				dir = filepath.Clean(args[0])
			}

			systems, err := buildsys.Detect(dir, runtime.GOOS)
			if err != nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			dbs, err := compdb.Find(dir)
			if err != nil {
				return exitcodes.New(exitcodes.Failure, err)
			}

			for _, db := range dbs {
				_, _ = fmt.Fprintf(o.stdout, "Database already exists: %s\n", db)
			}

			if len(systems) == 0 {
				// With a database in place there is nothing left to do.
				if len(dbs) > 0 {
					return nil
				}

				return exitcodes.New(exitcodes.Failure, errNoBuildSystem)
			}

			if len(dbs) > 0 {
				_, _ = fmt.Fprint(o.stdout, "To create it again, use the commands below.\n\n")
			}

			if dir != "." {
				_, _ = fmt.Fprintf(o.stdout, "Run the commands in %s\n\n", dir)
			}

			if len(systems) > 1 {
				_, _ = fmt.Fprintf(o.stdout, "Found %d build systems, best choice first.\n\n", len(systems))
			}

			printBuildSystems(o.stdout, systems)

			return nil
		},
	}
}

func printBuildSystems(w io.Writer, systems []buildsys.System) {
	for i, s := range systems {
		if i > 0 {
			_, _ = fmt.Fprintln(w)
		}

		_, _ = fmt.Fprintf(w, "%s (found %s)\n", s.Name, s.Marker)

		for _, st := range s.Steps {
			_, _ = fmt.Fprintf(w, "  %s\n%s\n", st.Text, indent(st.Code, "    "))
		}

		if s.Note != "" {
			_, _ = fmt.Fprintf(w, "  Note:\n%s\n", indent(s.Note, "    "))
		}
	}
}

func indent(s, prefix string) string {
	return prefix + strings.ReplaceAll(s, "\n", "\n"+prefix)
}
