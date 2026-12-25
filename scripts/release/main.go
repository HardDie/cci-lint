// Command release builds and checks the files of a cci-lint release (ADR 008, ADR 014).
//
//	release build -os linux -arch arm64 -version v0.1.0   one archive into dist/
//	release smoke -os linux -arch arm64 -version v0.1.0   tests that archive
//	release checksums -version v0.1.0                     dist/SHA256SUMS of all six archives
//	release packages -version v0.1.0                      Homebrew formula and Scoop manifest
//	release check-tag -version v0.1.0                     may this tag be released?
//
// Run it from the root of the repo.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime"
)

// snapshotVersion is the version of builds that are not releases.
const snapshotVersion = "v0.0.0-snapshot"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:])

	stop()

	if err != nil {
		fmt.Fprintln(os.Stderr, "release:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: release build|smoke|checksums|packages|check-tag [flags]")
	}

	flags := flag.NewFlagSet("release "+args[0], flag.ContinueOnError)
	goos := flags.String("os", runtime.GOOS, "target: linux, darwin, windows")
	arch := flags.String("arch", runtime.GOARCH, "target: amd64, arm64")
	version := flags.String("version", snapshotVersion, "the tag, such as v0.1.0")
	dist := flags.String("dist", "dist", "directory of the archives")
	bin := flags.String("bin", "", "smoke: also copy the tested program to this path")

	if err := flags.Parse(args[1:]); err != nil {
		return err
	}

	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}

	if !versionRE.MatchString(*version) {
		return fmt.Errorf("version %q is not like v1.2.3 or v1.2.3-rc.1", *version)
	}

	t := target{OS: *goos, Arch: *arch}
	if !t.known() {
		return fmt.Errorf("unsupported target %s", t)
	}

	switch args[0] {
	case "build":
		return build(ctx, *dist, *version, t)
	case "smoke":
		return smoke(ctx, *dist, *version, t, *bin)
	case "checksums":
		return writeChecksums(*dist, *version)
	case "packages":
		return writePackages(*dist, *version, ".")
	case "check-tag":
		return checkTag(".", *version)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}
