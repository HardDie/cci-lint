// Package ccflags answers which compiler calls a file gets (see ADR 003):
// from the compilation database, from a file that includes it, or from "run.fallback".
package ccflags

import (
	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/fsutils"
)

// Origin tells where the flags of a file come from.
type Origin int

// Origins, best first.
const (
	// FromDatabase means the file's own database entries.
	FromDatabase Origin = iota + 1
	// FromIncluder means the entry of a main file that includes this header.
	FromIncluder
	// FromFallback means "run.fallback".
	FromFallback
)

func (o Origin) String() string {
	switch o {
	case FromDatabase:
		return "database"
	case FromIncluder:
		return "includer"
	case FromFallback:
		return "fallback"
	default:
		return "unknown"
	}
}

// Calls are the compiler calls of one file.
type Calls struct {
	Origin Origin
	// Entries has at least one entry, and each names the file as its main file.
	// Several mean that the build compiles the file several times.
	// They must not be modified.
	Entries []compdb.Entry
}

// Resolver finds the compiler calls of a file. It is safe for concurrent use.
type Resolver struct {
	db       *compdb.Database
	fallback *Fallback
}

// NewResolver returns a resolver; db is nil when there is no database.
func NewResolver(db *compdb.Database, fallback *Fallback) *Resolver {
	return &Resolver{db: db, fallback: fallback}
}

// ForFile returns the compiler calls of file, an absolute path.
//
// Entries from the database are as the build wrote them, output flags included.
// To check a file without writing anything, replace -c with -fsyntax-only (/c with /Zs for cl).
// With both, clang warns about the unused -c, and that is an error if the build has -Werror.
func (r *Resolver) ForFile(file string) Calls {
	if own := r.db.Lookup(file); len(own) > 0 {
		return Calls{Origin: FromDatabase, Entries: own}
	}

	if fsutils.IsHeader(file) {
		if e, ok := r.db.Includer(file); ok {
			return Calls{Origin: FromIncluder, Entries: []compdb.Entry{e.ForHeader(file)}}
		}
	}

	return Calls{Origin: FromFallback, Entries: []compdb.Entry{r.fallback.Entry(file)}}
}
