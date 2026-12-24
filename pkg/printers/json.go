package printers

import (
	"encoding/json"
	"io"

	"github.com/HardDie/cci-lint/pkg/result"
)

// JSONResult is the JSON output document; the shape follows golangci-lint.
type JSONResult struct {
	Issues []result.Issue
}

// PrintJSON writes issues as one JSON object on one line.
func PrintJSON(w io.Writer, issues []result.Issue) error {
	if issues == nil {
		issues = []result.Issue{}
	}

	return json.NewEncoder(w).Encode(JSONResult{Issues: issues})
}
