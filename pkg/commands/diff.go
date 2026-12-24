package commands

import (
	"slices"

	"github.com/HardDie/cci-lint/pkg/ccflags"
	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/fsutils"
	"github.com/HardDie/cci-lint/pkg/gitdiff"
	"github.com/HardDie/cci-lint/pkg/logutils"
)

// selectChanged picks what to lint in a diff mode. Both results are empty if none of files changed.
//
// Lint are the changed ones of files. Mains are for tools with a compiler front end, see
// linter.Context: the changed sources, and for each changed header one source that includes it.
// One is enough, because a header gives nearly the same issues in each of them, and a common header
// would select the whole project. A changed source is preferred: it is linted anyway.
//
// Mains are nil if needMains is false, which saves the search for includes.
func selectChanged(files []string, changes *gitdiff.Changes, resolver *ccflags.Resolver, needMains bool,
	log logutils.Log,
) (lint, mains []string) {
	var headers, others []string

	for _, f := range files {
		changed, header := changes.File(f) != nil, fsutils.IsHeader(f)

		if changed {
			lint = append(lint, f)
		}

		switch {
		case changed && header:
			headers = append(headers, f)
		case changed:
			mains = append(mains, f)
		case !header:
			others = append(others, f)
		}
	}

	if !needMains {
		return lint, nil
	}

	if len(headers) == 0 {
		return lint, mains
	}

	var (
		entries []compdb.Entry
		owners  []string // the source of each entry
	)

	for _, f := range slices.Concat(mains, others) {
		for _, e := range resolver.ForFile(f).Entries {
			entries = append(entries, e)
			owners = append(owners, f)
		}
	}

	var alone []string

	for i, n := range compdb.FirstIncluders(entries, headers) {
		if n < 0 {
			alone = append(alone, headers[i])
			continue
		}

		log.Debugf("changed header %s is checked in %s", headers[i], owners[n])

		if !slices.Contains(mains, owners[n]) {
			mains = append(mains, owners[n])
		}
	}

	// As in linter.Context.MainFiles: many headers can't be compiled alone.
	if len(mains) == 0 {
		return lint, headers
	}

	for _, h := range alone {
		log.Infof("no source includes the changed header %s: only native linters check it", h)
	}

	slices.Sort(mains)

	return lint, mains
}
