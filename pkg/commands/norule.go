package commands

import (
	"maps"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
)

// warnNoRule lists the messages of tools that cci-lint has no linter for: see ADR 020.
func warnNoRule(issues []result.Issue, log logutils.Log) {
	count := map[string]int{}

	for _, i := range issues {
		if i.NoRule {
			name := strings.TrimSuffix(i.Text[strings.LastIndex(i.Text, "(")+1:], ")")
			count[i.FromLinter+":"+name]++
		}
	}

	for _, name := range slices.Sorted(maps.Keys(count)) {
		log.Warnf("no linter knows the message %s (%d issues); please report it to cci-lint", name, count[name])
	}
}
