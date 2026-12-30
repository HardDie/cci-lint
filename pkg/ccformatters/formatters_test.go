package ccformatters

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

type fake struct {
	name   string
	format func(file string, src []byte) ([]byte, error)
}

func (f fake) Name() string  { return f.name }
func (fake) Desc() string    { return "fake" }
func (fake) Tools() []string { return []string{"tool"} }
func (f fake) Format(_ context.Context, _ *linter.Context, file string, src []byte) ([]byte, error) {
	return f.format(file, src)
}

func replacer(name, from, to string) fake {
	return fake{name, func(_ string, src []byte) ([]byte, error) {
		return bytes.ReplaceAll(src, []byte(from), []byte(to)), nil
	}}
}

func newContext(t *testing.T, contents ...string) *linter.Context {
	t.Helper()

	dir := t.TempDir()
	lc := &linter.Context{Pool: toolrun.NewPool(2)}

	for i, c := range contents {
		file := filepath.Join(dir, fmt.Sprintf("%02d.c", i))
		require.NoError(t, os.WriteFile(file, []byte(c), 0o600))
		lc.Files = append(lc.Files, file)
	}

	return lc
}

func TestEnabled(t *testing.T) {
	cfg := config.NewDefault()
	all := []Formatter{fake{name: "a"}, fake{name: "b"}, fake{name: "c"}}

	got, err := Enabled(cfg, all)
	require.NoError(t, err)
	assert.Empty(t, got)

	cfg.Formatters.Enable = []string{"c", "a", "c"}
	got, err = Enabled(cfg, all)
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "a", got[0].Name())
	assert.Equal(t, "c", got[1].Name())

	cfg.Formatters.Enable = []string{"nope"}
	_, err = Enabled(cfg, all)
	require.EqualError(t, err, `formatters.enable: unknown formatter "nope"`)

	cfg.Formatters.Enable, cfg.Formatters.Disable = nil, []string{"nope"}
	_, err = Enabled(cfg, all)
	require.EqualError(t, err, `formatters.disable: unknown formatter "nope"`)

	cfg.Formatters.Enable, cfg.Formatters.Disable = []string{"a"}, []string{"a"}
	_, err = Enabled(cfg, all)
	require.EqualError(t, err, `formatter "a" is both enabled and disabled`)

	assert.True(t, Has(Build(cfg), "clang-format"))
}

func TestFormat(t *testing.T) {
	lc := newContext(t, "a\n", "x\n", "aa\n")

	got, err := Format(context.Background(), lc, []Formatter{replacer("1", "a", "b"), replacer("2", "b", "c")})
	require.NoError(t, err)
	assert.Equal(t, []Change{
		{File: lc.Files[0], Old: []byte("a\n"), New: []byte("c\n")},
		{File: lc.Files[2], Old: []byte("aa\n"), New: []byte("cc\n")},
	}, got)

	data, err := os.ReadFile(lc.Files[0])
	require.NoError(t, err)
	assert.Equal(t, "a\n", string(data), "nothing is written")
}

func TestFormat_Errors(t *testing.T) {
	lc := newContext(t, "a", "ok", "a", "b", "")
	missing := filepath.Join(t.TempDir(), "missing.c")
	lc.Files = append(lc.Files, missing)

	got, err := Format(context.Background(), lc, []Formatter{fake{"f", func(_ string, src []byte) ([]byte, error) {
		switch string(src) {
		case "a":
			return nil, errors.New("bad style")
		case "b":
			return nil, nil
		default:
			return bytes.ToUpper(src), nil
		}
	}}})

	require.ErrorContains(t, err, lc.Files[0]+" and 1 more: bad style\n"+lc.Files[3]+": f returned nothing\n"+missing+": ")
	require.ErrorIs(t, err, os.ErrNotExist)
	assert.Equal(t, []Change{{File: lc.Files[1], Old: []byte("ok"), New: []byte("OK")}}, got)
}

func TestFormat_ManyErrors(t *testing.T) {
	lc := newContext(t, make([]string, 13)...)

	_, err := Format(context.Background(), lc, []Formatter{fake{"f", func(file string, _ []byte) ([]byte, error) {
		return nil, errors.New("crash in " + filepath.Base(file))
	}}})
	require.ErrorContains(t, err, "crash in 09.c\nand 3 more errors")
	assert.NotContains(t, err.Error(), "10.c")
}

func TestFormat_Cancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	got, err := Format(ctx, newContext(t, "a"), []Formatter{replacer("f", "a", "b")})
	require.Equal(t, context.Canceled, err)
	assert.Empty(t, got)
}

func TestLinterConfigs(t *testing.T) {
	lc := newContext(t, "ac\n1\n2\n3\n4\n5\n6\n7\nac\n", "x\n", "bad\n")
	bad := errors.New("broken")

	configs := LinterConfigs([]Formatter{fake{"f", func(_ string, src []byte) ([]byte, error) {
		if string(src) == "bad\n" {
			return nil, bad
		}

		return bytes.ReplaceAll(src, []byte("ac"), []byte("a c")), nil
	}}})
	require.Len(t, configs, 1)
	assert.Equal(t, "f", configs[0].Name())
	assert.Equal(t, []string{"tool"}, configs[0].Tools)

	issue := func(line, start int) result.Issue {
		return result.Issue{
			FromLinter: "f", Text: "File is not properly formatted",
			Pos:   result.Position{Filename: lc.Files[0], Line: line},
			Lines: []result.LineRange{{First: line, Last: line}},
			Fix:   &result.Fix{Edits: []result.Edit{{Filename: lc.Files[0], Start: start, End: start + 3, NewText: "a c\n"}}},
		}
	}

	got, err := configs[0].Linter.Run(context.Background(), lc)
	require.ErrorIs(t, err, bad)
	assert.Equal(t, []result.Issue{issue(1, 0), issue(9, 17)}, got)
}
