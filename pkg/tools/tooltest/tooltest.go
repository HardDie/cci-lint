// Package tooltest gives integration tests the real pinned tools.
package tooltest

import (
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/tools"
)

// Program returns a managed tool from the cache of the user, installing it if it is missing.
func Program(t *testing.T, name string) tools.Program {
	t.Helper()

	manifest, err := tools.LoadManifest()
	require.NoError(t, err)

	store, err := tools.OpenStore(logutils.NewStderrLog(io.Discard, false))
	require.NoError(t, err)

	wd, err := os.Getwd()
	require.NoError(t, err)

	p := tools.NewResolver(manifest, store, config.NewDefault(), wd).Install(t.Context(), name)
	require.NoError(t, p.Err)

	return p
}
