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

// upgradeEnv is a project with a copy of the skill, and all that upgrade.sh needs.
type upgradeEnv struct {
	root, skill, bin, fakes, archive string
	env                              []string
}

func newUpgradeEnv(t *testing.T) *upgradeEnv {
	t.Helper()

	if runtime.GOOS == "windows" {
		t.Skip("the fake programs are shell scripts")
	}

	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	installer, err := filepath.Abs("../install.sh")
	require.NoError(t, err)

	e := &upgradeEnv{
		root: filepath.Join(dir, "my project"), bin: filepath.Join(dir, "bin"),
		fakes: filepath.Join(dir, "fakes"), archive: filepath.Join(dir, "main.tar.gz"),
	}
	e.skill = filepath.Join(e.root, ".agents/skills/cci-lint")

	// What GitHub serves for the main branch: this skill with one more line.
	repo := filepath.Join(dir, "cci-lint-main")
	fresh := filepath.Join(repo, "skills/cci-lint")
	require.NoError(t, os.CopyFS(fresh, os.DirFS("../skills/cci-lint")))
	require.NoError(t, os.CopyFS(e.skill, os.DirFS("../skills/cci-lint")))
	appendTo(t, filepath.Join(fresh, "SKILL.md"), "new line\n")

	out, err := exec.Command("tar", "-czf", e.archive, "-C", dir, "cci-lint-main").CombinedOutput()
	require.NoError(t, err, string(out))

	e.env = append(os.Environ(),
		"PATH="+e.fakes+":"+e.bin+":/usr/bin:/bin:/usr/sbin:/sbin",
		"HOME="+dir, "XDG_STATE_HOME=", "TMPDIR="+dir, "CCI_LINT_BIN_DIR=",
		"CCI_LINT_SKILL_ARCHIVE="+e.archive, "CCI_LINT_INSTALLER="+installer,
		"CCI_LINT_RELEASES_URL="+releaseServer(t, realSum))

	return e
}

func appendTo(t *testing.T, path, text string) {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, append(data, text...), 0o600))
}

// program writes a shell script that prints its name and arguments.
func program(t *testing.T, path, body string) {
	t.Helper()

	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755))
}

func (e *upgradeEnv) run(args ...string) (string, error) {
	cmd := exec.Command("sh", append([]string{filepath.Join(e.skill, "scripts/upgrade.sh")}, args...)...)
	cmd.Dir, cmd.Env = e.root, e.env
	out, err := cmd.CombinedOutput()

	return string(out), err
}

func (e *upgradeEnv) page(t *testing.T) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(e.skill, "SKILL.md"))
	require.NoError(t, err)

	return string(data)
}

func TestSkillUpgradeAll(t *testing.T) {
	e := newUpgradeEnv(t)
	installed := filepath.Join(e.bin, "cci-lint")
	program(t, installed, "echo cci-lint has version v1.0.0 built with fake")
	appendTo(t, filepath.Join(e.skill, "SKILL.md"), "edit of the user\n")
	require.NoError(t, os.WriteFile(filepath.Join(e.skill, "references/gone.md"), nil, 0o600))

	out, err := e.run()
	require.NoError(t, err, out)

	// The skill: replaced, and the old copy is kept.
	assert.True(t, strings.HasSuffix(e.page(t), "new line\n"))
	assert.NoFileExists(t, filepath.Join(e.skill, "references/gone.md"))

	_, rest, ok := strings.Cut(out, "The old copy is in ")
	require.True(t, ok, out)
	old, _, _ := strings.Cut(rest, "\n")
	data, err := os.ReadFile(filepath.Join(old, "SKILL.md"))
	require.NoError(t, err)
	assert.Contains(t, string(data), "edit of the user")

	// The program: replaced where it was.
	assert.Contains(t, out, "Installed now: cci-lint has version v1.0.0")
	assert.Contains(t, out, "Downloading cci-lint v1.2.3")
	data, err = os.ReadFile(installed)
	require.NoError(t, err)
	assert.Contains(t, string(data), "v1.2.3")

	out, err = e.run("skill")
	require.NoError(t, err, out)
	assert.Contains(t, out, "The skill is up to date")
}

func TestSkillUpgradeToolsRunsDoctor(t *testing.T) {
	e := newUpgradeEnv(t)

	// A program of Homebrew: brew upgrades it, the installer does not run.
	cellar := filepath.Join(e.fakes, "Cellar/cci-lint/1.0.0/bin/cci-lint")
	program(t, cellar, `echo "cci-lint $*"`)
	program(t, filepath.Join(e.fakes, "brew"), `echo "fake brew $*"`)
	require.NoError(t, os.MkdirAll(e.bin, 0o755))
	require.NoError(t, os.Symlink(cellar, filepath.Join(e.bin, "cci-lint")))

	out, err := e.run("tools")
	require.NoError(t, err, out)
	assert.Contains(t, out, "fake brew upgrade HardDie/cci-lint/cci-lint")
	assert.Contains(t, out, "cci-lint doctor --install")
	assert.NotContains(t, out, "Downloading")
	assert.NotContains(t, e.page(t), "new line")
}

func TestSkillUpgradeKeepsForeignLink(t *testing.T) {
	e := newUpgradeEnv(t)
	other := filepath.Join(e.fakes, "store/cci-lint")
	program(t, other, "echo other")
	require.NoError(t, os.MkdirAll(e.bin, 0o755))
	require.NoError(t, os.Symlink(other, filepath.Join(e.bin, "cci-lint")))

	out, err := e.run("tools")
	require.Error(t, err)
	assert.Contains(t, out, "is a link to "+other)
}

func TestSkillUpgradeKeepsCustomBuild(t *testing.T) {
	e := newUpgradeEnv(t)
	program(t, filepath.Join(e.bin, "cci-lint"), "echo cci-lint has version v1.0.0-custom-cci built with fake")

	out, err := e.run("tools")
	require.Error(t, err)
	assert.Contains(t, out, "has plugins")
	assert.NotContains(t, out, "Downloading")
}

func TestSkillUpgradeWithManager(t *testing.T) {
	e := newUpgradeEnv(t)
	lock := filepath.Join(e.root, "skills-lock.json")
	require.NoError(t, os.WriteFile(lock, []byte(`{"skills": {"cci-lint": {}}}`), 0o600))

	// No Node.js: the command is named, the skill stays, and the tools are upgraded anyway.
	out, err := e.run()
	require.Error(t, err)
	assert.Contains(t, out, "npx is not on PATH; run this where it is: npx --yes skills update cci-lint --project --yes")
	assert.Contains(t, out, "Downloading cci-lint v1.2.3")
	assert.NotContains(t, e.page(t), "new line")

	program(t, filepath.Join(e.fakes, "npx"), `echo "fake npx $* in $PWD"`)

	out, err = e.run("skill")
	require.NoError(t, err, out)
	assert.Contains(t, out, "fake npx --yes skills update cci-lint --project --yes in "+e.root)
	assert.NotContains(t, e.page(t), "new line")
}

func TestSkillUpgradeRefusesCheckout(t *testing.T) {
	e := newUpgradeEnv(t)
	e.skill = "../skills/cci-lint"
	e.root = ""

	out, err := e.run("skill")
	require.Error(t, err)
	assert.Contains(t, out, "use git pull there")
}
