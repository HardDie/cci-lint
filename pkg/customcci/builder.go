package customcci

import (
	"bytes"
	"context"
	"debug/buildinfo"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/HardDie/cci-lint/pkg/logutils"
)

// Builder builds binaries.
type Builder struct {
	// Dir is the absolute directory that paths in the config are relative to.
	Dir string
	Log logutils.Log
	// Output gets what the go command prints. If it is nil, only errors have it.
	Output io.Writer
}

// Build builds the binary and returns its path. An existing file is replaced only on success.
func (b *Builder) Build(ctx context.Context, cfg *Config) (string, error) {
	if err := cfg.validate(); err != nil {
		return "", fmt.Errorf("custom build: %w", err)
	}

	src, err := b.generate(cfg)
	if err != nil {
		return "", fmt.Errorf("custom build: %w", err)
	}

	env, err := b.goEnv(ctx)
	if err != nil {
		return "", err
	}

	work, err := os.MkdirTemp("", "cci-lint-custom-")
	if err != nil {
		return "", err
	}

	defer func() { _ = os.RemoveAll(work) }()

	for name, data := range src {
		if err := os.WriteFile(filepath.Join(work, name), data, 0o600); err != nil {
			return "", err
		}

		if name != "go.sum" {
			b.Log.Debugf("generated %s:\n%s", name, data)
		}
	}

	program := filepath.Join(work, "program"+env.exe)

	if err := b.goBuild(ctx, work, program, cfg, env); err != nil {
		return "", err
	}

	if err := checkVersion(program, cfg); err != nil {
		return "", err
	}

	dest := b.abs(cfg.Destination)
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return "", err
	}

	target := filepath.Join(dest, cfg.Name+env.exe)

	if err := install(program, target); err != nil {
		return "", err
	}

	return target, nil
}

func (b *Builder) abs(path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}

	return filepath.Join(b.Dir, path)
}

// generate returns the files of the module to build.
func (b *Builder) generate(cfg *Config) (map[string][]byte, error) {
	var main, mod, sum bytes.Buffer

	mod.WriteString("module custom-cci\n\n")
	// The go command raises it to what the modules need.
	mod.WriteString("go " + goVersion(runtime.Version()) + "\n\n")

	module := func(path, version, dir string) error {
		if version != "" {
			fmt.Fprintf(&mod, "require %s %s\n", path, version)
			return nil
		}

		dir = b.abs(dir)

		if err := checkModule(dir, path); err != nil {
			return err
		}

		// Its checksums save a request to the checksum database.
		data, err := os.ReadFile(filepath.Join(dir, "go.sum"))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}

		sum.Write(data)

		if len(data) > 0 && data[len(data)-1] != '\n' {
			sum.WriteByte('\n')
		}

		fmt.Fprintf(&mod, "require %s %s\nreplace %s => %s\n",
			path, placeholderVersion(path), path, strconv.Quote(filepath.ToSlash(dir)))

		return nil
	}

	if err := module(cciModule, cfg.Version, cfg.Path); err != nil {
		return nil, fmt.Errorf("path: %w", err)
	}

	main.WriteString("package main\n\nimport (\n\t\"os\"\n\n\t\"" + cciModule + "/pkg/commands\"\n\n")

	done := map[string]bool{}

	for i, p := range cfg.Plugins {
		fmt.Fprintf(&main, "\t_ %q\n", p.importPath())

		if done[p.Module] {
			continue
		}

		done[p.Module] = true

		if err := module(p.Module, p.Version, p.Path); err != nil {
			return nil, fmt.Errorf("plugins[%d]: path: %w", i, err)
		}
	}

	main.WriteString(")\n\nvar version, commit, date string\n\n" +
		"func main() { os.Exit(commands.Main(version, commit, date)) }\n")

	return map[string][]byte{"main.go": main.Bytes(), "go.mod": mod.Bytes(), "go.sum": sum.Bytes()}, nil
}

var goVersionRE = regexp.MustCompile(`^go(\d+\.\d+(?:\.\d+)?)`)

// goVersion turns runtime.Version, "go1.27.5 X:foo", into a version for go.mod.
func goVersion(v string) string {
	if m := goVersionRE.FindStringSubmatch(v); m != nil {
		return m[1]
	}

	return "1.27" // a development version of Go
}

var moduleRE = regexp.MustCompile(`(?m)^module\s+"?([^\s"]+)`)

// checkModule makes sure that dir has the module, for a better message than the one of Go.
func checkModule(dir, path string) error {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return fmt.Errorf("no Go module there: %w", err)
	}

	m := moduleRE.FindSubmatch(data)
	if m == nil || string(m[1]) != path {
		return fmt.Errorf("%s is not the module %s", dir, path)
	}

	return nil
}

var majorRE = regexp.MustCompile(`(?:/v|^gopkg\.in/.*\.v)(\d+)$`)

// placeholderVersion returns a version for a module that is replaced by a directory.
// Go wants the major version of the module path in it.
func placeholderVersion(path string) string {
	if m := majorRE.FindStringSubmatch(path); m != nil {
		return "v" + m[1] + ".0.0"
	}

	return "v0.0.0"
}

// goEnv is what the build needs to know about the go command.
type goEnv struct {
	program, os, exe string
}

const needs = "\"cci-lint custom\" needs Go and a C compiler"

// goEnv finds the go command and checks the C compiler, which tree-sitter needs.
func (b *Builder) goEnv(ctx context.Context) (goEnv, error) {
	program, err := exec.LookPath("go")
	if err != nil {
		return goEnv{}, fmt.Errorf("%s: no go on PATH, see https://go.dev/dl", needs)
	}

	cmd := b.command(ctx, program, "env", "GOOS", "GOEXE", "CC")

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		return goEnv{}, fmt.Errorf("go env: %w\n%s", err, bytes.TrimSpace(stderr.Bytes()))
	}

	lines := strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n")
	if len(lines) < 3 {
		return goEnv{}, fmt.Errorf("go env: unexpected output %q", out)
	}

	env := goEnv{program: program, os: lines[0], exe: lines[1]}

	// CC may have arguments; one with quotes is left to Go.
	if cc := lines[2]; !strings.ContainsAny(cc, `"'`) {
		fields := strings.Fields(cc)
		if len(fields) == 0 {
			return goEnv{}, fmt.Errorf("%s: set CC to a compiler", needs)
		}

		if _, err := exec.LookPath(fields[0]); err != nil {
			return goEnv{}, fmt.Errorf("%s: no %s on PATH; install it or set CC", needs, fields[0])
		}
	}

	return env, nil
}

// command returns a go command that the settings of the user's own project don't disturb.
func (b *Builder) command(ctx context.Context, program string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=1", "GOWORK=off", "GO111MODULE=on")

	// Go removes its own temporary files if it is asked to stop. Windows can only kill.
	if runtime.GOOS != "windows" {
		cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	}

	cmd.WaitDelay = 5 * time.Second

	return cmd
}

func (b *Builder) goBuild(ctx context.Context, dir, out string, cfg *Config, env goEnv) error {
	ldflags := "-s -w -X main.version=" + versionOf(cfg)
	if env.os == "linux" {
		// musl gives threads 128 KiB of stack unless the program asks for more (ADR 008).
		ldflags += " -extldflags=-Wl,-z,stack-size=8388608"
	}

	// -mod=mod completes go.mod and go.sum. "go mod tidy" would also download what only tests need.
	args := []string{"build", "-mod=mod", "-trimpath", "-buildvcs=false", "-ldflags", ldflags, "-o", out, "."}

	b.Log.Infof("go %s", strings.Join(args, " "))

	cmd := b.command(ctx, env.program, args...)
	cmd.Dir = dir

	var output bytes.Buffer
	if b.Output != nil {
		cmd.Stdout, cmd.Stderr = b.Output, b.Output
	} else {
		cmd.Stdout, cmd.Stderr = &output, &output
	}

	if err := cmd.Run(); err != nil {
		if b.Output != nil {
			return fmt.Errorf("go build: %w, see its output above", err)
		}

		return fmt.Errorf("go build: %w\n%s", err, bytes.TrimSpace(output.Bytes()))
	}

	return nil
}

// versionOf returns what "version" of the binary shows, such as v0.2.0-custom-cci.
func versionOf(cfg *Config) string {
	v := cfg.Version
	if v == "" {
		v = "dev"
	}

	return v + "-custom-" + strings.TrimPrefix(cfg.Name, "custom-")
}

// checkVersion makes sure that the binary has the cci-lint of the config: Go takes a newer one
// if a plugin asks for it.
func checkVersion(program string, cfg *Config) error {
	if cfg.Version == "" {
		return nil
	}

	info, err := buildinfo.ReadFile(program)
	if err != nil {
		return err
	}

	for _, dep := range info.Deps {
		if dep.Path == cciModule && dep.Version != cfg.Version {
			return fmt.Errorf("version: a plugin needs cci-lint %s, the config has %s", dep.Version, cfg.Version)
		}
	}

	return nil
}

// install copies the program to target, which has the old or the new content at any time.
func install(program, target string) (err error) {
	in, err := os.Open(program)
	if err != nil {
		return err
	}

	defer func() { _ = in.Close() }()

	out, err := os.CreateTemp(filepath.Dir(target), "."+filepath.Base(target)+".*.tmp")
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			_ = out.Close() // a second Close is harmless
			_ = os.Remove(out.Name())
		}
	}()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}

	// Windows can't rename an open file.
	if err := out.Close(); err != nil {
		return err
	}

	if err := os.Chmod(out.Name(), 0o755); err != nil {
		return err
	}

	return os.Rename(out.Name(), target)
}
