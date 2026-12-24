package commands

import (
	"bytes"
	"context"
	"crypto/sha512"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/tools"
)

// toolLinter needs tools and remembers what it got.
type toolLinter struct {
	name string
	got  map[string]tools.Program
}

func (l *toolLinter) Name() string { return l.name }
func (*toolLinter) Desc() string   { return "fake" }
func (l *toolLinter) Run(_ context.Context, lc *linter.Context) ([]result.Issue, error) {
	l.got = lc.Tools
	return nil, nil
}

type fakeBuilder []*linter.Config

func (b fakeBuilder) Build(*config.Config) ([]*linter.Config, error) { return b, nil }

// toolsEnv is a command line with a fake manifest, whose tools come from a local server.
type toolsEnv struct {
	linters  fakeBuilder
	manifest *tools.Manifest
	cache    string
	url      string
	requests atomic.Int32
	hang     atomic.Bool
}

func newToolsEnv(t *testing.T) *toolsEnv {
	t.Helper()

	e := &toolsEnv{cache: filepath.Join(t.TempDir(), "tools")}
	t.Setenv(tools.EnvDir, e.cache)
	t.Setenv(tools.EnvMirror, "")

	// The test binary plays the tools.
	self, err := os.Executable()
	require.NoError(t, err)

	program, err := os.ReadFile(self)
	require.NoError(t, err)

	t.Setenv(envFakeTool, "LLVM version 23.1.8\n")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		e.requests.Add(1)

		if e.hang.Load() {
			<-r.Context().Done()
			return
		}

		_, _ = w.Write(program)
	}))
	t.Cleanup(srv.Close)
	e.url = srv.URL

	sum := sha512.Sum512(program)
	good := tools.File{URL: srv.URL + "/tool", SHA512: hex.EncodeToString(sum[:]), Size: int64(len(program)), Path: "tool.exe"}
	bad := good
	bad.SHA512 = strings.Repeat("0", len(good.SHA512))

	e.manifest = &tools.Manifest{Tools: map[string]tools.Tool{
		"bad":  toolWith(good, bad),
		"good": toolWith(good),
		"none": {},
	}}

	return e
}

// toolWith returns a tool whose build has the files; the last one is the program.
func toolWith(files ...tools.File) tools.Tool {
	for i := range files[:len(files)-1] {
		files[i].Path = "other"
	}

	return tools.Tool{Versions: []tools.Version{{Version: "23.1.8", Release: "23.1.8", Builds: map[string]tools.Build{
		runtime.GOOS + "/" + runtime.GOARCH: {Bin: "tool.exe", Files: files},
	}}}}
}

func (e *toolsEnv) run(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer

	o := &rootOptions{
		info: testInfo, stdout: &out, stderr: &errOut, linters: e.linters,
		loadManifest: func() (*tools.Manifest, error) { return e.manifest, nil },
	}

	return o.run(args), out.String(), errOut.String()
}

// rows returns the fields of the report by tool.
func rows(report string) map[string][]string {
	res := map[string][]string{}

	for _, line := range strings.Split(report, "\n") {
		if f := strings.Fields(line); len(f) >= 6 {
			res[f[0]] = f[1:5]
		}
	}

	return res
}

func TestDoctor(t *testing.T) {
	e := newToolsEnv(t)
	delete(e.manifest.Tools, "bad")
	project(t, nil)

	code, out, errOut := e.run("doctor")
	assert.Equal(t, exitcodes.Success, code, errOut)
	assert.Equal(t, "Cache: "+e.cache+`

TOOL  SOURCE   WANTED  FOUND  STATUS       PATH
good  managed  23.1.8  -      missing      -
none  managed  -       -      unsupported  -

good: not installed; run "cci-lint doctor --install"
none: no managed builds yet; install it yourself and set "source: system" in tools.none of the config
`, out)
	assert.Empty(t, errOut)
	assert.Zero(t, e.requests.Load())
	assert.NoDirExists(t, e.cache)

	code, out, errOut = e.run("doctor", "--install")
	assert.Equal(t, exitcodes.Success, code, errOut)
	assert.Regexp(t, `^Downloading good 23\.1\.8: tool \(\d+\.\d MB\)\n$`, errOut)
	assert.Equal(t, []string{"managed", "23.1.8", "23.1.8", "ok"}, rows(out)["good"])
	assert.EqualValues(t, 1, e.requests.Load())

	code, out, errOut = e.run("doctor", "--install", "good")
	assert.Equal(t, exitcodes.Success, code)
	assert.Empty(t, errOut, "nothing is left to download")
	assert.Len(t, rows(out), 2, "the header and one tool")
}

func TestDoctor_Mismatch(t *testing.T) {
	e := newToolsEnv(t)
	project(t, nil)

	code, out, errOut := e.run("doctor", "--install")
	assert.Equal(t, exitcodes.Failure, code)
	assert.Contains(t, errOut, "Error: can't use bad\n")
	assert.Contains(t, out, "\nbad: can't install bad 23.1.8: checksum mismatch for "+e.url)
	assert.NoDirExists(t, filepath.Join(e.cache, "bad"))

	// The other tools are installed.
	assert.Equal(t, []string{"managed", "23.1.8", "-", "error"}, rows(out)["bad"])
	assert.Equal(t, []string{"managed", "23.1.8", "23.1.8", "ok"}, rows(out)["good"])
}

func TestDoctor_ExitCode(t *testing.T) {
	// The schema knows only real tools.
	const none, good = "cppcheck", "clang-tidy"

	tests := []struct {
		name  string
		tools string
		args  []string
		want  int
	}{
		{name: "defaults", want: exitcodes.Success},
		{name: "unsupported in the config", tools: "  cppcheck: {source: managed}\n", want: exitcodes.Failure},
		{name: "unsupported on the command line", args: []string{none}, want: exitcodes.Failure},
		{name: "missing", tools: "  clang-tidy: {version: \"23\"}\n", want: exitcodes.Success},
		{name: "missing, run can't install", tools: "  auto-install: false\n  clang-tidy: {version: \"23\"}\n", want: exitcodes.Failure},
		{name: "missing, not in the config", tools: "  auto-install: false\n", want: exitcodes.Success},
		{name: "version that is not pinned", tools: "  clang-tidy: {version: \"19\"}\n", want: exitcodes.Failure},
		{name: "path not found", tools: "  cppcheck: {source: path, path: nope}\n", want: exitcodes.Failure},
		{name: "warning", tools: "  cppcheck: {source: path, path: TOOL, version: \"2\"}\n", want: exitcodes.Success},
		{name: "unknown tool", args: []string{"gcc"}, want: exitcodes.Failure},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newToolsEnv(t)
			e.manifest.Tools = map[string]tools.Tool{none: {}, good: e.manifest.Tools["good"]}

			self, err := os.Executable()
			require.NoError(t, err)

			cfg := "version: \"1\"\n"
			if tt.tools != "" {
				cfg += "tools:\n" + strings.ReplaceAll(tt.tools, "TOOL", "'"+self+"'")
			}

			project(t, map[string]string{".cci-lint.yml": cfg})

			code, out, errOut := e.run(append([]string{"doctor"}, tt.args...)...)
			assert.Equal(t, tt.want, code, out+errOut)
			assert.Zero(t, e.requests.Load())
		})
	}
}

func TestRun_Tools(t *testing.T) {
	e := newToolsEnv(t)
	user := &toolLinter{name: "user"}
	e.linters = fakeBuilder{
		linter.NewConfig(user).WithTools("good").WithGroups(config.GroupStandard),
		// Its broken tools don't matter: it is disabled.
		linter.NewConfig(&toolLinter{name: "disabled"}).WithTools("bad", "none"),
	}

	project(t, map[string]string{"a.c": "int a;\n"})

	code, out, errOut := e.run("run")
	assert.Equal(t, exitcodes.Success, code, errOut)
	assert.Empty(t, out)
	assert.Contains(t, errOut, "Downloading good 23.1.8: ")
	assert.EqualValues(t, 1, e.requests.Load())

	require.Contains(t, user.got, "good")
	assert.Len(t, user.got, 1)
	assert.Equal(t, tools.StatusOK, user.got["good"].Status)
	assert.FileExists(t, user.got["good"].Path)

	code, _, errOut = e.run("run")
	assert.Equal(t, exitcodes.Success, code)
	assert.Empty(t, errOut)
	assert.EqualValues(t, 1, e.requests.Load())
}

func TestRun_ToolErrors(t *testing.T) {
	tests := []struct {
		name     string
		tool     string
		config   string
		wantErr  string
		requests int
	}{
		{
			name: "auto-install is off", tool: "good", config: "version: \"1\"\ntools: {auto-install: false}\n",
			wantErr: `Error: good, needed by first, second: not installed; run "cci-lint doctor --install"`,
		},
		{name: "unsupported", tool: "none", wantErr: "Error: none, needed by first, second: no managed builds yet"},
		{name: "mismatch", tool: "bad", wantErr: "Error: bad, needed by first, second: can't install bad 23.1.8: checksum mismatch", requests: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newToolsEnv(t)
			first := &toolLinter{name: "first"}
			e.linters = fakeBuilder{
				linter.NewConfig(first).WithTools(tt.tool).WithGroups(config.GroupStandard),
				linter.NewConfig(&toolLinter{name: "second"}).WithTools(tt.tool).WithGroups(config.GroupStandard),
			}

			files := map[string]string{"a.c": "int a;\n"}
			if tt.config != "" {
				files[".cci-lint.yml"] = tt.config
			}

			project(t, files)

			code, _, errOut := e.run("run")
			assert.Equal(t, exitcodes.Failure, code)
			assert.Contains(t, errOut, tt.wantErr)
			assert.EqualValues(t, tt.requests, e.requests.Load())
			assert.Nil(t, first.got, "no linter has started")
		})
	}
}

// A tool that can't be used is reported before others are downloaded.
func TestRun_ToolsCheckedFirst(t *testing.T) {
	e := newToolsEnv(t)
	e.linters = fakeBuilder{linter.NewConfig(&toolLinter{name: "l"}).WithTools("good", "none").WithGroups(config.GroupStandard)}

	project(t, map[string]string{"a.c": "int a;\n"})

	code, _, errOut := e.run("run")
	assert.Equal(t, exitcodes.Failure, code)
	assert.Contains(t, errOut, "none, needed by l")
	assert.Zero(t, e.requests.Load())
}

func TestRun_ToolWarning(t *testing.T) {
	e := newToolsEnv(t)
	e.manifest.Tools = map[string]tools.Tool{"cppcheck": {}}
	user := &toolLinter{name: "user"}
	e.linters = fakeBuilder{linter.NewConfig(user).WithTools("cppcheck").WithGroups(config.GroupStandard)}

	self, err := os.Executable()
	require.NoError(t, err)

	project(t, map[string]string{
		"a.c":           "int a;\n",
		".cci-lint.yml": "version: \"1\"\ntools:\n  cppcheck: {source: path, path: '" + self + "', version: \"2\"}\n",
	})

	code, _, errOut := e.run("run")
	assert.Equal(t, exitcodes.Success, code, errOut)
	assert.Contains(t, errOut, "WARN cppcheck ("+self+"): found version 23.1.8, want 2\n")
	assert.Equal(t, tools.StatusWarning, user.got["cppcheck"].Status)
}

func TestRun_ToolsTimeout(t *testing.T) {
	e := newToolsEnv(t)
	e.hang.Store(true)
	e.linters = fakeBuilder{linter.NewConfig(&toolLinter{name: "l"}).WithTools("good").WithGroups(config.GroupStandard)}

	project(t, map[string]string{"a.c": "int a;\n"})

	code, _, errOut := e.run("run", "--timeout=200ms")
	assert.Equal(t, exitcodes.Timeout, code)
	assert.Contains(t, errOut, `timeout exceeded after 200ms while preparing tools: run "cci-lint doctor --install" first`)
	assert.NoDirExists(t, filepath.Join(e.cache, "good"))
}

// Without linters that need tools, nothing about tools matters.
func TestRun_NoTools(t *testing.T) {
	e := newToolsEnv(t)
	t.Setenv(tools.EnvDir, "relative") // an error for whoever opens the cache
	e.linters = fakeBuilder{linter.NewConfig(&toolLinter{name: "l"}).WithGroups(config.GroupStandard)}

	project(t, map[string]string{
		"a.c":           "int a;\n",
		".cci-lint.yml": "version: \"1\"\ntools:\n  cppcheck: {source: path, path: nope}\n",
	})

	code, _, errOut := e.run("run")
	assert.Equal(t, exitcodes.Success, code, errOut)
	assert.Empty(t, errOut)

	code, _, errOut = e.run("doctor")
	assert.Equal(t, exitcodes.Failure, code)
	assert.Contains(t, errOut, "CCI_LINT_TOOLS_DIR must be an absolute path")
}
