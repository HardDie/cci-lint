package ccwrap

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/HardDie/cci-lint/pkg/compdb"
)

// call is what matters in the arguments of a compiler.
type call struct {
	sources []source
	// output is the value of -o or /Fo.
	output string
	// objExt is the extension of the object files the call writes; empty if it writes none.
	objExt string
}

// source is a file to compile, given by the arguments [first, last].
type source struct {
	file        string
	first, last int
}

// parseCall returns one entry per C or C++ source that argv compiles in dir.
// Response files are replaced by their content: many build tools delete them.
func parseCall(dir string, argv []string) []compdb.Entry {
	name := strings.ToLower(toolName(argv[0]))
	cl := clName.MatchString(name) || slices.Contains(argv, "--driver-mode=cl")
	winQuotes := cl || runtime.GOOS == windows && strings.Contains(name, "clang")

	argv = append([]string{argv[0]}, expandResponseFiles(argv[1:], winQuotes, 0)...)

	parse := parseGCC
	if cl {
		parse = parseCL
	}

	c, ok := parse(argv)
	if !ok {
		return nil
	}

	res := make([]compdb.Entry, 0, len(c.sources))

	for _, s := range c.sources {
		e := compdb.Entry{Directory: dir, File: s.file, Output: c.outputOf(s.file)}

		// Tools expect one source per entry.
		for i, a := range argv {
			other := slices.ContainsFunc(c.sources, func(o source) bool {
				return o != s && o.first <= i && i <= o.last
			})
			if !other {
				e.Arguments = append(e.Arguments, a)
			}
		}

		res = append(res, e)
	}

	return res
}

var clName = regexp.MustCompile(`^(clang-)?cl(-\d+(\.\d+)*)?$`)

// outputOf returns the file that is written for a source, or "" if it is not known.
func (c *call) outputOf(file string) string {
	isDir := strings.HasSuffix(c.output, "/") || strings.HasSuffix(c.output, `\`)
	if c.output != "" && !isDir || c.objExt == "" {
		return c.output
	}

	base := file[strings.LastIndexAny(file, `/\`)+1:]

	return c.output + strings.TrimSuffix(base, filepath.Ext(base)) + c.objExt
}

// sourceExts are the lower-case extensions that compilers take for C or C++, modules included.
var sourceExts = map[string]bool{
	".c": true, ".cc": true, ".cp": true, ".cpp": true, ".cxx": true, ".c++": true,
	".cppm": true, ".ccm": true, ".cxxm": true, ".c++m": true, ".ixx": true,
}

// languages are the values of -x; true means a C or C++ source.
var languages = map[string]bool{
	"c": true, "c++": true, "c++-module": true,
	"none": false, "c-header": false, "c++-header": false, "cpp-output": false, "c++-cpp-output": false,
	"assembler": false, "assembler-with-cpp": false, "objective-c": false, "objective-c++": false,
}

// isSource reports whether an input is a C or C++ source; lang is the -x in effect.
func isSource(file, lang string) bool {
	if file == "-" { // stdin
		return false
	}

	if lang != "" && lang != "none" {
		return languages[lang]
	}

	return sourceExts[strings.ToLower(filepath.Ext(file))]
}

// gccValues are the options of gcc and clang whose value is the next argument.
var gccValues = set(`
	-D -U -I -L -l -F -B -T -u -z -e -A -G
	-include -imacros -include-pch -iprefix -iwithprefix -iwithprefixbefore -isystem -iquote
	-idirafter -isysroot -imultilib -iframework -iframeworkwithsysroot -isystem-after -cxx-isystem
	-ivfsoverlay -working-directory --include --imacros --include-directory --sysroot --param --config
	-MF -MT -MQ -MJ -aux-info -dumpbase -dumpbase-ext -dumpdir -wrapper -specs
	-Xpreprocessor -Xassembler -Xlinker -Xclang -Xanalyzer -Xopenmp-target -mllvm
	-arch -target -gcc-toolchain -serialize-diagnostics --serialize-diagnostics
	-framework -weak_framework -weak_library -force_load -install_name -bundle_loader -rpath
	-current_version -compatibility_version -exported_symbols_list -unexported_symbols_list`)

// gccSkip are the options of gcc and clang that make a call compile nothing.
// -MD and -MMD are not here: they write dependencies while compiling.
var gccSkip = set("-E --preprocess -M -MM --dependencies --user-dependencies -### --version --help")

// parseGCC reads the arguments of gcc and clang. It returns false if the call compiles nothing.
func parseGCC(argv []string) (*call, bool) {
	var (
		c       call
		lang    string
		noFlags bool // after "--"
	)

	for i := 1; i < len(argv); i++ {
		a := argv[i]

		next := ""
		if i+1 < len(argv) {
			next = argv[i+1]
		}

		switch {
		case noFlags || !strings.HasPrefix(a, "-") || a == "-":
			if isSource(a, lang) {
				c.sources = append(c.sources, source{file: a, first: i, last: i})
			}
		case a == "--":
			noFlags = true
		case gccSkip[a]:
			return nil, false
		case gccValues[a]:
			i++
		case a == "-x" || a == "--language":
			lang = next
			i++
		case strings.HasPrefix(a, "--language="):
			lang = strings.TrimPrefix(a, "--language=")
		case strings.HasPrefix(a, "-x"):
			if _, ok := languages[a[2:]]; ok { // not -xHost of icc
				lang = a[2:]
			}
		case a == "-o" || a == "--output":
			c.output = next
			i++
		case strings.HasPrefix(a, "--output="):
			c.output = strings.TrimPrefix(a, "--output=")
		case strings.HasPrefix(a, "-o"):
			c.output = a[2:]
		case a == "-c" || a == "--compile":
			c.objExt = ".o"
		}
	}

	return &c, len(c.sources) > 0
}

// clValues are the options of cl and clang-cl, without "/" or "-", whose value is the next argument.
var clValues = set(`D U I FI FU AI external:I imsvc sourceDependencies reference headerUnit
	Xclang mllvm target winsysroot vctoolsdir`)

// clSkip are the options of cl and clang-cl that make a call compile nothing.
var clSkip = set("E EP P ? help -help -version scanDependencies")

// parseCL reads the arguments of cl and clang-cl. It returns false if the call compiles nothing.
func parseCL(argv []string) (*call, bool) {
	var (
		c       = call{objExt: ".obj"} // written even when the call links
		lang    string
		noFlags bool // after "--"
	)

	for i := 1; i < len(argv); i++ {
		a := argv[i]

		if noFlags || a == "" || a[0] != '/' && a[0] != '-' || a == "-" {
			if isSource(a, lang) {
				c.sources = append(c.sources, source{file: a, first: i, last: i})
			}

			continue
		}

		next := ""
		if i+1 < len(argv) {
			next = argv[i+1]
		}

		opt := a[1:]

		switch {
		case a == "--":
			noFlags = true
		case opt == "link": // the rest is for the linker
			return &c, len(c.sources) > 0
		case clSkip[opt]:
			return nil, false
		case clValues[opt]:
			i++
		case opt == "TC" || opt == "TP":
			lang = "c++" // or C; either way every input is a source
		case opt == "Tc" || opt == "Tp":
			if next != "" {
				c.sources = append(c.sources, source{file: next, first: i, last: i + 1})
			}

			i++
		case strings.HasPrefix(opt, "Tc") || strings.HasPrefix(opt, "Tp"):
			c.sources = append(c.sources, source{file: opt[2:], first: i, last: i})
		case opt == "Zs": // syntax check only
			c.objExt = ""
		case opt == "Fo:" || opt == "o":
			c.output = next
			i++
		case strings.HasPrefix(opt, "Fo"):
			c.output = strings.TrimPrefix(opt[2:], ":")
		}
	}

	return &c, len(c.sources) > 0
}

// expandResponseFiles replaces each @file by the arguments in it.
// An unreadable one stays as it is; the compiler will complain or take it for a file name.
func expandResponseFiles(args []string, winQuotes bool, depth int) []string {
	var res []string

	for _, a := range args {
		if name, ok := strings.CutPrefix(a, "@"); ok && depth < 10 { // a file may name itself
			if data, err := os.ReadFile(name); err == nil {
				if inner, err := compdb.SplitCommand(decodeText(data), winQuotes); err == nil {
					res = append(res, expandResponseFiles(inner, winQuotes, depth+1)...)
					continue
				}
			}
		}

		res = append(res, a)
	}

	return res
}

// decodeText decodes UTF-8 and, as MSBuild writes response files, UTF-16 with a byte order mark.
func decodeText(data []byte) string {
	if len(data) < 2 || data[0] != 0xFF || data[1] != 0xFE {
		return strings.TrimPrefix(string(data), "\uFEFF")
	}

	var units []uint16
	for i := 2; i+1 < len(data); i += 2 {
		units = append(units, binary.LittleEndian.Uint16(data[i:]))
	}

	return string(utf16.Decode(units))
}

func set(words string) map[string]bool {
	res := map[string]bool{}
	for _, w := range strings.Fields(words) {
		res[w] = true
	}

	return res
}
