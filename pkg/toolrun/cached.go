package toolrun

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/HardDie/cci-lint/pkg/cache"
	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/logutils"
)

// Cache remembers the output of tools between runs (see ADR 016). It must not outlive a run.
//
// A nil Cache, or one without a Store, runs every call.
type Cache struct {
	Store *cache.Store
	Files *cache.Files
	// Salt is a part of every key: what this cci-lint is.
	Salt string
	// Settings is a part of the keys of native linters: their settings and the options of the parser.
	// Tools get their settings in their arguments.
	Settings string

	deps *compdb.DepScanner
	log  logutils.Log

	mu       sync.Mutex
	programs map[string]string
	dirs     map[string]bool
	unknown  int
}

// NewCache returns a cache for one run; store may be nil.
func NewCache(store *cache.Store, salt string, log logutils.Log) *Cache {
	return &Cache{
		Store: store, Files: cache.NewFiles(), Salt: salt, log: log,
		deps:     compdb.NewDepScanner(systemDirs()),
		programs: map[string]string{}, dirs: map[string]bool{},
	}
}

// Call is a Cmd with all that its output depends on.
type Call struct {
	Cmd

	// Version is the version of the program if it is known, such as that of a managed tool.
	// Otherwise the program is asked, and its file must stay the same.
	Version string
	// Entries are the compiler calls that the tool looks at: their files and headers are read.
	Entries []compdb.Entry
	// Inputs are other files that the tool reads.
	Inputs []string
	// ConfigNames are the names of files, such as ".clang-tidy", that the tool looks for in the
	// directories of Inputs and of the files of Entries, and in the ones above.
	ConfigNames []string
	// Content is what the tool reads from temp files.
	Content []string
	// Temp are the paths of these files. They differ between runs, in Args and in the output.
	Temp []string
	// Written is a file that the tool may write, or "".
	Written string
	// Usable tells whether the output is a result, not a failure that may go away by itself.
	Usable func(*Output) bool
}

// stored is a result in the cache.
type stored struct {
	Output Output
	// Written is the content of Call.Written.
	Written    []byte
	HasWritten bool
}

// Run returns the output of an earlier run if nothing has changed since, or runs the call.
func (c *Cache) Run(ctx context.Context, p *Pool, call *Call) (*Output, error) {
	if c == nil || c.Store == nil {
		return p.Run(ctx, call.Cmd)
	}

	key, files, ok := c.key(ctx, call)
	if !ok {
		return p.Run(ctx, call.Cmd)
	}

	temp := call.temp()

	var res stored
	if c.Store.Get(key, &res) {
		if out, err := res.restore(call, temp); err == nil {
			return out, nil
		}
	}

	out, err := p.Run(ctx, call.Cmd)
	if err != nil || !call.Usable(out) {
		return out, err
	}

	// If a file changed after it was hashed, it is not known which content the tool has seen.
	if slices.ContainsFunc(files, func(f string) bool { return !c.Files.Unchanged(f) }) {
		return out, nil
	}

	if res, err := newStored(call, out, temp); err == nil {
		c.Store.Put(key, res)
	}

	return out, nil
}

// temp returns the paths that differ between runs, a longer one before its own directory.
func (call *Call) temp() []string {
	res := slices.Clone(call.Temp)
	if call.Written != "" {
		res = append(res, call.Written)
	}

	slices.SortStableFunc(res, func(a, b string) int { return len(b) - len(a) })

	return res
}

func placeholder(i int) string { return "\x00temp" + strconv.Itoa(i) + "\x00" }

func hide(data []byte, temp []string) []byte {
	for i, path := range temp {
		data = bytes.ReplaceAll(data, []byte(path), []byte(placeholder(i)))
	}

	return data
}

func show(data []byte, temp []string) []byte {
	for i, path := range temp {
		data = bytes.ReplaceAll(data, []byte(placeholder(i)), []byte(path))
	}

	return data
}

func newStored(call *Call, out *Output, temp []string) (*stored, error) {
	res := &stored{Output: Output{
		Stdout: hide(out.Stdout, temp), Stderr: hide(out.Stderr, temp), ExitCode: out.ExitCode,
	}}

	if call.Written == "" {
		return res, nil
	}

	data, err := os.ReadFile(call.Written)
	if errors.Is(err, fs.ErrNotExist) {
		return res, nil
	}

	res.Written, res.HasWritten = hide(data, temp), true

	return res, err
}

func (s *stored) restore(call *Call, temp []string) (*Output, error) {
	if s.HasWritten {
		if err := os.WriteFile(call.Written, show(s.Written, temp), 0o600); err != nil {
			return nil, err
		}
	}

	return &Output{Stdout: show(s.Output.Stdout, temp), Stderr: show(s.Output.Stderr, temp), ExitCode: s.Output.ExitCode}, nil
}

// environment has the variables that change what compilers and clang tools read.
var environment = []string{
	"SDKROOT", "MACOSX_DEPLOYMENT_TARGET", "CPATH", "C_INCLUDE_PATH", "CPLUS_INCLUDE_PATH", "OBJC_INCLUDE_PATH",
	"INCLUDE", "EXTERNAL_INCLUDE", "CL", "_CL_", "GCC_EXEC_PREFIX", "COMPILER_PATH", "CCC_OVERRIDE_OPTIONS",
	"CLANG_CONFIG_FILE_SYSTEM_DIR", "CLANG_CONFIG_FILE_USER_DIR", "DEVELOPER_DIR", "SOURCE_DATE_EPOCH",
}

// key returns the key of call and the files in it. It is not ok if the call can't be cached.
func (c *Cache) key(ctx context.Context, call *Call) (key cache.Key, files []string, ok bool) {
	program, ok := c.program(ctx, call)
	if !ok {
		return key, nil, false
	}

	b := cache.NewKey("tool", c.Salt, runtime.GOOS, runtime.GOARCH, call.Path, program, call.Dir)

	args := make([]string, len(call.Args))
	for i, a := range call.Args {
		args[i] = string(hide([]byte(a), call.temp()))
	}

	b.Add(args...).Add(call.Env...).AddBytes(call.Stdin).Add(call.Content...)

	for _, name := range environment {
		b.Add(name, os.Getenv(name))
	}

	seen := map[string]bool{}
	add := func(path string) {
		if !seen[path] {
			seen[path] = true
			files = append(files, path)
		}
	}

	for i := range call.Entries {
		e := &call.Entries[i]
		b.Add(e.Directory, e.File).Add(e.Arguments...)

		deps := c.deps.Scan(e)
		if deps.Unknown != "" {
			c.log.Debugf("not cached: %s: %s", e.File, deps.Unknown)

			c.mu.Lock()
			c.unknown++
			c.mu.Unlock()

			return key, nil, false
		}

		b.Add(deps.Missing...)

		for _, f := range deps.Files {
			add(f)
		}
	}

	for _, f := range call.Inputs {
		add(f)
	}

	for _, f := range c.configs(files, call.ConfigNames) {
		add(f)
	}

	b.Add(files...)

	for _, f := range files {
		sum, err := c.Files.Hash(f)
		if err != nil {
			c.log.Debugf("not cached: %v", err)
			return key, nil, false
		}

		b.Add(sum)
	}

	return b.Key(), files, true
}

// configs returns the files with one of the names in the directories of files and above.
func (c *Cache) configs(files, names []string) []string {
	if len(names) == 0 {
		return nil
	}

	var (
		res  []string
		done = map[string]bool{}
	)

	for _, f := range files {
		for dir := filepath.Dir(f); !done[dir]; dir = filepath.Dir(dir) {
			done[dir] = true

			for _, name := range names {
				if path := filepath.Join(dir, name); c.exists(path) {
					res = append(res, path)
				}
			}
		}
	}

	return res
}

func (c *Cache) exists(path string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	ok, known := c.dirs[path]
	if !known {
		_, err := os.Stat(path)
		ok = err == nil
		c.dirs[path] = ok
	}

	return ok
}

// program returns what identifies the program of call.
func (c *Cache) program(ctx context.Context, call *Call) (string, bool) {
	if call.Version != "" {
		return call.Version, true
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	id, known := c.programs[call.Path]
	if !known {
		id = identify(ctx, call.Path)
		if ctx.Err() == nil {
			c.programs[call.Path] = id
		}
	}

	return id, id != ""
}

// askTime is the limit for "--version".
const askTime = 10 * time.Second

// identify asks for the version too: /usr/bin/cc on macOS and the wrappers of ccache or Nix stay
// the same when the compiler behind them changes. It returns "" if the program can't be found.
func identify(ctx context.Context, path string) string {
	found, err := exec.LookPath(path)
	if err != nil {
		return ""
	}

	if real, err := filepath.EvalSymlinks(found); err == nil {
		found = real
	}

	fi, err := os.Stat(found)
	if err != nil {
		return ""
	}

	ctx, cancel := context.WithTimeout(ctx, askTime)
	defer cancel()

	out, err := execute(ctx, Cmd{Path: path, Args: []string{"--version"}})
	if err != nil {
		return ""
	}

	return fmt.Sprintf("%s\n%d %d\n%s%s", found, fi.Size(), fi.ModTime().UnixNano(), out.Stdout, out.Stderr)
}

// Cost is a guess of how long a tool works on the entry: the size of all files that it reads.
// Without a Store it is only that of the main file: the scan is not worth it then.
func (c *Cache) Cost(e *compdb.Entry) int64 {
	if c == nil || c.Store == nil {
		if fi, err := os.Stat(e.Path()); err == nil {
			return fi.Size()
		}

		return 0
	}

	return c.deps.Scan(e).Size
}

// Report logs how much the cache has helped.
func (c *Cache) Report() {
	if c == nil || c.Store == nil {
		return
	}

	hits, misses := c.Store.Stats()
	c.log.Infof("cache: %d results reused, %d new, %d calls can't be cached", hits, misses, c.unknown)
}

// systemDirs are the directories that compilers search by themselves. Those that only one
// compiler knows are missing: their headers change together with the compiler.
func systemDirs() []string {
	var res []string

	for _, name := range []string{"CPATH", "C_INCLUDE_PATH", "CPLUS_INCLUDE_PATH", "OBJC_INCLUDE_PATH", "INCLUDE", "EXTERNAL_INCLUDE"} {
		for _, dir := range filepath.SplitList(os.Getenv(name)) {
			if filepath.IsAbs(dir) {
				res = append(res, filepath.Clean(dir))
			}
		}
	}

	if runtime.GOOS == "windows" {
		return res
	}

	roots := []string{""}

	if runtime.GOOS == "darwin" {
		roots = nil

		if sdk := os.Getenv("SDKROOT"); sdk != "" {
			roots = append(roots, sdk)
		} else if sdk := macSDK(); sdk != "" {
			roots = append(roots, sdk)
		}
	}

	res = append(res, "/usr/local/include")

	for _, root := range roots {
		include := filepath.Join(root, "/usr/include")
		res = append(res, include)

		for _, pattern := range []string{"c++/*", "*-linux-*", "*-linux-*/c++/*"} {
			dirs, _ := filepath.Glob(filepath.Join(include, pattern))
			res = append(res, dirs...)
		}
	}

	return slices.DeleteFunc(res, func(d string) bool { return strings.TrimSpace(d) == "" })
}

// Trim deletes old results from time to time.
func (c *Cache) Trim() {
	if c != nil {
		c.Store.Trim()
	}
}
