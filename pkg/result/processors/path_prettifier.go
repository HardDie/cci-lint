package processors

import (
	"path/filepath"
	"strings"

	"github.com/HardDie/cci-lint/pkg/result"
)

// PathPrettifier makes issue paths relative to a base directory.
// Paths outside the base stay absolute.
type PathPrettifier struct {
	base string
}

// NewPathPrettifier returns a processor relative to base.
func NewPathPrettifier(base string) *PathPrettifier {
	return &PathPrettifier{base: base}
}

func (*PathPrettifier) Name() string { return "path_prettifier" }

func (p *PathPrettifier) Process(issues []result.Issue) ([]result.Issue, error) {
	for i := range issues {
		name := issues[i].Pos.Filename
		if !filepath.IsAbs(name) {
			continue
		}

		rel, err := filepath.Rel(p.base, name)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}

		issues[i].Pos.Filename = rel
	}

	return issues, nil
}
