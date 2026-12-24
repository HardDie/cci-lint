package gitdiff

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// isolate keeps the user's git configuration, and a git hook that runs the tests, out of them.
func isolate(t *testing.T) {
	t.Helper()

	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}

	for _, name := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_PREFIX"} {
		if old, ok := os.LookupEnv(name); ok {
			require.NoError(t, os.Unsetenv(name))
			t.Cleanup(func() { _ = os.Setenv(name, old) })
		}
	}

	for k, v := range map[string]string{
		"GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_SYSTEM": os.DevNull, "LC_ALL": "C",
		"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@example.com",
		"GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@example.com",
	} {
		t.Setenv(k, v)
	}
}

type testRepo struct {
	t   *testing.T
	dir string
}

func newRepo(t *testing.T) testRepo {
	t.Helper()
	isolate(t)

	r := testRepo{t, filepath.Join(t.TempDir(), "my repo é")}
	require.NoError(t, os.Mkdir(r.dir, 0o755))
	r.git("init", "-q")
	r.git("symbolic-ref", "HEAD", "refs/heads/main")
	r.git("config", "core.autocrlf", "false")

	return r
}

func (r testRepo) git(args ...string) string {
	r.t.Helper()

	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	out, err := cmd.CombinedOutput()
	require.NoError(r.t, err, "git %v: %s", args, out)

	return strings.TrimSpace(string(out))
}

func (r testRepo) path(name string) string { return filepath.Join(r.dir, filepath.FromSlash(name)) }

func (r testRepo) write(name, text string) {
	r.t.Helper()
	require.NoError(r.t, os.MkdirAll(filepath.Dir(r.path(name)), 0o755))
	require.NoError(r.t, os.WriteFile(r.path(name), []byte(text), 0o600))
}

func (r testRepo) commit() string {
	r.t.Helper()
	r.git("add", "-A")
	r.git("commit", "-q", "--allow-empty", "-m", "x")

	return r.git("rev-parse", "HEAD")
}

func (r testRepo) load(o Options) map[string]File {
	r.t.Helper()

	if o.Dir == "" {
		o.Dir = r.dir
	}

	c, err := Load(r.t.Context(), o)
	require.NoError(r.t, err)

	return r.byName(c)
}

// byName returns the changes by name relative to the repository, without Path.
func (r testRepo) byName(c *Changes) map[string]File {
	r.t.Helper()

	res := map[string]File{}

	for _, f := range c.Files() {
		rel, err := filepath.Rel(r.dir, f.Path)
		require.NoError(r.t, err)

		f.Path = ""
		res[filepath.ToSlash(rel)] = f
	}

	return res
}

const ten = "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n"

func TestLoad_New(t *testing.T) {
	r := newRepo(t)
	r.write(".gitignore", "ignored.c\n")
	r.write("src/a.c", ten)
	r.write("src/crlf é.c", strings.ReplaceAll(ten, "\n", "\r\n"))
	r.write("old.c", ten)
	r.write("gone.c", "x\n")
	r.write("same.c", ten+"x\n")
	r.commit()

	assert.Empty(t, r.load(Options{New: true}), "no changes, and no fall back to the last commit")

	r.write("src/a.c", strings.Replace(ten, "5\n", "five\nfive\n", 1))
	r.write("src/crlf é.c", strings.ReplaceAll(ten+"11\n", "\n", "\r\n"))
	r.git("add", "src")
	r.git("mv", "old.c", "moved.c")
	r.write("moved.c", ten+"11\n")
	require.NoError(t, os.Remove(r.path("gone.c")))
	r.write("ignored.c", "x\n")
	r.write("new dir/ü.c", "x\n")
	r.write("bin.c", "a\x00b")
	r.git("add", "-N", "bin.c")

	want := map[string]File{
		"src/a.c":      {Lines: []Range{{5, 6}}},
		"src/crlf é.c": {Lines: []Range{{11, 11}}},
		"moved.c":      {Lines: []Range{{11, 11}}},
		"new dir/ü.c":  {Whole: true},
		"bin.c":        {Whole: true},
	}
	assert.Equal(t, want, r.load(Options{New: true}))
	assert.Equal(t, want, r.load(Options{New: true, Dir: r.path("src")}), "from a subdirectory")
}

func TestLoad_UserConfig(t *testing.T) {
	r := newRepo(t)
	r.write("é a.c", ten)
	r.write("sub/b.c", ten)
	r.commit()
	r.write("é a.c", strings.Replace(ten, "5", "five", 1))
	r.write("sub/b.c", strings.Replace(ten, "6", "six", 1))

	for _, kv := range [][2]string{
		{"diff.noprefix", "true"}, {"diff.mnemonicPrefix", "true"}, {"diff.external", "false"},
		{"color.ui", "always"}, {"color.diff", "always"}, {"diff.context", "9"}, {"diff.interHunkContext", "9"},
		{"diff.relative", "true"}, {"diff.renames", "false"}, {"core.quotePath", "true"},
	} {
		r.git("config", kv[0], kv[1])
	}

	t.Setenv("GIT_DIFF_OPTS", "--unified=7")
	t.Setenv("GIT_EXTERNAL_DIFF", "false")

	want := map[string]File{"é a.c": {Lines: []Range{{5, 5}}}, "sub/b.c": {Lines: []Range{{6, 6}}}}
	assert.Equal(t, want, r.load(Options{New: true, Dir: r.path("sub")}))
}

func TestLoad_NoCommits(t *testing.T) {
	r := newRepo(t)
	r.write("a.c", "a\n")
	r.write("b.c", "b\n")
	r.git("add", "a.c")

	assert.Equal(t, map[string]File{"a.c": {Whole: true, Lines: []Range{{1, 1}}}, "b.c": {Whole: true}},
		r.load(Options{New: true}))
	assert.Equal(t, map[string]File{"a.c": {Whole: true, Lines: []Range{{1, 1}}}}, r.load(Options{Staged: true}))

	_, err := Load(t.Context(), Options{Dir: r.dir, FromMergeBase: "main"})
	assert.ErrorContains(t, err, `can't find revision "main"`)
}

func TestLoad_Staged(t *testing.T) {
	r := newRepo(t)
	r.write("a.c", ten)
	r.write("clean.c", ten)
	r.write("unstaged.c", ten)
	r.write("bin.c", "a\x00b")
	r.write("removed.c", ten+"r\n")
	r.commit()

	r.write("a.c", "1\n2\nthree\n4\n5\n6\n7\neight\nnine\nten\n")
	r.write("clean.c", ten+"11\n")
	r.write("new.c", "a\nb\nc\n")
	r.write("whole.c", "a\n")
	r.write("empty.c", "")
	r.write("bin.c", "a\x00c")
	r.write("removed.c", ten+"r\ns\n")
	r.git("add", "-A")

	// Staged are 3 and 8-10. Two lines go above them, and nine changes again.
	r.write("a.c", "0\n0\n1\n2\nthree\n4\nFIVE\n6\n7\neight\nNINE\nten\n")
	r.write("new.c", "a\nx\nb\nc\n")
	r.write("empty.c", "later\n")
	r.write("bin.c", "a\x00d")
	r.write("unstaged.c", ten+"11\n")
	r.write("untracked.c", "x\n")
	require.NoError(t, os.Remove(r.path("removed.c")))

	assert.Equal(t, map[string]File{
		"a.c":     {Lines: []Range{{5, 5}, {10, 10}, {12, 12}}},
		"clean.c": {Lines: []Range{{11, 11}}},
		"new.c":   {Lines: []Range{{1, 1}, {3, 4}}},
		"whole.c": {Whole: true, Lines: []Range{{1, 1}}},
		"empty.c": {},
		"bin.c":   {Whole: true},
	}, r.load(Options{Staged: true}))
}

func TestLoad_StagedConflict(t *testing.T) {
	r := newRepo(t)
	r.write("a.c", ten)
	r.write("b.c", ten)
	r.commit()
	r.git("checkout", "-q", "-b", "other")
	r.write("a.c", "other\n"+ten)
	r.write("b.c", ten+"11\n")
	r.commit()
	r.git("checkout", "-q", "main")
	r.write("a.c", "main\n"+ten)
	r.commit()

	cmd := exec.Command("git", "merge", "other")
	cmd.Dir = r.dir
	require.Error(t, cmd.Run())

	assert.Equal(t, map[string]File{"b.c": {Lines: []Range{{11, 11}}}}, r.load(Options{Staged: true}))
	r.write("b.c", "0\n"+ten+"11\n")
	assert.Equal(t, map[string]File{"b.c": {Lines: []Range{{12, 12}}}}, r.load(Options{Staged: true}))
	r.write("b.c", ten+"11\n")

	got := r.load(Options{New: true})
	assert.Equal(t, []Range{{11, 11}}, got["b.c"].Lines)
	assert.NotEmpty(t, got["a.c"].Lines)
}

func TestLoad_Revisions(t *testing.T) {
	r := newRepo(t)
	r.write("a.c", ten)
	base := r.commit()
	r.git("checkout", "-q", "-b", "feature")
	r.write("a.c", ten+"11\n")
	r.commit()
	r.write("new.c", "x\n")
	r.git("checkout", "-q", "main")
	r.write("main.c", "x\n")
	r.git("add", "main.c")
	r.git("commit", "-q", "-m", "x")
	r.git("checkout", "-q", "feature")

	want := map[string]File{"a.c": {Lines: []Range{{11, 11}}}, "new.c": {Whole: true}}
	assert.Equal(t, want, r.load(Options{FromRev: base}))
	assert.Equal(t, want, r.load(Options{FromRev: "HEAD~"}))
	assert.Equal(t, want, r.load(Options{FromMergeBase: "main"}))

	for _, rev := range []string{"nope", "HEAD..main"} {
		_, err := Load(t.Context(), Options{Dir: r.dir, FromRev: rev})
		require.ErrorContains(t, err, `can't find revision "`+rev+`": git: fatal: `)
		assert.NotContains(t, err.Error(), "shallow")
	}

	_, err := Load(t.Context(), Options{Dir: r.dir, FromRev: "--output=x"})
	require.EqualError(t, err, `invalid revision "--output=x"`)

	r.git("checkout", "-q", "--orphan", "island")
	r.commit()

	_, err = Load(t.Context(), Options{Dir: r.dir, FromMergeBase: "main"})
	require.ErrorContains(t, err, `can't find a merge base of HEAD and "main"`)

	clone := testRepo{t, filepath.Join(t.TempDir(), "clone")}
	r.git("clone", "-q", "--depth=1", "file://"+filepath.ToSlash(ensureSlash(r.dir)), clone.dir)

	_, err = Load(t.Context(), Options{Dir: clone.dir, FromRev: base})
	require.ErrorContains(t, err, "the clone is shallow: fetch more history")
}

// ensureSlash makes "C:\x" "/C:\x", as file URLs need.
func ensureSlash(path string) string {
	if strings.HasPrefix(path, "/") {
		return path
	}

	return "/" + path
}

func TestLoad_InnerRepositories(t *testing.T) {
	r := newRepo(t)
	r.write("a.c", "x\n")
	r.commit()

	inner := testRepo{t, r.path("inner")}
	require.NoError(t, os.Mkdir(inner.dir, 0o755))
	inner.git("init", "-q")
	inner.write("i.c", "x\n")
	inner.commit()

	assert.Empty(t, r.load(Options{New: true}))
}

func TestLoad_Links(t *testing.T) {
	r := newRepo(t)
	r.write("src/a.c", "x\n")
	r.commit()
	r.write("src/a.c", "y\n")

	link := filepath.Join(filepath.Dir(r.dir), "link")
	if err := os.Symlink(r.dir, link); err != nil {
		t.Skip(err)
	}

	src := filepath.Join(filepath.Dir(r.dir), "src")
	require.NoError(t, os.Symlink(r.path("src"), src))
	require.NoError(t, os.Symlink("src", r.path("inside")))

	c, err := Load(t.Context(), Options{Dir: link, New: true})
	require.NoError(t, err)
	require.Len(t, c.Files(), 1, "the link itself is not a source")
	assert.Equal(t, filepath.Join(link, "src", "a.c"), c.Files()[0].Path, "spelled as Dir")
	assert.NotNil(t, c.File(r.path("src/a.c")))
	assert.NotNil(t, c.File(r.path("inside/a.c")))

	c, err = Load(t.Context(), Options{Dir: src, New: true})
	require.NoError(t, err)
	assert.NotNil(t, c.File(filepath.Join(src, "a.c")), "a link into the repository")
}

func TestLoad_Patch(t *testing.T) {
	r := newRepo(t)
	r.write("src/a.c", ten)
	r.write("b/b.c", ten)
	r.write("n.c", "x\n")

	patch := filepath.Join(t.TempDir(), "p.diff")
	load := func(text string) (*Changes, error) {
		require.NoError(t, os.WriteFile(patch, []byte(text), 0o600))
		return Load(t.Context(), Options{Dir: r.path("src"), Patch: patch})
	}

	const hunk = "@@ -1 +1 @@\n-a\n+b\n"

	c, err := load("--- a/src/a.c\n+++ b/src/a.c\n" + hunk +
		"--- /dev/null\n+++ b/b.c\n@@ -0,0 +1 @@\n+x\n" + // no prefix: there is no b.c in the root
		"--- a/missing.c\n+++ b/missing.c\n" + hunk +
		// The next commit adds a line above and changes line 5; then a file comes and goes.
		"diff --git a/src/a.c b/src/a.c\n--- a/src/a.c\n+++ b/src/a.c\n@@ -0,0 +1 @@\n+0\n@@ -4 +5 @@\n-4\n+5\n" +
		"--- /dev/null\n+++ b/n.c\n@@ -0,0 +1 @@\n+x\n--- a/n.c\n+++ /dev/null\n@@ -1 +0,0 @@\n-x\n")
	require.NoError(t, err)

	got := r.byName(c)
	assert.Equal(t, File{Whole: true, Lines: []Range{{1, 1}}}, got["b/b.c"])
	assert.Equal(t, []Range{{1, 1}, {2, 2}, {5, 5}}, got["src/a.c"].Lines)
	assert.NotContains(t, got, "missing.c")

	abs := "--- " + r.path("src/a.c") + "\n+++ " + r.path("src/a.c") + "\n" + hunk
	c, err = load(abs)
	require.NoError(t, err)
	assert.Contains(t, r.byName(c), "src/a.c")

	c, err = load("\n")
	require.NoError(t, err)
	assert.Empty(t, c.Files())
	assert.Nil(t, c.File(r.path("src/a.c")))

	_, err = load("nothing here\n")
	require.ErrorContains(t, err, "it has no unified diff")

	_, err = load(hunk)
	require.ErrorContains(t, err, "p.diff: line 1: hunk without a file name")

	_, err = Load(t.Context(), Options{Dir: r.dir, Patch: patch + "x"})
	require.ErrorContains(t, err, "can't read the patch")
}

func TestLoad_NotARepository(t *testing.T) {
	isolate(t)

	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.c"), []byte("x\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "p"), []byte("--- a.c\n+++ a.c\n@@ -1 +1 @@\n-y\n+x\n"), 0o600))

	_, err := Load(t.Context(), Options{Dir: dir, New: true})
	require.ErrorContains(t, err, "not a git repository")

	check := func() {
		c, err := Load(t.Context(), Options{Dir: dir, Patch: filepath.Join(dir, "p")})
		require.NoError(t, err)
		assert.NotNil(t, c.File(filepath.Join(dir, "a.c")))
	}
	check()

	t.Setenv("PATH", t.TempDir())
	check()

	_, err = Load(t.Context(), Options{Dir: dir, New: true})
	require.ErrorContains(t, err, "can't run git, which diff modes need")
}

func TestLoad_Errors(t *testing.T) {
	r := newRepo(t)

	for _, o := range []Options{{Dir: r.dir}, {Dir: r.dir, New: true, Staged: true}} {
		_, err := Load(t.Context(), o)
		require.EqualError(t, err, "exactly one diff mode must be set")
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := Load(ctx, Options{Dir: r.dir, New: true})
	require.ErrorIs(t, err, context.Canceled)
}

func TestFile_Has(t *testing.T) {
	f := File{Lines: []Range{{2, 3}, {7, 7}, {9, 12}}}
	for line, want := range []bool{false, false, true, true, false, false, false, true, false, true, true, true, true, false} {
		assert.Equal(t, want, f.Has(line), line)
	}

	assert.True(t, (&File{Whole: true}).Has(0))
	assert.False(t, (&File{}).Has(1))
}

func TestChanges_File(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.c"), filepath.Join(dir, "b.c")
	require.NoError(t, os.WriteFile(a, []byte("x"), 0o600))
	require.NoError(t, os.WriteFile(b, []byte("x"), 0o600))

	c := NewChanges(File{Path: a}, File{Path: filepath.Join(dir, "missing.c")})
	assert.Len(t, c.Files(), 1)
	assert.NotNil(t, c.File(filepath.Join(dir, "x", "..", "a.c")))
	assert.Nil(t, c.File(b))
	assert.Nil(t, c.File(filepath.Join(dir, "missing.c")))

	if runtime.GOOS == "windows" {
		assert.NotNil(t, c.File(strings.ToUpper(a)))
	}
}
