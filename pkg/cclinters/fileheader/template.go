package fileheader

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type templateLine struct {
	text string
	re   *regexp.Regexp
}

var (
	placeholder  = regexp.MustCompile(`\{\{(.*?)\}\}`)
	placeholders = map[string]string{
		"YEAR": `\d{4}(?:\s*[-,]\s*\d{4})*`,
		"ANY":  `.*`,
	}

	// closing is the right edge of a box: "* text *", "// text //".
	closing = regexp.MustCompile(`\s+(?:\*+|/{2,})$`)
)

func readTemplate(path, baseDir string) (string, error) {
	if !filepath.IsAbs(path) {
		path = filepath.Join(baseDir, path)
	}

	data, err := os.ReadFile(path)

	return strings.TrimPrefix(string(data), "\ufeff"), err
}

// parseTemplate cleans the lines like those of a comment, so that both have the same form.
func parseTemplate(text string) ([]templateLine, error) {
	var res []templateLine

	for line := range strings.Lines(text) {
		clean, _ := cleanLine(line)
		if isRule(line) || clean == "" && len(res) == 0 {
			continue
		}

		re, err := compileLine(clean)
		if err != nil {
			return nil, err
		}

		res = append(res, templateLine{text: clean, re: re})
	}

	for len(res) > 0 && res[len(res)-1].text == "" {
		res = res[:len(res)-1]
	}

	return res, nil
}

func compileLine(line string) (*regexp.Regexp, error) {
	var b strings.Builder

	b.WriteString("^")

	last := 0

	for _, m := range placeholder.FindAllStringSubmatchIndex(line, -1) {
		pattern, ok := placeholders[strings.TrimSpace(line[m[2]:m[3]])]
		if !ok {
			return nil, fmt.Errorf("unknown placeholder %s in the template, known are {{YEAR}} and {{ANY}}", line[m[0]:m[1]])
		}

		b.WriteString(regexp.QuoteMeta(line[last:m[0]]))
		b.WriteString(pattern)

		last = m[1]
	}

	b.WriteString(regexp.QuoteMeta(line[last:]))
	b.WriteString("$")

	return regexp.Compile(b.String())
}

// cleanLine removes white space and decoration from both ends of a line of a comment.
// start is the offset of the rest.
func cleanLine(line string) (clean string, start int) {
	line = strings.TrimRight(line, " \t\r\n\f\v")
	line = closing.ReplaceAllString(line, "")

	// Leading "*" of block comments, and what is left of "///", "//!" and "/*!".
	clean = strings.TrimLeft(line, " \t*/!")

	return clean, len(line) - len(clean)
}

// isRule reports whether a line, not cleaned, only separates: "-----", "* =====". A lone "*" is a blank line.
func isRule(line string) bool {
	const marks = "-=*/#~_+"

	n := 0

	for _, r := range strings.TrimSpace(line) {
		switch {
		case strings.ContainsRune(marks, r):
			n++
		case r != ' ' && r != '\t':
			return false
		}
	}

	return n >= 3
}
