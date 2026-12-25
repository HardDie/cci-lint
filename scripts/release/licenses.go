package main

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// runtimeLicenses are of the C libraries that are linked statically.
//
//go:embed licenses
var runtimeLicenses embed.FS

var licenseRE = regexp.MustCompile(`(?i)^(licen[sc]e|copying|notice|copyright)([.-].*)?$`)

// thirdPartyLicenses joins the licenses of everything that is linked into the binary of t.
func thirdPartyLicenses(ctx context.Context, t target) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "go", "list", "-deps",
		"-f", "{{with .Module}}{{if not .Main}}{{.Path}}\t{{.Version}}\t{{.Dir}}{{end}}{{end}}", mainPackage)
	cmd.Env = append(os.Environ(), "GOOS="+t.OS, "GOARCH="+t.Arch, "CGO_ENABLED=1")
	cmd.Stderr = os.Stderr

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w", err)
	}

	modules := strings.Split(strings.ReplaceAll(strings.TrimSpace(string(out)), "\r", ""), "\n")
	slices.Sort(modules)

	var buf bytes.Buffer

	buf.WriteString("cci-lint contains the software below.\n")

	add := func(name string, text []byte) {
		line := strings.Repeat("=", 80)
		fmt.Fprintf(&buf, "\n%s\n%s\n%s\n\n%s\n", line, name, line, bytes.TrimSpace(text))
	}

	goroot, err := output(ctx, "go", "env", "GOROOT")
	if err != nil {
		return nil, err
	}

	if err := addLicenses(add, "The Go standard library", goroot); err != nil {
		return nil, err
	}

	for _, line := range slices.Compact(modules) {
		if line == "" {
			continue
		}

		fields := strings.Split(line, "\t")
		if len(fields) != 3 {
			return nil, fmt.Errorf("go list printed %q", line)
		}

		if err := addLicenses(add, fields[0]+" "+fields[1], fields[2]); err != nil {
			return nil, err
		}
	}

	if name, ok := map[string]string{"linux": "musl", "windows": "mingw-w64"}[t.OS]; ok {
		text, err := runtimeLicenses.ReadFile("licenses/" + name + ".txt")
		if err != nil {
			return nil, err
		}

		add(name, text)
	}

	return buf.Bytes(), nil
}

// addLicenses adds the license files of dir. There must be one.
func addLicenses(add func(string, []byte), name, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	found := false

	for _, e := range entries {
		if e.IsDir() || !licenseRE.MatchString(e.Name()) {
			continue
		}

		text, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return err
		}

		add(name+" ("+e.Name()+")", text)

		found = true
	}

	if !found {
		return fmt.Errorf("%s: no license file in %s", name, dir)
	}

	return nil
}
