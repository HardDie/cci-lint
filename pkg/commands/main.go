package commands

import (
	"runtime/debug"

	"github.com/HardDie/cci-lint/pkg/ccwrap"
)

// Main is the whole cci-lint program: it returns the exit code. The arguments are what was set
// at link time, or "". The programs that "cci-lint custom" generates call it too, so a change of
// its signature needs a change of the template in pkg/customcci.
func Main(version, commit, date string) int {
	// During "compdb wrap" this binary also runs under the names of compilers.
	if code, ok := ccwrap.RunShim(); ok {
		return code
	}

	return Execute(newBuildInfo(version, commit, date))
}

// newBuildInfo fills missing link-time values from the Go build info (module version, VCS stamp).
func newBuildInfo(version, commit, date string) BuildInfo {
	info := BuildInfo{Version: version, Commit: commit, Date: date}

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
