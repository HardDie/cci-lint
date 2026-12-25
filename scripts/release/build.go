package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	mainPackage = "./cmd/cci-lint"
	// linuxImage has the C toolchain of the static Linux builds. Its Go is the one of go.mod:
	// change both together.
	linuxImage = "golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa"
	// macOSVersion is the oldest macOS that this Go supports.
	macOSVersion = "13.0"
)

// build compiles cci-lint for t and packs it into dist.
func build(ctx context.Context, dist, version string, t target) error {
	// cgo needs the C compiler of the target; only Linux builds bring theirs (ADR 008).
	if t.OS != "linux" && t.OS != runtime.GOOS {
		return fmt.Errorf("%s builds need a %s machine", t.OS, t.OS)
	}

	if err := checkGoVersion(ctx); err != nil {
		return err
	}

	commit, err := output(ctx, "git", "rev-parse", "HEAD")
	if err != nil {
		return err
	}

	// The date of the commit, so that a second build gives the same file.
	date, err := output(ctx, "git", "show", "-s", "--format=%ct", "HEAD")
	if err != nil {
		return err
	}

	seconds, err := parseUnix(date)
	if err != nil {
		return err
	}

	stage := filepath.Join(dist, "build", t.String())
	if err := os.RemoveAll(stage); err != nil {
		return err
	}

	if err := os.MkdirAll(stage, 0o755); err != nil {
		return err
	}

	licenses, err := thirdPartyLicenses(ctx, t)
	if err != nil {
		return err
	}

	program := filepath.Join(stage, t.program())
	args := buildArgs(t, version, commit, seconds.Format(time.RFC3339), program)

	if t.OS == "linux" {
		err = buildInDocker(ctx, t, args)
	} else {
		err = buildHere(ctx, t, args)
	}

	if err != nil {
		return err
	}

	files := []packed{
		{name: t.program(), path: program, mode: 0o755},
		{name: "README.md", path: "README.md", mode: 0o644},
		{name: "LICENSE", path: "LICENSE", mode: 0o644},
		{name: "THIRD-PARTY-LICENSES.txt", data: licenses, mode: 0o644},
	}

	out := filepath.Join(dist, t.archive(version))
	if err := pack(out, t.dir(version), files, seconds); err != nil {
		return err
	}

	fmt.Println(out)

	return nil
}

// buildArgs are the arguments of the go command.
func buildArgs(t target, version, commit, date, out string) []string {
	ldflags := []string{
		"-s", "-w",
		"-X main.version=" + version,
		"-X main.commit=" + commit,
		"-X main.date=" + date,
	}

	args := []string{"build", "-trimpath", "-buildvcs=false"}

	switch t.OS {
	case "linux":
		// The network code of libc does not work in a static program; Go has its own.
		args = append(args, "-tags", "netgo,osusergo")
		// musl gives threads 128 KiB of stack unless the program asks for more.
		ldflags = append(ldflags, "-linkmode external", "-extldflags '-static -Wl,-z,stack-size=8388608'")
	case "windows":
		// Without it the program needs DLLs of MinGW.
		ldflags = append(ldflags, "-linkmode external", "-extldflags '-static'")
	}

	return append(args, "-ldflags", strings.Join(ldflags, " "), "-o", filepath.ToSlash(out), mainPackage)
}

func buildHere(ctx context.Context, t target, args []string) error {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Env = append(os.Environ(), "GOOS="+t.OS, "GOARCH="+t.Arch, "CGO_ENABLED=1")

	if t.OS == "darwin" {
		// Flags and not MACOSX_DEPLOYMENT_TARGET: the build cache of Go knows only the flags.
		cmd.Env = append(cmd.Env,
			"CGO_CFLAGS=-O2 -mmacosx-version-min="+macOSVersion,
			"CGO_LDFLAGS=-O2 -mmacosx-version-min="+macOSVersion)
	}

	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr

	return cmd.Run()
}

// buildInDocker builds on Alpine, whose libc can be linked statically.
func buildInDocker(ctx context.Context, t target, args []string) error {
	root, err := os.Getwd()
	if err != nil {
		return err
	}

	// thirdPartyLicenses has downloaded the modules, so the container only reads them.
	modules, err := output(ctx, "go", "env", "GOMODCACHE")
	if err != nil {
		return err
	}

	docker := []string{
		"run", "--rm", "--platform", "linux/" + t.Arch,
		"-v", root + ":/src", "-v", modules + ":/go/pkg/mod:ro", "-w", "/src",
		"-e", "CGO_ENABLED=1", "-e", "GOPROXY=off",
		linuxImage,
		"sh", "-c", `apk add --no-cache --quiet gcc musl-dev && exec go "$@"`, "go",
	}

	cmd := exec.CommandContext(ctx, "docker", append(docker, args...)...)
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr

	return cmd.Run()
}

// checkGoVersion fails if the go command, go.mod and linuxImage differ.
func checkGoVersion(ctx context.Context) error {
	out, err := output(ctx, "go", "mod", "edit", "-json")
	if err != nil {
		return err
	}

	var mod struct{ Go string }
	if err := json.Unmarshal([]byte(out), &mod); err != nil {
		return err
	}

	if !strings.HasPrefix(linuxImage, "golang:"+mod.Go+"-alpine@") {
		return fmt.Errorf("go.mod wants Go %s, but the Linux image is %s", mod.Go, linuxImage)
	}

	got, err := output(ctx, "go", "env", "GOVERSION")
	if err != nil {
		return err
	}

	if got != "go"+mod.Go {
		return fmt.Errorf("go.mod wants Go %s, but this is %s", mod.Go, got)
	}

	return nil
}

// output runs a program and returns what it prints, without the last newline.
func output(ctx context.Context, name string, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			err = fmt.Errorf("%w: %s", err, strings.TrimSpace(string(exit.Stderr)))
		}

		return "", fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}

	return strings.TrimSpace(string(out)), nil
}

func parseUnix(s string) (time.Time, error) {
	var sec int64
	if _, err := fmt.Sscan(s, &sec); err != nil {
		return time.Time{}, fmt.Errorf("commit date %q: %w", s, err)
	}

	return time.Unix(sec, 0).UTC(), nil
}

// closeAll closes in order and joins the errors.
func closeAll(closers ...io.Closer) error {
	var errs []error
	for _, c := range closers {
		errs = append(errs, c.Close())
	}

	return errors.Join(errs...)
}
