package cppcheck

import (
	"regexp"
	"strings"

	"github.com/HardDie/cci-lint/pkg/compdb"
)

// target is what a compiler builds for, in the words of GOOS and GOARCH; "" is unknown.
type target struct {
	os   string
	arch string
}

// toolTriple is the start of a cross compiler name, such as "aarch64-linux-gnu-gcc-13".
var toolTriple = regexp.MustCompile(`^(\w+-[\w-]+)-(gcc|g\+\+|cc|c\+\+|clang|clang\+\+)(-[\d.]+)?(\.exe)?$`)

// targetOf finds the target in the flags or the name of the compiler; the default is the host.
func targetOf(e *compdb.Entry, args []string, host target) target {
	t := host

	for _, a := range e.Arguments[:min(2, len(e.Arguments))] { // it may stand behind a launcher
		if m := toolTriple.FindStringSubmatch(baseName(a)); m != nil {
			if named := parseTriple(m[1]); named.arch != "" {
				t = named
			}
		}
	}

	if e.IsCL() {
		t.os = "windows"
	}

	for i, a := range args {
		next := ""
		if i+1 < len(args) {
			next = args[i+1]
		}

		triple, isTriple := strings.CutPrefix(a, "--target=")

		switch {
		case isTriple:
			t = parseTriple(triple)
		case a == "-target":
			t = parseTriple(next)
		case a == "-arch":
			t.arch = parseArch(next)
		case a == "-m32" && t.arch == "amd64":
			t.arch = "386"
		case a == "-m64" && t.arch == "386":
			t.arch = "amd64"
		}
	}

	return t
}

func parseTriple(triple string) target {
	arch, rest, _ := strings.Cut(triple, "-")
	t := target{arch: parseArch(arch)}

	for _, known := range [][2]string{
		{"android", "linux"}, {"linux", "linux"}, {"mingw", "windows"}, {"windows", "windows"},
		{"darwin", "darwin"}, {"apple", "darwin"},
	} {
		if strings.Contains(rest, known[0]) {
			t.os = known[1]
			break
		}
	}

	return t
}

func parseArch(name string) string {
	switch {
	case name == "x86_64", name == "amd64", name == "x86_64h":
		return "amd64"
	case name == "aarch64", strings.HasPrefix(name, "arm64"):
		return "arm64"
	case len(name) == 4 && name[0] == 'i' && name[2:] == "86":
		return "386"
	case strings.HasPrefix(name, "arm"), strings.HasPrefix(name, "thumb"):
		return "arm"
	default:
		return ""
	}
}

func (t target) is64() bool { return t.arch == "amd64" || t.arch == "arm64" }

// platform is the value of --platform, which has the sizes of types; "" keeps the one of the host.
func (t target) platform(host target) string {
	switch {
	case t.arch == "" || t.os == host.os && t.is64() == host.is64():
		return ""
	case t.os == "windows" && t.is64():
		return "win64"
	case t.os == "windows":
		return "win32A"
	case t.is64():
		return "unix64"
	default:
		return "unix32"
	}
}

// macros returns the predefined macros that portable code uses to tell systems apart.
// Without them it ends in "#error unknown platform". The full list is only known to the compiler.
//
// __clang__ is left out: code behind it uses __has_feature(), which cppcheck can't evaluate.
func (t target) macros(e *compdb.Entry) []string {
	cl := e.IsCL()

	var res []string
	if cl {
		res = append(res, "_MSC_VER=1930")
	} else {
		// The values of clang. Without the byte order both "== big" and "== little" are true.
		res = append(res, "__GNUC__=4", "__GNUC_MINOR__=2", "__GNUC_PATCHLEVEL__=1",
			"__ORDER_LITTLE_ENDIAN__=1234", "__ORDER_BIG_ENDIAN__=4321", "__BYTE_ORDER__=1234")
	}

	switch t.os {
	case "linux":
		res = append(res, "__linux__=1", "__unix__=1")
	case "darwin":
		res = append(res, "__APPLE__=1", "__MACH__=1")
	case "windows":
		res = append(res, "_WIN32=1")
		if t.is64() {
			res = append(res, "_WIN64=1")
		}

		if !cl && !strings.Contains(strings.Join(e.Arguments[:min(2, len(e.Arguments))], " "), "clang") {
			res = append(res, "__MINGW32__=1")
		}
	}

	if cl {
		return append(res, map[string][]string{
			"amd64": {"_M_X64=100", "_M_AMD64=100"},
			"arm64": {"_M_ARM64=1"},
			"386":   {"_M_IX86=600"},
			"arm":   {"_M_ARM=7"},
		}[t.arch]...)
	}

	res = append(res, map[string][]string{
		"amd64": {"__x86_64__=1"},
		"arm64": {"__aarch64__=1"},
		"386":   {"__i386__=1"},
		"arm":   {"__arm__=1"},
	}[t.arch]...)

	if t.is64() && t.os != "windows" {
		res = append(res, "__LP64__=1")
	}

	return res
}
