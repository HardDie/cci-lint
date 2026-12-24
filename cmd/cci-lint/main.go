// Command cci-lint is a fast linters runner for C and C++.
package main

import (
	"os"
	"runtime/debug"

	"github.com/HardDie/cci-lint/pkg/ccwrap"
	"github.com/HardDie/cci-lint/pkg/commands"
)

// Set at link time by release builds: -ldflags "-X main.version=v0.1.0 ...".
var (
	version = ""
	commit  = ""
	date    = ""
)

func main() {
	// During "compdb wrap" this binary also runs under the names of compilers.
	if code, ok := ccwrap.RunShim(); ok {
		os.Exit(code)
	}

	os.Exit(commands.Execute(buildInfo()))
}

// buildInfo fills missing link-time values from the Go build info (module version, VCS stamp).
func buildInfo() commands.BuildInfo {
	info := commands.BuildInfo{Version: version, Commit: commit, Date: date}

	bi, ok := debug.ReadBuildInfo()
	if ok {
		info.GoVersion = bi.GoVersion

		if info.Version == "" && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
			info.Version = bi.Main.Version
		}

		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				if info.Commit == "" {
					info.Commit = s.Value
				}
			case "vcs.time":
				if info.Date == "" {
					info.Date = s.Value
				}
			}
		}
	}

	if info.Version == "" {
		info.Version = "dev"
	}

	if info.Commit == "" {
		info.Commit = "unknown"
	}

	if info.Date == "" {
		info.Date = "unknown"
	}

	return info
}
