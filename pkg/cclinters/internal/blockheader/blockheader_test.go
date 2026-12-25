package blockheader

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParse(t *testing.T) {
	tests := []struct {
		comment string
		want    []string
		ok      bool
	}{
		{"/*\n====\nA\n\n  Text\n======\n*/", []string{"A", "Text"}, true},
		{"/*\r\n====\r\n\tA \r\n====\r\n*/", []string{"A"}, true},
		{"/* ====\n * A\n * ==== */", []string{"A"}, true},
		{"/*\n====\n====\n*/", []string{}, true},
		{"/*\n===\nA\n===\n*/", nil, false},
		{"/*\n====\nA\n*/", nil, false},
		{"/*\nA\n====\n*/", nil, false},
		{"/*\n====\n*/", nil, false},
		{"/*\n----\nA\n----\n*/", nil, false},
		{"/* A */", nil, false},
		{"/**/", nil, false},
	}

	for _, tt := range tests {
		lines, ok := parse(tt.comment)
		assert.Equal(t, tt.ok, ok, tt.comment)
		assert.Equal(t, tt.want, lines, tt.comment)
	}
}
