// Package clangformat formats files with clang-format.
package clangformat

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

// Both the formatter and the tool have this name.
const formatterName = "clang-format"

// Formatter is the clang-format formatter.
type Formatter struct {
	style    string
	fallback string
}

// New returns the formatter for the given settings.
func New(settings *config.ClangFormatSettings) *Formatter {
	if settings == nil {
		settings = &config.NewDefault().Formatters.Settings.ClangFormat
	}

	return &Formatter{style: settings.Style, fallback: settings.FallbackStyle}
}

func (*Formatter) Name() string { return formatterName }

func (*Formatter) Desc() string { return "Formats code with clang-format." }

func (*Formatter) Tools() []string { return []string{formatterName} }

// Format returns src as clang-format would write it to file.
//
// The tool itself finds .clang-format and .clang-format-ignore from the file name.
func (f *Formatter) Format(ctx context.Context, lc *linter.Context, file string, src []byte) ([]byte, error) {
	if len(src) == 0 {
		return src, nil
	}

	style, fallback := f.style, f.fallback

	// The flag for the fallback takes only names of styles.
	if style == "file" && strings.HasPrefix(strings.TrimSpace(fallback), "{") {
		if !hasStyleFile(filepath.Dir(file)) {
			style = fallback
		}

		fallback = "none"
	}

	out, err := lc.Pool.Run(ctx, toolrun.Cmd{
		Path:  lc.Tools[formatterName].Path,
		Args:  []string{"--assume-filename=" + file, "--style=" + style, "--fallback-style=" + fallback},
		Dir:   lc.BaseDir, // for "file:<path>" styles
		Stdin: src,
	})
	if err != nil {
		return nil, err
	}

	if out.ExitCode != 0 {
		return nil, out.Failure(formatterName)
	}

	// Files with nothing but spaces, and ignored files in old versions.
	if len(out.Stdout) == 0 {
		return src, nil
	}

	return out.Stdout, nil
}

// hasStyleFile reports whether clang-format finds a style file for sources in dir.
func hasStyleFile(dir string) bool {
	for {
		for _, name := range []string{".clang-format", "_clang-format"} {
			if info, err := os.Stat(filepath.Join(dir, name)); err == nil && info.Mode().IsRegular() {
				return true
			}
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}

		dir = parent
	}
}
