//go:build e2e

package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The install script of the agent skill: it installs once, and again only for another version.
func TestSkillInstallScript(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake program is a shell script")
	}

	url := releaseServer(t, realSum)
	bin := filepath.Join(t.TempDir(), "to here")

	installer, err := filepath.Abs("../install.sh")
	require.NoError(t, err)

	run := func(args ...string) (string, error) {
		cmd := exec.Command("sh", append([]string{"../skills/cci-lint/scripts/install.sh"}, args...)...)
		cmd.Env = append(os.Environ(),
			"PATH=/usr/bin:/bin:/usr/sbin:/sbin", // without a cci-lint of the developer
			"CCI_LINT_BIN_DIR="+bin, "CCI_LINT_INSTALLER="+installer, "CCI_LINT_RELEASES_URL="+url)
		out, err := cmd.CombinedOutput()

		return strings.TrimSpace(string(out)), err
	}

	program := filepath.Join(bin, "cci-lint")

	out, err := run()
	require.NoError(t, err, out)
	assert.Contains(t, out, "Downloading cci-lint v1.2.3")
	assert.Contains(t, out, "put "+bin+" first in PATH")
	assert.True(t, strings.HasSuffix(out, "\n"+program), out)

	for _, args := range [][]string{nil, {"v1.2.3"}, {"1.2.3"}} {
		out, err = run(args...)
		require.NoError(t, err, out)
		assert.Equal(t, "cci-lint is installed already\n"+program, out)
	}

	// Another version is not taken for the wanted one.
	out, err = run("v9.9.9")
	require.Error(t, err)
	assert.Contains(t, out, "can't download "+url+"/download/v9.9.9/")
}
