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
const formatterName = config.FormatterClangFormat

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
	style, fallback := f.style, f.fallback

	// The flag for the fallback takes only names of styles.
	if style == "file" && strings.HasPrefix(strings.TrimSpace(fallback), "{") {
		if FindStyleFile(filepath.Dir(file)) == "" {
			style = fallback
		}

		fallback = "none"
	}

	return Run(ctx, lc, file, src, style, fallback)
}

// Run returns src as clang-format would write it to file with these values of --style and --fallback-style.
func Run(ctx context.Context, lc *linter.Context, file string, src []byte, style, fallback string) ([]byte, error) {
	if len(src) == 0 {
		return src, nil
	}

	inputs := []string{file}

	if path, ok := strings.CutPrefix(style, "file:"); ok {
		if !filepath.IsAbs(path) {
			path = filepath.Join(lc.BaseDir, path)
		}

		inputs = append(inputs, path)
	}

	out, err := lc.RunTool(ctx, formatterName, &toolrun.Call{
		Cmd: toolrun.Cmd{
			Args:  []string{"--assume-filename=" + file, "--style=" + style, "--fallback-style=" + fallback},
			Dir:   lc.BaseDir, // for "file:<path>" styles
			Stdin: src,
		},
		Inputs: inputs, ConfigNames: []string{".clang-format", "_clang-format", ".clang-format-ignore"},
		Usable: func(out *toolrun.Output) bool { return out.ExitCode == 0 },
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

// FindStyleFile returns the style file that clang-format finds for sources in dir, or "".
func FindStyleFile(dir string) string {
	for {
		for _, name := range []string{".clang-format", "_clang-format"} {
			path := filepath.Join(dir, name)
			if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
				return path
			}
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}

		dir = parent
	}
}
