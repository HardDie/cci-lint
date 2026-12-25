package overloads

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
)

func TestFiles(t *testing.T) {
	issues := analysistest.Run(t, "testdata", New())

	require.NotEmpty(t, issues)
	assert.Equal(t, Name, issues[0].FromLinter)
}

func TestTogether(t *testing.T) {
	tests := []struct {
		a, b facts
		want bool
	}{
		{nil, nil, true},
		{facts{"A": true}, nil, true},
		{nil, facts{"A": true}, true},
		{facts{"A": true}, facts{"A": true, "B": true}, true},
		{facts{"A": true}, facts{"!A": true}, false},
		{facts{"A": true}, facts{"B": true}, false},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.want, tt.a.together(tt.b), "%v %v", tt.a, tt.b)
	}
}
