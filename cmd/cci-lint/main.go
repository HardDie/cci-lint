// Command cci-lint is a fast linters runner for C and C++.
package main

import (
	"os"

	"github.com/HardDie/cci-lint/pkg/commands"
)

// Set at link time by release builds: -ldflags "-X main.version=v0.1.0 ...".
var (
	version = ""
	commit  = ""
	date    = ""
)

func main() { os.Exit(commands.Main(version, commit, date)) }
