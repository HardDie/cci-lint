package includecleaner

import (
	"bytes"
	"os"
	"regexp"
	"strings"

	"github.com/HardDie/cci-lint/pkg/fsutils"
	"github.com/HardDie/cci-lint/pkg/result"
)

// includeLine has nothing but an include and one comment that ends on the line.
var includeLine = regexp.MustCompile(
	`^[ \t]*#[ \t]*(?:include|include_next|import)[ \t]*(<[^>]+>|"[^"]+")[ \t]*(?://.*|/\*(?:[^*]|\*+[^*/])*\*+/[ \t]*)?$`)

// addFixes lets the issues about unused includes remove the line, where that can't break the build.
func (l *Linter) addFixes(j *job, issues []result.Issue) {
	switch {
	// The file gets something through the unused include, and nobody adds the right one.
	case len(j.report.missing) > 0:
		return
	// The tool does not say whether it left out a missing header.
	case len(l.ignoreHeaders) > 0:
		return
	// The sources that include this header may rely on what it includes.
	case fsutils.IsHeader(j.file):
		return
	}

	var src []byte

	for i := range issues {
		header, ok := strings.CutPrefix(issues[i].Text, unusedText)
		if !ok || issues[i].FromLinter != linterName {
			continue
		}

		if src == nil {
			var err error
			if src, err = os.ReadFile(j.file); err != nil {
				return
			}
		}

		if start, end, ok := findInclude(src, issues[i].Pos.Line, header); ok {
			issues[i].Fix = &result.Fix{Edits: []result.Edit{{Filename: j.file, Start: start, End: end}}}
		}
	}
}

// findInclude returns the range of the line, with its line break, if it only includes header.
func findInclude(src []byte, line int, header string) (start, end int, ok bool) {
	var before []byte

	for n := 1; ; n++ {
		end = len(src)
		if i := bytes.IndexByte(src[start:], '\n'); i >= 0 {
			end = start + i + 1
		}

		if n == line {
			break
		}

		if end == len(src) {
			return 0, 0, false
		}

		before = src[start:end]
		start = end
	}

	text := bytes.TrimRight(src[start:end], "\r\n")
	if continues(before) || continues(text) {
		return 0, 0, false
	}

	m := includeLine.FindSubmatch(text)

	return start, end, m != nil && string(m[1]) == header
}

func continues(line []byte) bool {
	return bytes.HasSuffix(bytes.TrimRight(line, " \t\r\n"), []byte(`\`))
}
