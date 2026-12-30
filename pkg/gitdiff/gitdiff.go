package gitdiff

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Options say what to compare. Exactly one mode must be set.
type Options struct {
	// Dir is an absolute directory in the repository. The changes are of the whole repository.
	Dir string

	// New is for the working tree against HEAD, untracked files included.
	New bool
	// Staged is for the index against HEAD.
	Staged bool
	// FromRev is for the working tree against this revision, untracked files included.
	FromRev string
	// FromMergeBase is as FromRev, for the merge base of HEAD and this branch.
	FromMergeBase string
	// Patch is the absolute path of a unified diff. It does not need git.
	Patch string
}

// Load returns the changes. Lines are those of the working tree, because linters read it.
//
// Submodules and other repositories inside of this one are left out.
func Load(ctx context.Context, o Options) (*Changes, error) {
	modes := 0

	for _, on := range []bool{o.New, o.Staged, o.FromRev != "", o.FromMergeBase != "", o.Patch != ""} {
		if on {
			modes++
		}
	}

	if modes != 1 {
		return nil, errors.New("exactly one diff mode must be set")
	}

	r := &repo{dir: o.Dir}
	rootErr := r.findRoot(ctx)

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if o.Patch != "" {
		if rootErr != nil {
			r.root = o.Dir
		}

		return r.patch(o.Patch)
	}

	if rootErr != nil {
		return nil, rootErr
	}

	var (
		base string
		err  error
	)

	switch {
	case o.FromRev != "":
		base, err = r.commit(ctx, o.FromRev)
	case o.FromMergeBase != "":
		base, err = r.mergeBase(ctx, o.FromMergeBase)
	default:
		base, err = r.head(ctx)
	}

	if err != nil {
		return nil, err
	}

	if o.Staged {
		return r.staged(ctx, base)
	}

	return r.workingTree(ctx, base)
}

type repo struct {
	dir string
	// root is the top directory, spelled as dir is.
	root string
}

// git returns the output of a git command.
func (r *repo) git(ctx context.Context, args ...string) (string, error) {
	// Command refuses a program from the current directory.
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = r.dir
	// Don't write to the index, and don't let the user add context lines.
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0", "GIT_DIFF_OPTS=")

	var stdout, stderr bytes.Buffer

	cmd.Stdout, cmd.Stderr = &stdout, &stderr

	err := cmd.Run()

	var exit *exec.ExitError

	switch {
	case err == nil:
		return stdout.String(), nil
	case ctx.Err() != nil:
		return "", ctx.Err()
	case !errors.As(err, &exit):
		return "", fmt.Errorf("can't run git, which diff modes need: %w", err)
	}

	msg := strings.TrimSpace(stderr.String())
	if msg == "" {
		msg = err.Error()
	}

	return "", &gitError{msg: msg}
}

// gitError means that git ran and failed.
type gitError struct{ msg string }

func (e *gitError) Error() string { return "git: " + e.msg }

func trimNewline(s string) string { return strings.TrimRight(s, "\r\n") }

// findRoot sets root. Git resolves links and short Windows names in the path that it prints,
// but paths must begin as dir does, so root is found by going up from dir if possible.
func (r *repo) findRoot(ctx context.Context) error {
	top, err := r.git(ctx, "rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}

	prefix, err := r.git(ctx, "rev-parse", "--show-prefix")
	if err != nil {
		return err
	}

	r.root = filepath.FromSlash(trimNewline(top))

	up := filepath.Clean(r.dir)
	for range strings.Count(trimNewline(prefix), "/") {
		up = filepath.Dir(up)
	}

	// They differ if dir is a link into the repository.
	upInfo, upErr := os.Stat(up)
	topInfo, topErr := os.Stat(r.root)

	if upErr == nil && (topErr != nil || os.SameFile(upInfo, topInfo)) {
		r.root = up
	}

	return nil
}

func (r *repo) path(name string) string {
	name = filepath.FromSlash(name)
	if filepath.IsAbs(name) { // in a patch
		return filepath.Clean(name)
	}

	return filepath.Join(r.root, name)
}

// head returns HEAD, or the empty tree if there are no commits yet.
func (r *repo) head(ctx context.Context) (string, error) {
	var failed *gitError

	out, err := r.git(ctx, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	if errors.As(err, &failed) {
		// The input is empty. The hash depends on the format of the repository.
		out, err = r.git(ctx, "hash-object", "-t", "tree", "--stdin")
	}

	return trimNewline(out), err
}

func (r *repo) commit(ctx context.Context, rev string) (string, error) {
	// No name of a revision begins so, and git would take it for an option.
	if strings.HasPrefix(rev, "-") {
		return "", fmt.Errorf("invalid revision %q", rev)
	}

	out, err := r.git(ctx, "rev-parse", "--verify", rev+"^{commit}")
	if err != nil {
		return "", r.explain(ctx, fmt.Errorf("can't find revision %q: %w", rev, err))
	}

	return trimNewline(out), nil
}

func (r *repo) mergeBase(ctx context.Context, branch string) (string, error) {
	other, err := r.commit(ctx, branch)
	if err != nil {
		return "", err
	}

	head, err := r.commit(ctx, "HEAD")
	if err != nil {
		return "", err
	}

	out, err := r.git(ctx, "merge-base", head, other)
	if err != nil {
		return "", r.explain(ctx, fmt.Errorf("can't find a merge base of HEAD and %q: %w", branch, err))
	}

	return trimNewline(out), nil
}

// explain adds a hint to err if missing history may be the reason.
func (r *repo) explain(ctx context.Context, err error) error {
	out, shallowErr := r.git(ctx, "rev-parse", "--is-shallow-repository")
	if shallowErr != nil || trimNewline(out) != "true" {
		return err
	}

	return fmt.Errorf("%w\nthe clone is shallow: fetch more history, such as with \"git fetch --unshallow\""+
		" or \"fetch-depth: 0\" of actions/checkout", err)
}

// diff runs "git diff" so that the user's configuration does not change the output.
func (r *repo) diff(ctx context.Context, args ...string) ([]*fileDiff, error) {
	out, err := r.git(ctx, append([]string{
		// Older versions of git have no options for these.
		"-c", "core.quotePath=false", "-c", "diff.relative=false",
		"diff", "--patch", "--unified=0", "--inter-hunk-context=0", "--diff-algorithm=default",
		"--no-color", "--no-ext-diff", "--no-textconv", "--ignore-submodules=all", "--submodule=short",
		"--src-prefix=a/", "--dst-prefix=b/",
	}, args...)...)
	if err != nil {
		return nil, err
	}

	files, err := parse(out)
	if err != nil {
		return nil, fmt.Errorf("can't read the output of git diff: %w", err)
	}

	return files, nil
}

func (r *repo) workingTree(ctx context.Context, base string) (*Changes, error) {
	diffs, err := r.diff(ctx, "--find-renames", base, "--")
	if err != nil {
		return nil, err
	}

	files := map[string]File{}
	for _, d := range diffs {
		r.add(files, d, d.names()[0])
	}

	paths, err := r.untracked(ctx)
	if err != nil {
		return nil, err
	}

	for _, path := range paths {
		files[path] = File{Path: path, Whole: true}
	}

	return changes(files), nil
}

// untracked returns the paths of the files that git does not know and does not ignore.
func (r *repo) untracked(ctx context.Context) ([]string, error) {
	// ":/" is the root: by default only files below dir are listed.
	out, err := r.git(ctx, "ls-files", "--others", "--exclude-standard", "--full-name", "-z", "--", ":/")
	if err != nil {
		return nil, err
	}

	var res []string

	for name := range strings.SplitSeq(out, "\x00") {
		if name != "" && !strings.HasSuffix(name, "/") { // a directory is another repository
			res = append(res, r.path(name))
		}
	}

	return res, nil
}

// staged finds the staged lines in the working tree. Those that were changed again since
// are left out: what is there now is not staged.
func (r *repo) staged(ctx context.Context, base string) (*Changes, error) {
	diffs, err := r.diff(ctx, "--cached", "--find-renames", base, "--")
	if err != nil {
		return nil, err
	}

	files := map[string]File{}
	for _, d := range diffs {
		r.add(files, d, d.names()[0])
	}

	// Without --ours, files with conflicts come as combined diffs. They can't be committed anyway.
	diffs, err = r.diff(ctx, "--ours", "--no-renames", "--diff-filter=M", "--")
	if err != nil {
		return nil, err
	}

	for _, d := range diffs {
		path := r.path(d.names()[0])

		f, ok := files[path]
		if !ok || len(d.edits) == 0 || f.Whole && f.Lines == nil && !d.created {
			continue // the staged lines are not known if f is binary
		}

		files[path] = File{Path: path, Lines: moveLines(f.Lines, d.edits)}
	}

	return changes(files), nil
}

// patch reads the diff in file.
func (r *repo) patch(file string) (*Changes, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("can't read the patch: %w", err)
	}

	diffs, err := parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("can't read the patch %s: %w", file, err)
	}

	if len(diffs) == 0 && len(bytes.TrimSpace(data)) > 0 {
		return nil, fmt.Errorf("can't read the patch %s: it has no unified diff", file)
	}

	files := map[string]File{}

	for _, d := range diffs {
		names := d.names()
		name := names[0]

		for _, n := range names {
			if _, err := os.Lstat(r.path(n)); err == nil {
				name = n
				break
			}
		}

		r.add(files, d, name)
	}

	return changes(files), nil
}

// add adds the change d of the file name.
func (r *repo) add(files map[string]File, d *fileDiff, name string) {
	path := r.path(name)

	if d.deleted || name == "" {
		delete(files, path)
		return
	}

	f := File{Path: path, Whole: d.created || d.binary, Lines: d.lines()}

	// A patch with several commits can change a file again.
	if prev, ok := files[path]; ok {
		f.Whole = f.Whole || prev.Whole
		f.Lines = mergeLines(moveLines(prev.Lines, d.edits), f.Lines)
	}

	files[path] = f
}
