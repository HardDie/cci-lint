package ccsyntax

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/HardDie/cci-lint/pkg/fsutils"
)

// HeaderRule sets the language of ".h" files whose path matches Pattern.
type HeaderRule struct {
	Pattern *regexp.Regexp
	Lang    Language
}

// Languages picks a language per file: by extension, with settings for ".h" (ADR 002 item 7).
//
// The zero value behaves like LanguageForPath.
type Languages struct {
	// Base is what paths are relative to when matched against Rules; empty means as given.
	Base string
	// Header is the language of ".h" files; zero means C.
	Header Language
	// Rules win over Header; the first match is used.
	Rules []HeaderRule
}

// ForPath returns the language of path; false means it is not a C or C++ file.
func (l Languages) ForPath(path string) (Language, bool) {
	if strings.EqualFold(filepath.Ext(path), ".h") {
		name := fsutils.RelSlash(l.Base, path)

		for _, r := range l.Rules {
			if r.Pattern.MatchString(name) {
				return r.Lang, true
			}
		}

		if l.Header != 0 {
			return l.Header, true
		}
	}

	return LanguageForPath(path)
}
