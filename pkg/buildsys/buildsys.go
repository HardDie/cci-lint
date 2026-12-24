// Package buildsys recognizes the build system of a project by its marker files
// and knows how to export a compilation database from it (ADR 003).
package buildsys

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const windows = "windows"

// System is a build system found in a project.
type System struct {
	Name string
	// Marker is the name of the file that gave the build system away.
	Marker string
	// Steps create the database, in order. They are run in the project directory.
	Steps []Step
	// Note is a limit the user should know about; may be empty.
	Note string
}

// Step is one thing to run or to paste.
type Step struct {
	Text string
	// Code is a command, or several lines to add to a file.
	Code string
}

// project is what the detectors see: file names only, nothing is executed.
type project struct {
	files []string // sorted
	goos  string
}

// first returns the first of names that exists, or "".
func (p project) first(names ...string) string {
	for _, n := range names {
		if slices.Contains(p.files, n) {
			return n
		}
	}

	return ""
}

// firstExt returns the first file with one of the extensions, tried in order, or "".
func (p project) firstExt(exts ...string) string {
	for _, ext := range exts {
		for _, f := range p.files {
			if strings.EqualFold(filepath.Ext(f), ext) {
				return f
			}
		}
	}

	return ""
}

// detectors are ordered from the best choice to the worst.
// Generators go before Ninja and Make, whose files they may have generated.
// Methods that need a full build go last.
var detectors = []func(project) *System{
	cmake,
	meson,
	xmake,
	bazel,
	ninja,
	makeOrAutotools,
	msbuild,
}

// Detect returns the build systems of the project in dir, best choice first.
// goos picks the commands; it takes runtime.GOOS values.
func Detect(dir, goos string) ([]System, error) {
	items, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	p := project{goos: goos}

	for _, it := range items {
		// Stat follows symlinks; a directory named like a marker does not count.
		if fi, err := os.Stat(filepath.Join(dir, it.Name())); err == nil && fi.Mode().IsRegular() {
			p.files = append(p.files, it.Name())
		}
	}

	var res []System

	for _, detect := range detectors {
		if s := detect(p); s != nil {
			res = append(res, *s)
		}
	}

	return res, nil
}

func cmake(p project) *System {
	marker := p.first("CMakeLists.txt")
	if marker == "" {
		return nil
	}

	s := &System{
		Name:   "CMake",
		Marker: marker,
		Steps: []Step{{
			Text: "Configure with the export option; the database is written to build/:",
			Code: "cmake -S . -B build -DCMAKE_EXPORT_COMPILE_COMMANDS=ON",
		}},
		Note: "Only the Makefile and Ninja generators support this option; Xcode and Visual Studio ignore it.",
	}

	// The default generator on Windows is usually Visual Studio.
	if p.goos == windows {
		s.Steps[0].Code = "cmake -S . -B build -G Ninja -DCMAKE_EXPORT_COMPILE_COMMANDS=ON"
		s.Note += "\nFor MSVC, run it in a Developer Command Prompt." +
			"\nIf build/ was configured with another generator, use a new directory, such as out."
	}

	return s
}

func meson(p project) *System {
	marker := p.first("meson.build")
	if marker == "" {
		return nil
	}

	return &System{
		Name:   "Meson",
		Marker: marker,
		Steps: []Step{{
			Text: "Set up a build directory; the database is written there by default:",
			Code: "meson setup builddir",
		}},
		Note: "Only the Ninja backend, which is the default, writes the database.",
	}
}

func xmake(p project) *System {
	marker := p.first("xmake.lua")
	if marker == "" {
		return nil
	}

	return &System{
		Name:   "xmake",
		Marker: marker,
		Steps: []Step{{
			Text: "Export the database to the project directory:",
			Code: "xmake project -k compile_commands .",
		}},
	}
}

const (
	hedronURL = "https://github.com/hedronvision/bazel-compile-commands-extractor"

	hedronModule = `bazel_dep(name = "hedron_compile_commands", dev_dependency = True)
git_override(
    module_name = "hedron_compile_commands",
    remote = "` + hedronURL + `.git",
    commit = "abb61a688167623088f8768cc9264798df6a9d10",
)`
)

func bazel(p project) *System {
	marker := p.first("MODULE.bazel", "WORKSPACE.bazel", "WORKSPACE")
	if marker == "" {
		return nil
	}

	setup := Step{Text: "Add the hedron_compile_commands rule to MODULE.bazel, once:", Code: hedronModule}
	if marker != "MODULE.bazel" {
		setup = Step{Text: "Add the hedron_compile_commands rule to " + marker + ", once, as described in:", Code: hedronURL}
	}

	return &System{
		Name:   "Bazel",
		Marker: marker,
		Steps: []Step{
			setup,
			{
				Text: "Export the database to the workspace root:",
				Code: "bazel run @hedron_compile_commands//:refresh_all",
			},
		},
		Note: "Pass your usual build flags after \"--\", for example: -- --config=debug",
	}
}

func ninja(p project) *System {
	marker := p.first("build.ninja")
	if marker == "" {
		return nil
	}

	s := &System{
		Name:   "Ninja",
		Marker: marker,
		Steps: []Step{{
			Text: "Ninja prints the database to stdout; save it to a file:",
			Code: "ninja -t compdb > compile_commands.json",
		}},
	}

	// ">" in Windows PowerShell writes UTF-16, which is not valid JSON.
	if p.goos == windows {
		s.Steps[0].Code = `cmd /c "ninja -t compdb > compile_commands.json"`
	}

	return s
}

// makeOrAutotools reports one system: a Makefile next to configure is its output.
func makeOrAutotools(p project) *System {
	const rebuild = "Only files compiled during this build are recorded; if it is already built, run make clean first."

	makefile := p.first("GNUmakefile", "makefile", "Makefile") // the lookup order of GNU make

	marker := p.first("configure.ac", "configure.in", "configure")
	if marker == "" {
		if makefile == "" {
			return nil
		}

		return &System{
			Name:   "Make",
			Marker: makefile,
			Steps:  []Step{{Text: "Record the compiler calls of a full build:", Code: "cci-lint compdb wrap -- make"}},
			Note:   rebuild + "\nIf the Makefile names the compiler by absolute path, use cci-lint compdb wrap --method=bear.",
		}
	}

	var steps []Step

	if makefile == "" {
		if p.first("configure") == "" {
			steps = append(steps, Step{Text: "Generate the configure script:", Code: "autoreconf -fi"})
		}

		configure := "./configure"
		if p.goos == windows {
			configure = "sh ./configure"
		}

		steps = append(steps, Step{Text: "Configure, with your usual options:", Code: configure})
	}

	steps = append(steps, Step{
		Text: "Record the compiler calls of a full build:",
		Code: "cci-lint compdb wrap -- make",
	})

	return &System{Name: "Autotools", Marker: marker, Steps: steps, Note: rebuild}
}

func msbuild(p project) *System {
	marker := p.firstExt(".sln", ".slnx", ".vcxproj")
	if marker == "" {
		return nil
	}

	s := &System{
		Name:   "MSBuild",
		Marker: marker,
		Steps: []Step{
			{
				Text: "Add this to C/C++ > Command Line > Additional Options of each project:",
				Code: "/clang:-MJ$(IntDir)%(Filename).json",
			},
			{
				Text: "Rebuild with clang-cl, which writes one JSON fragment per source file:",
				Code: `msbuild "` + marker + `" -t:Rebuild -p:PlatformToolset=ClangCL`,
			},
			{
				Text: "Join the fragments; name the intermediate directory (IntDir) of each project:",
				Code: "cci-lint compdb merge <IntDir>...",
			},
		},
		Note: "MSBuild ignores CC and CXX. If your projects read them, this is enough:" +
			"\ncci-lint compdb wrap -- msbuild \"" + marker + "\" -t:Rebuild",
	}

	if p.goos != windows {
		s.Note += "\nMSBuild builds C and C++ only on Windows; run the commands there."
	}

	return s
}
