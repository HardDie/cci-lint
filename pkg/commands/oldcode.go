package commands

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/fsutils"
	"github.com/HardDie/cci-lint/pkg/gitdiff"
	"github.com/HardDie/cci-lint/pkg/result"
)

// oldCodeName stands for a linter in the issues of "--keep-old-code". No linter has this name:
// the issues are about a change, not about code, so directives and exclusions don't apply.
const oldCodeName = "old-code"

// oldCode is the processor that adds an issue for each later change of old code (see ADR 022).
type oldCode struct {
	ctx     context.Context
	options gitdiff.Options
	rev     string
	files   []string // what would be linted without a diff mode
	roots   []string // absolute; deleted files count if they were below
}

func newOldCode(ctx context.Context, cfg *config.Config, wd string, args, files []string, rev string) *oldCode {
	o := &oldCode{
		ctx: ctx, rev: rev, files: files,
		options: gitdiff.Options{
			Dir: wd, FromRev: cfg.Issues.NewFromRev, FromMergeBase: cfg.Issues.NewFromMergeBase,
		},
	}

	for _, arg := range args {
		if !filepath.IsAbs(arg) {
			arg = filepath.Join(wd, arg)
		}

		o.roots = append(o.roots, filepath.Clean(arg))
	}

	if len(args) == 0 {
		o.roots = []string{wd}
	}

	return o
}

func (*oldCode) Name() string { return "old_code" }

func (o *oldCode) Process(issues []result.Issue) ([]result.Issue, error) {
	if o.ctx.Err() != nil {
		return issues, nil // the run reports it
	}

	edits, err := gitdiff.OldCode(o.ctx, o.options, o.rev)
	if o.ctx.Err() != nil {
		return issues, nil
	}

	if err != nil {
		return nil, fmt.Errorf("--%s: %w", keepOldCodeFlag, err)
	}

	names := o.names(edits)

	for _, e := range edits {
		name, what := names[e.Path], "was changed"

		if e.Deleted {
			what = "was deleted"

			if fsutils.IsSource(e.Path) && o.below(e.Path) {
				name = e.Path
			}
		}

		if name == "" {
			continue
		}

		issues = append(issues, result.Issue{
			FromLinter: oldCodeName,
			Text: fmt.Sprintf("code from before the branch %s: restore %s of %s:%s",
				what, lineList(e.Lines), o.rev, e.RevName),
			Pos: result.Position{Filename: name, Line: e.Line},
		})
	}

	return issues, nil
}

// names returns the files to report by the path that git gives them.
func (o *oldCode) names(edits []gitdiff.OldEdit) map[string]string {
	byPath := map[string]gitdiff.File{}
	for _, e := range edits {
		byPath[e.Path] = gitdiff.File{Path: e.Path}
	}

	var changed []gitdiff.File
	for _, f := range byPath {
		changed = append(changed, f)
	}

	changes, res := gitdiff.NewChanges(changed...), map[string]string{}

	for _, file := range o.files {
		if f := changes.File(file); f != nil && res[f.Path] == "" {
			res[f.Path] = file
		}
	}

	return res
}

func (o *oldCode) below(path string) bool {
	for _, root := range o.roots {
		rel, err := filepath.Rel(root, path)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return true
		}
	}

	return false
}

func lineList(lines []gitdiff.Range) string {
	parts := make([]string, 0, len(lines))
	word := "lines "

	if len(lines) == 1 && lines[0].First == lines[0].Last {
		word = "line "
	}

	for _, r := range lines {
		if r.First == r.Last {
			parts = append(parts, fmt.Sprint(r.First))
		} else {
			parts = append(parts, fmt.Sprintf("%d-%d", r.First, r.Last))
		}
	}

	return word + strings.Join(parts, ", ")
}
