package main

import (
	"strings"
)

// maxMajors is how many major versions of a tool are pinned.
const maxMajors = 3

// source is a GitHub repo whose releases hold tools. Its tags are <tagPrefix><version>[-<rebuild>].
type source struct {
	repo      string
	tagPrefix string
	tools     []toolSpec
}

type toolSpec struct {
	name string
	// files lists what a build consists of.
	files func(version string, p platform) []fileSpec
}

// fileSpec is a release asset and where it goes, see tools.File.
type fileSpec struct {
	asset   string
	archive string
	path    string
}

type platform struct {
	goos, goarch string
}

var platforms = []platform{
	{"darwin", "amd64"}, {"darwin", "arm64"},
	{"linux", "amd64"}, {"linux", "arm64"},
	{"windows", "amd64"}, {"windows", "arm64"},
}

func (p platform) String() string { return p.goos + "/" + p.goarch }

// assetSuffix is how both repos name a platform.
func (p platform) assetSuffix() string {
	if p.goos == "darwin" {
		return "macos-" + p.goarch
	}

	return p.goos + "-" + p.goarch
}

func (p platform) exe() string {
	if p.goos == "windows" {
		return ".exe"
	}

	return ""
}

var sources = []source{
	{
		repo:      "cpp-linter/clang-tools-static-binaries",
		tagPrefix: "llvm-",
		tools: []toolSpec{
			{name: "clang-format", files: llvmFiles("clang-format", false)},
			{name: "clang-include-cleaner", files: llvmFiles("clang-include-cleaner", true)},
			{name: "clang-tidy", files: llvmFiles("clang-tidy", true)},
		},
	},
	{
		repo:      "HardDie/cci-lint-tools",
		tagPrefix: "cppcheck-",
		tools:     []toolSpec{{name: "cppcheck", files: cppcheckFiles}},
	},
}

// llvmFiles describes a raw binary. Tools that parse code also need the builtin headers of clang,
// which they look for in ../lib/clang.
func llvmFiles(name string, headers bool) func(string, platform) []fileSpec {
	return func(version string, p platform) []fileSpec {
		major, _, _ := strings.Cut(version, ".")

		files := []fileSpec{{
			asset: name + "-" + major + "_" + p.assetSuffix() + p.exe(),
			path:  binPath(name, p),
		}}
		if headers {
			files = append(files, fileSpec{asset: "clang-resource-headers-" + major + ".tar.gz", archive: "tar.gz", path: "."})
		}

		return files
	}
}

// cppcheckFiles describes an archive with bin/cppcheck and its cfg files.
func cppcheckFiles(version string, p platform) []fileSpec {
	archive := "tar.gz"
	if p.goos == "windows" {
		archive = "zip"
	}

	return []fileSpec{{asset: "cppcheck-" + version + "_" + p.assetSuffix() + "." + archive, archive: archive, path: "."}}
}

func binPath(name string, p platform) string {
	return "bin/" + name + p.exe()
}
