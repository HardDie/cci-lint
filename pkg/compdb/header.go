package compdb

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// ForHeader turns the call for a main file into a call for a header that the file includes.
// Header is an absolute path; e is not modified.
//
// The header takes the place of the main file, and flags that write files are dropped.
// The language stays the one of the main file, because -std and the like belong to it,
// but it is always spelled out: by its name alone, ".h" is C for every compiler.
// Clang and gcc get the "-header" form of the language;
// without it clang warns about "#pragma once" in a main file.
func (e *Entry) ForHeader(header string) Entry {
	var (
		cl   = isCL(e.Arguments)
		main = baseName(e.File)
		lang = e.defaultLanguage(cl)
		args = slices.Clone(e.Arguments[:min(1, len(e.Arguments))])
		// tail is what comes last: "--" if the call had it, then the header.
		tail = []string{header}
	)

	for i := 1; i < len(e.Arguments); i++ {
		a := e.Arguments[i]
		next := ""

		if i+1 < len(e.Arguments) {
			next = e.Arguments[i+1]
		}

		switch {
		case a == "--":
			tail = []string{a, header}
		case a == "-Xclang":
			// Each half of a "flag value" pair has its own -Xclang.
			if next != "-emit-pch" {
				args = append(args, a, next)
			}

			i++
		case cl && clLanguage.MatchString(a):
			lang = "c++"
			if strings.EqualFold(a[2:3], "c") {
				lang = "c"
			}
		case !strings.HasPrefix(a, "-") && baseName(a) == main:
		case cl && clOutput.MatchString(a):
		case !cl && gnuLanguage.MatchString(a):
			value := a[len("-x"):]
			if value == "" {
				value = next
				i++
			}

			if value != "none" {
				lang = strings.TrimSuffix(value, "-header")
			}
		case a == "-o", !cl && gnuOutputValue.MatchString(a):
			i++
		case !cl && gnuOutput.MatchString(a):
		default:
			args = append(args, a)
		}
	}

	switch {
	case cl && lang == "c":
		args = append(args, "/TC")
	case cl:
		args = append(args, "/TP")
	default:
		args = append(args, "-x", headerLanguage(lang))
	}

	return Entry{Directory: e.Directory, File: header, Arguments: append(args, tail...)}
}

var (
	// gnuLanguage is -x; the upper-case -xHost and -xAVX of icc are something else.
	gnuLanguage = regexp.MustCompile(`^-x([a-z]|$)`)
	// gnuOutputValue are the output flags whose value is the next argument.
	gnuOutputValue = regexp.MustCompile(`^-M[FTQJ]$`)
	// gnuOutput are the object file and the dependency file.
	gnuOutput = regexp.MustCompile(`^-(o|M|Wp,-M)`)

	// clLanguage is /TC and /TP, or /Tc and /Tp with a file name.
	clLanguage = regexp.MustCompile(`^[-/]T(C$|P$|c|p)`)
	// clOutput are the files that cl writes. It also has the precompiled header flags:
	// /Yu fails in a file that does not include the precompiled header.
	clOutput = regexp.MustCompile(`^[-/](F[AadeimoprR]|Y[cu])`)
)

// defaultLanguage is the language of the main file without a language flag.
func (e *Entry) defaultLanguage(cl bool) string {
	ext := filepath.Ext(e.File)
	if ext != ".C" || cl { // ".C" is C++ for gcc and clang
		ext = strings.ToLower(ext)
	}

	switch ext {
	case ".m":
		return "objective-c"
	case ".mm":
		return "objective-c++"
	case ".c", ".s":
		// g++ and clang++ compile ".c" as C++. The compiler may stand behind a launcher.
		for _, a := range e.Arguments[:min(2, len(e.Arguments))] {
			if !strings.HasPrefix(a, "-") && strings.Contains(baseName(a), "++") {
				return "c++"
			}
		}

		return "c"
	default:
		return "c++"
	}
}

// headerLanguage returns the -x value for a header included from a file in lang.
func headerLanguage(lang string) string {
	switch {
	case lang == "c", lang == "objective-c", lang == "objective-c++":
		return lang + "-header"
	case strings.HasPrefix(lang, "assembler"):
		return "c-header"
	default:
		return "c++-header"
	}
}

// baseName is filepath.Base for a path of any OS.
func baseName(path string) string {
	return path[strings.LastIndexAny(path, `/\`)+1:]
}
