// Command toolmanifest regenerates pkg/tools/manifest.json from GitHub releases (ADR 004).
//
// Run it with `mise run generate:tools` from the root of the repo. It needs no token,
// but uses GITHUB_TOKEN when set. Nothing is written unless every check passes.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/HardDie/cci-lint/pkg/tools"
)

func main() {
	out := flag.String("o", "pkg/tools/manifest.json", "file to write")
	flag.Parse()

	if err := run(context.Background(), *out); err != nil {
		fmt.Fprintln(os.Stderr, "toolmanifest:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, out string) error {
	u := &updater{
		gh:  &github{client: &http.Client{Timeout: 5 * time.Minute}, token: os.Getenv("GITHUB_TOKEN")},
		log: os.Stderr,
	}

	if path, err := exec.LookPath("gh"); err == nil {
		u.attest = ghAttest(path)
	} else {
		fmt.Fprintln(os.Stderr, "warning: gh is not installed, build provenance is NOT verified")
	}

	m, err := u.manifest(ctx, sources)
	if err != nil {
		return err
	}

	data, err := encode(m)
	if err != nil {
		return err
	}

	return os.WriteFile(out, data, 0o644)
}

// encode is deterministic: encoding/json sorts the keys of maps.
func encode(m *tools.Manifest) ([]byte, error) {
	var buf bytes.Buffer

	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")

	if err := enc.Encode(m); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
