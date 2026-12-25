package functionheader

import (
	"regexp"
	"strings"
)

// name is a function name in parts.
type name struct {
	// scope has the classes and namespaces: A, B for A::B::f.
	scope []string
	base  string
}

var (
	templateScope = regexp.MustCompile(`\s*<[^<>]*>(\s*(?:::|[,>]))`)
	templateArgs  = regexp.MustCompile(`<[^<>]*>$`)
	aroundScope   = regexp.MustCompile(`\s*::\s*`)
	operatorSign  = regexp.MustCompile(`\boperator\s+([^\w\s])`)
	aroundPointer = regexp.MustCompile(`\s*([*&])\s*`)
	scopeBefore   = regexp.MustCompile(`(?:\w+::|::)+$`)
	// titleLine is a line that is only a function name, with or without type and parameters.
	titleLine = regexp.MustCompile(`^(?:[\w:]+[\s*&]+){0,3}?((?:\w+::)*(?:~?[A-Za-z_]\w*|operator.+?))\s*(\(.*)?;?$`)
)

// normalize makes different ways to write a name equal.
func normalize(s string) string {
	for templateScope.MatchString(s) {
		s = templateScope.ReplaceAllString(s, "$1")
	}

	s = aroundScope.ReplaceAllString(s, "::")
	s = operatorSign.ReplaceAllString(s, "operator$1")

	return aroundPointer.ReplaceAllString(s, "$1")
}

func parseName(s string) name {
	s = normalize(s)

	// The type of a conversion operator can have "::" too.
	var end int
	if i := strings.Index(s, "operator"); i == 0 || i > 0 && s[i-1] == ':' {
		end = i
	} else {
		s = templateArgs.ReplaceAllString(s, "")
		end = len(s)
	}

	n := name{base: s}
	if i := strings.LastIndex(s[:end], "::"); i >= 0 {
		n.base = s[i+2:]
		n.scope = splitScope(s[:i])
	}

	return n
}

func splitScope(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ':' })
}

// isIn reports whether a line has the name.
func (n name) isIn(lines []string) bool {
	for _, line := range lines {
		if _, ok := n.find(normalize(line)); ok {
			return true
		}
	}

	return false
}

// isTitleIn reports whether a line starts with the name or is only the name.
func (n name) isTitleIn(lines []string) bool {
	for _, line := range lines {
		line = normalize(line)
		if at, ok := n.find(line); ok && (at == 0 || titleLine.MatchString(line)) {
			return true
		}
	}

	return false
}

// find returns where the name with its scope starts in a normalized line. The scope can be shorter
// or longer than that of the function, but not another one.
func (n name) find(line string) (int, bool) {
	for from := 0; ; {
		i := strings.Index(line[from:], n.base)
		if i < 0 {
			return 0, false
		}

		start := from + i
		end := start + len(n.base)
		from = start + 1

		if isWord(n.base[0]) && start > 0 && (isWord(line[start-1]) || line[start-1] == '~') ||
			isWord(n.base[len(n.base)-1]) && end < len(line) && isWord(line[end]) ||
			strings.HasPrefix(line[end:], "::") {
			continue
		}

		scope := scopeBefore.FindString(line[:start])
		if sameEnd(splitScope(scope), n.scope) {
			return start - len(scope), true
		}
	}
}

// sameEnd reports whether the shorter list is the end of the longer one.
func sameEnd(a, b []string) bool {
	for i := 1; i <= min(len(a), len(b)); i++ {
		if a[len(a)-i] != b[len(b)-i] {
			return false
		}
	}

	return true
}

func isWord(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// title returns the function name in the first line, or "" if that is other text.
func title(lines []string) string {
	if len(lines) == 0 {
		return ""
	}

	m := titleLine.FindStringSubmatch(normalize(lines[0]))
	if m == nil {
		return ""
	}

	// Words without parentheses are a name only if there is just one.
	if m[2] == "" && strings.ContainsAny(lines[0], " \t") {
		return ""
	}

	// "SOUND" is the title of a section.
	if strings.ToUpper(m[1]) == m[1] {
		return ""
	}

	return m[1]
}
