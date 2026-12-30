//go:build e2e

package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun_Processing(t *testing.T) {
	r := cciLint(t, copyProject(t, "processing"), "run", "--output.json.path=stdout")
	assert.Equal(t, 1, r.code, r.stderr)
	golden(t, "processing.json", r.stdout)
	assert.Contains(t, r.stderr, "hidden by issues.max-same-issues: 2")

	r = cciLint(t, copyProject(t, "processing"), "run", "--max-same-issues=0", "--uniq-by-line=false")
	assert.Equal(t, 1, r.code, r.stderr)
	golden(t, "processing-all.text", r.stdout)
	assert.Empty(t, r.stderr)
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()

	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull,
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com",
	)

	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}

func writeFile(t *testing.T, path, text string) {
	t.Helper()

	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
}

func TestRun_Diff(t *testing.T) {
	dir := t.TempDir()
	long := "int a; // " + strings.Repeat("x", 60) + "\n"

	writeFile(t, filepath.Join(dir, ".cci-lint.yml"),
		"version: \"1\"\nlinters:\n  default: none\n  enable: [line-length]\n  settings:\n    line-length: {max: 40}\n")
	writeFile(t, filepath.Join(dir, "old.c"), long+"int b;\n")
	writeFile(t, filepath.Join(dir, "same.c"), long)
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "first")

	run := func(code int, args ...string) string {
		t.Helper()

		r := cciLint(t, dir, append([]string{"run"}, args...)...)
		assert.Equal(t, code, r.code, r.stderr)

		return r.stdout
	}

	const text = ": line is 70 characters long, max is 40 (line-length)\n"

	assert.Empty(t, run(0, "--new"))
	assert.JSONEq(t, `{"Issues":[]}`, run(0, "--new", "--output.json.path=stdout"))

	git(t, dir, "checkout", "-q", "-b", "topic")
	writeFile(t, filepath.Join(dir, "old.c"), long+"int b;\n"+long)
	writeFile(t, filepath.Join(dir, "sub", "new.c"), long)

	assert.Equal(t, "old.c:3:1"+text+"sub/new.c:1:1"+text, run(1, "--new"))
	assert.Equal(t, "old.c:1:1"+text+"old.c:3:1"+text+"sub/new.c:1:1"+text, run(1, "--new", "--whole-files"))

	git(t, dir, "add", "old.c")
	assert.Equal(t, "old.c:3:1"+text, run(1, "--staged"))

	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "second")
	assert.Empty(t, run(0, "--staged"))
	assert.Equal(t, "old.c:3:1"+text+"sub/new.c:1:1"+text, run(1, "--new-from-rev=HEAD~1"))
	assert.Equal(t, "old.c:3:1"+text+"sub/new.c:1:1"+text, run(1, "--new-from-merge-base=main"))

	writeFile(t, filepath.Join(dir, "p.diff"), "--- a/old.c\n+++ b/old.c\n@@ -1,0 +1 @@\n+"+long)
	assert.Equal(t, "old.c:1:1"+text, run(1, "--new-from-patch=p.diff"))

	r := cciLint(t, dir, "run", "--new-from-rev=nope")
	assert.Equal(t, 3, r.code)
	assert.Contains(t, r.stderr, "nope")

	r = cciLint(t, dir, "run", "--new", "--staged")
	assert.Equal(t, 3, r.code)
	assert.Contains(t, r.stderr, "--new and --staged can't be used together")
}

// The work is committed, and what follows must only clean it up.
func TestRun_KeepOldCode(t *testing.T) {
	dir := t.TempDir()

	writeFile(t, filepath.Join(dir, ".cci-lint.yml"), "version: \"1\"\nlinters:\n  default: none\n  enable: [line-length]\n")
	writeFile(t, filepath.Join(dir, "src", "a.c"), "int  a;\nint  b;\nint  c;\n")
	writeFile(t, filepath.Join(dir, "gone.c"), "int  g;\n")
	writeFile(t, filepath.Join(dir, "notes.txt"), "old\n")
	git(t, dir, "init", "-q", "-b", "develop")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "first")
	git(t, dir, "checkout", "-q", "-b", "task")
	writeFile(t, filepath.Join(dir, "src", "a.c"), "int  a;\nint  b2;\nint  c;\n")
	git(t, dir, "commit", "-q", "-a", "-m", "work")

	run := func(code int, args ...string) result {
		t.Helper()

		r := cciLint(t, dir, append([]string{"run"}, args...)...)
		assert.Equal(t, code, r.code, r.stderr)

		return r
	}

	const base = "--new-from-merge-base=develop"

	assert.Empty(t, run(0, base, "--keep-old-code").stdout)

	writeFile(t, filepath.Join(dir, "src", "a.c"), "int a;\nint b2;\nint  c;\n")
	writeFile(t, filepath.Join(dir, "notes.txt"), "new\n")
	require.NoError(t, os.Remove(filepath.Join(dir, "gone.c")))

	const (
		changed = "src/a.c:1: code from before the branch was changed: restore line 1 of HEAD:src/a.c (old-code)\n"
		deleted = "gone.c:1: code from before the branch was deleted: restore line 1 of HEAD:gone.c (old-code)\n"
	)

	assert.Empty(t, run(0, base).stdout)
	assert.Equal(t, deleted+changed, run(1, base, "--keep-old-code").stdout)
	assert.Equal(t, changed, run(1, base, "--keep-old-code", "src").stdout)

	git(t, dir, "commit", "-q", "-a", "-m", "cleanup")
	assert.Empty(t, run(0, base, "--keep-old-code").stdout)
	assert.Equal(t, strings.ReplaceAll(deleted+changed, "HEAD", "HEAD~1"), run(1, base, "--keep-old-code=HEAD~1").stdout)

	// Nothing is left to lint.
	git(t, dir, "reset", "-q", "--hard", "develop")
	require.NoError(t, os.Remove(filepath.Join(dir, "gone.c")))
	assert.Equal(t, deleted, run(1, base, "--keep-old-code").stdout)

	assert.Contains(t, run(3, "--new", "--keep-old-code").stderr, "--keep-old-code needs --new-from-merge-base or --new-from-rev")
	assert.Contains(t, run(3, base, "--keep-old-code=").stderr, "the revision is empty")
	assert.Contains(t, run(3, base, "--keep-old-code=nope").stderr, "--keep-old-code: can't find revision")
}

// A changed header is checked through an unchanged source that includes it.
func TestRun_DiffHeader(t *testing.T) {
	if _, err := exec.LookPath("clang"); err != nil {
		if _, err := exec.LookPath("gcc"); err != nil {
			t.Skip("no compiler")
		}
	}

	dir := t.TempDir()

	writeFile(t, filepath.Join(dir, "inc", "a.h"), "static inline int f(void) { return 1; }\n")
	writeFile(t, filepath.Join(dir, "src", "a.c"), "#include \"../inc/a.h\"\nint g(void) { int old; return f(); }\n")
	git(t, dir, "init", "-q")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "first")
	writeFile(t, filepath.Join(dir, "inc", "a.h"), "static inline int f(void) { int fresh; return 1; }\n")

	r := cciLint(t, dir, "run", "--new", "--default=none", "-E", "compiler-warnings")
	assert.Equal(t, 1, r.code, r.stderr)
	assert.Contains(t, r.stdout, "inc/a.h:1:33: unused variable")
	assert.NotContains(t, r.stdout, "old")
}

func TestRun_Fix(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.c")

	writeFile(t, file, "/* reci"+"eve */\r\nint a;  \r\nint sepe"+"rate;")

	args := []string{"run", "--default=none", "-E", "misspell,whitespace,line-length,banned-api", "--fix"}

	r := cciLint(t, dir, args...)
	assert.Equal(t, 0, r.code, r.stderr)
	assert.Empty(t, r.stdout)

	got, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "/* receive */\r\nint a;\r\nint sepe"+"rate;\r\n", string(got))
}

// Old code stays as it is.
func TestRun_DiffFix(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.c")

	writeFile(t, file, "int a;  \nint b;\n")
	git(t, dir, "init", "-q")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "first")
	writeFile(t, file, "int a;  \nint b;\nint c;  \n")

	r := cciLint(t, dir, "run", "--new", "--fix", "--default=none", "-E", "whitespace")
	assert.Equal(t, 0, r.code, r.stdout+r.stderr)

	got, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "int a;  \nint b;\nint c;\n", string(got))
}
