package compdb

import (
	"regexp"
	"slices"
	"strings"
)

// ForCheck returns the call without the flags that write files or turn warnings into errors.
// It suits tools that only look at the code; e is not modified.
//
// The caller adds what makes a real compiler write nothing: -fsyntax-only, or /Zs for cl.
// -Werror=name also enables the warning, so it becomes -Wname.
// Precompiled headers are dropped: only the compiler that wrote one can read it.
func (e *Entry) ForCheck() Entry {
	var (
		cl   = isCL(e.Arguments)
		args = slices.Clone(e.Arguments[:min(1, len(e.Arguments))])
	)

	for i := 1; i < len(e.Arguments); i++ {
		a := e.Arguments[i]
		if a == "--" {
			args = append(args, e.Arguments[i:]...)
			break
		}

		next := ""
		if i+1 < len(e.Arguments) {
			next = e.Arguments[i+1]
		}

		switch {
		case a == "-Xclang" && next == "-include-pch":
			i += 3 // -Xclang -include-pch -Xclang file
		case a == "-Xclang":
			if next != "-emit-pch" {
				args = append(args, a, next)
			}

			i++
		case cl && (clAction.MatchString(a) || clOutput.MatchString(a)):
		case checkDrop[a], !cl && gnuOutputValue.MatchString(a):
			i++
		case !cl && takesValue(a):
			args = append(args, a)
			if i+1 < len(e.Arguments) {
				args = append(args, next)
			}

			i++
		case !cl && (gnuAction.MatchString(a) || gnuOutput.MatchString(a)):
		case strings.HasPrefix(a, "-Werror="):
			args = append(args, "-W"+strings.TrimPrefix(a, "-Werror="))
		case a == "-pedantic-errors":
			args = append(args, "-pedantic")
		default:
			args = append(args, a)
		}
	}

	return Entry{Directory: e.Directory, File: e.File, Arguments: args}
}

// takesValue reports whether the next argument is the value of a, whatever it looks like.
func takesValue(a string) bool {
	switch a {
	case "-I", "-D", "-U", "-include", "-imacros", "-isystem", "-iquote", "-idirafter", "-isysroot", "-x", "-arch", "-target":
		return true
	default:
		return false
	}
}

// checkDrop are flags with a value in the next argument: a file that the compiler writes, or a
// precompiled header. The diagnostics and the index are written even with -fsyntax-only.
var checkDrop = map[string]bool{
	"-o": true, "-include-pch": true,
	"--serialize-diagnostics": true, "-serialize-diagnostics": true, "-index-store-path": true,
}

var (
	// gnuAction says what the compiler makes, or that warnings are errors.
	gnuAction = regexp.MustCompile(`^-(c|S|E|Werror|save-temps(=.*)?)$`)
	// clAction is the same for cl and clang-cl.
	clAction = regexp.MustCompile(`^([-/](c|E|EP|P|WX|showIncludes.*)|-Werror)$`)
)

// IsCL reports whether the compiler of the call takes MSVC flags: cl or clang-cl.
func (e *Entry) IsCL() bool {
	return isCL(e.Arguments)
}
