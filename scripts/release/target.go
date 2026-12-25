package main

import (
	"regexp"
	"slices"
	"strings"
)

// versionRE is semantic versioning with a "v", without build metadata.
var versionRE = regexp.MustCompile(`^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)

// target is one platform, with the names Go uses.
type target struct {
	OS   string
	Arch string
}

// targets are all platforms of a release.
var targets = []target{
	{"darwin", "amd64"},
	{"darwin", "arm64"},
	{"linux", "amd64"},
	{"linux", "arm64"},
	{"windows", "amd64"},
	{"windows", "arm64"},
}

func (t target) String() string { return t.OS + "-" + t.Arch }

func (t target) known() bool { return slices.Contains(targets, t) }

// program is the file name of the binary.
func (t target) program() string {
	if t.OS == "windows" {
		return "cci-lint.exe"
	}

	return "cci-lint"
}

// dir is the only top-level directory in the archive. install.sh relies on these names.
func (t target) dir(version string) string {
	return "cci-lint-" + strings.TrimPrefix(version, "v") + "-" + t.String()
}

// archive is the file name of the archive.
func (t target) archive(version string) string {
	if t.OS == "windows" {
		return t.dir(version) + ".zip"
	}

	return t.dir(version) + ".tar.gz"
}
