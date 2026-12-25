package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

const (
	repoURL     = "https://github.com/HardDie/cci-lint"
	description = "Fast linters runner for C and C++"
	// licenseID is the SPDX name of LICENSE.
	licenseID = "GPL-3.0-only"
)

// The repo itself is the Homebrew tap and the Scoop bucket (ADR 014).
var (
	formulaPath  = filepath.Join("Formula", "cci-lint.rb")
	manifestPath = filepath.Join("bucket", "cci-lint.json")
)

// writePackages writes both package files under root, with the hashes from SHA256SUMS.
func writePackages(dist, version, root string) error {
	sums, err := readChecksums(dist)
	if err != nil {
		return err
	}

	assets := map[string]asset{}

	for _, t := range targets {
		sum, ok := sums[t.archive(version)]
		if !ok {
			return fmt.Errorf("%s: no line for %s", checksumsFile, t.archive(version))
		}

		assets[t.String()] = asset{
			URL:    repoURL + "/releases/download/" + version + "/" + t.archive(version),
			SHA256: sum,
			Dir:    t.dir(version),
		}
	}

	formula, err := homebrewFormula(version, assets)
	if err != nil {
		return err
	}

	manifest, err := scoopManifest(version, assets)
	if err != nil {
		return err
	}

	for path, data := range map[string][]byte{formulaPath: formula, manifestPath: manifest} {
		path = filepath.Join(root, path)

		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}

		if err := os.WriteFile(path, data, 0o644); err != nil {
			return err
		}
	}

	return nil
}

// asset is an archive on the release page.
type asset struct {
	URL    string
	SHA256 string
	Dir    string
}

// The version is explicit: Homebrew would take the 64 of "arm64" in the URL for it.
var formulaTemplate = template.Must(template.New("formula").Parse(`# Written by scripts/release. Do not edit.
class CciLint < Formula
  desc "{{.Description}}"
  homepage "{{.Homepage}}"
  version "{{.Version}}"
  license "{{.License}}"
{{range .Systems}}
  on_{{.Name}} do
    on_arm do
      url "{{.Arm.URL}}"
      sha256 "{{.Arm.SHA256}}"
    end
    on_intel do
      url "{{.Intel.URL}}"
      sha256 "{{.Intel.SHA256}}"
    end
  end
{{end}}
  def install
    bin.install "cci-lint"
    generate_completions_from_executable(bin/"cci-lint", "completion")
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/cci-lint version")
  end
end
`))

func homebrewFormula(version string, assets map[string]asset) ([]byte, error) {
	type system struct {
		Name       string
		Arm, Intel asset
	}

	var buf bytes.Buffer

	err := formulaTemplate.Execute(&buf, map[string]any{
		"Description": description,
		"Homepage":    repoURL,
		"Version":     strings.TrimPrefix(version, "v"),
		"License":     licenseID,
		"Systems": []system{
			{"macos", assets["darwin-arm64"], assets["darwin-amd64"]},
			{"linux", assets["linux-arm64"], assets["linux-amd64"]},
		},
	})

	return buf.Bytes(), err
}

func scoopManifest(version string, assets map[string]asset) ([]byte, error) {
	type arch struct {
		URL        string `json:"url"`
		Hash       string `json:"hash"`
		ExtractDir string `json:"extract_dir"`
	}

	amd64, arm64 := assets["windows-amd64"], assets["windows-arm64"]

	var buf bytes.Buffer

	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "    ")

	err := enc.Encode(struct {
		Version      string          `json:"version"`
		Description  string          `json:"description"`
		Homepage     string          `json:"homepage"`
		License      string          `json:"license"`
		Architecture map[string]arch `json:"architecture"`
		Bin          string          `json:"bin"`
	}{
		Version:     strings.TrimPrefix(version, "v"),
		Description: description,
		Homepage:    repoURL,
		License:     licenseID,
		Architecture: map[string]arch{
			"64bit": {amd64.URL, amd64.SHA256, amd64.Dir},
			"arm64": {arm64.URL, arm64.SHA256, arm64.Dir},
		},
		Bin: "cci-lint.exe",
	})

	return buf.Bytes(), err
}
