package checkpatch

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const scriptName = "checkpatch.pl"

// script is checkpatch.pl and what it reads besides the checked file.
type script struct {
	path string
	// root is the working directory: some checks look at paths such as "drivers/net/".
	root string
	// perl is the interpreter.
	perl string
	// inputs are the script and its data and config files that exist.
	inputs []string
}

// find returns the script and its interpreter. baseDir is the directory of the config.
func (l *Linter) find(baseDir string) (*script, error) {
	s, err := l.findScript(baseDir)
	if err != nil {
		return nil, err
	}

	// With an error the path is not used: LookPath gives one for a program in the current directory.
	if s.perl, err = exec.LookPath("perl"); err != nil {
		return nil, fmt.Errorf("%s needs perl: %w; install it, or disable %s", scriptName, err, linterName)
	}

	s.inputs = s.findInputs()

	return s, nil
}

func (l *Linter) findScript(baseDir string) (*script, error) {
	if l.settings.Path != "" {
		path := filepath.FromSlash(l.settings.Path)
		if !filepath.IsAbs(path) {
			path = filepath.Join(baseDir, path)
		}

		fi, err := os.Stat(path)
		if err == nil && !fi.Mode().IsRegular() {
			err = fmt.Errorf("%s is not a file", path)
		}

		if err != nil {
			return nil, fmt.Errorf("can't find the script of linters.settings.%s.path: %w", linterName, err)
		}

		return &script{path: path, root: baseDir}, nil
	}

	for _, dir := range projectDirs(baseDir) {
		if path := filepath.Join(dir, "scripts", scriptName); isFile(path) {
			return &script{path: path, root: dir}, nil
		}
	}

	path, err := exec.LookPath(scriptName)

	switch {
	case err == nil:
		return &script{path: path, root: baseDir}, nil
	case errors.Is(err, exec.ErrDot):
		return nil, fmt.Errorf("%w; set linters.settings.%s.path to use it", err, linterName)
	}

	return nil, fmt.Errorf("no %s in the scripts directory of the project or in PATH; it is a part of the Linux kernel: "+
		"set linters.settings.%s.path, or disable %s", scriptName, linterName, linterName)
}

// projectDirs are dir and the ones above it up to the git root. Without a git root it is only dir:
// a script that lies further up may belong to anybody.
func projectDirs(dir string) []string {
	var dirs []string

	for d := dir; ; d = filepath.Dir(d) {
		dirs = append(dirs, d)

		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil { // a file in a worktree
			return dirs
		}

		if filepath.Dir(d) == d {
			return []string{dir}
		}
	}
}

// findInputs returns the files that the script reads in every call.
func (s *script) findInputs() []string {
	res := []string{s.path}

	add := func(path string) {
		if isFile(path) {
			res = append(res, path)
		}
	}

	// The script looks next to the target of a link.
	dir := filepath.Dir(s.path)
	if real, err := filepath.EvalSymlinks(s.path); err == nil {
		dir = filepath.Dir(real)
	}

	for _, name := range []string{"spelling.txt", "const_structs.checkpatch", "type_macros.checkpatch"} {
		add(filepath.Join(dir, name))
	}

	add("/usr/share/codespell/dictionary.txt") // for --codespell in the config

	conf := s.config()
	if conf == "" {
		return res
	}

	res = append(res, conf)

	// The options may name files, such as --typedefsfile=FILE.
	data, _ := os.ReadFile(conf) // a file that can't be read is not cached
	for _, word := range strings.Fields(string(data)) {
		if _, value, ok := strings.Cut(word, "="); ok {
			word = value
		}

		if !filepath.IsAbs(word) {
			word = filepath.Join(s.root, word)
		}

		add(word)
	}

	return res
}

// config returns the .checkpatch.conf that the script takes, or "". It is the first one.
func (s *script) config() string {
	dirs := []string{os.Getenv("CHECKPATCH_CONFIG_DIR"), s.root, os.Getenv("HOME"), filepath.Join(s.root, ".scripts")}

	for _, dir := range dirs {
		if dir == "" {
			continue
		}

		if !filepath.IsAbs(dir) {
			dir = filepath.Join(s.root, dir)
		}

		if path := filepath.Join(dir, ".checkpatch.conf"); isFile(path) {
			return path
		}
	}

	return ""
}

func isFile(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.Mode().IsRegular()
}
