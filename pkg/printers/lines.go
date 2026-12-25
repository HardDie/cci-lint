package printers

import (
	"os"
	"path/filepath"
	"strings"
)

// lineReader reads source lines. It keeps the last file: issues come sorted by file.
type lineReader struct {
	wd    string
	file  string
	lines []string
}

func newLineReader(wd string) *lineReader { return &lineReader{wd: wd} }

// line returns a line without its line break. Relative names are relative to wd.
func (r *lineReader) line(file string, line int) (string, bool) {
	if file == "" {
		return "", false
	}

	if file != r.file {
		path := file
		if !filepath.IsAbs(path) {
			path = filepath.Join(r.wd, path)
		}

		r.file, r.lines = file, nil

		if data, err := os.ReadFile(path); err == nil {
			r.lines = strings.Split(string(data), "\n")
		}
	}

	if line < 1 || line > len(r.lines) {
		return "", false
	}

	return strings.TrimSuffix(r.lines[line-1], "\r"), true
}
