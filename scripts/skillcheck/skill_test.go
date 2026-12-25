// Package skillcheck tests the agent skill in skills/cci-lint (ADR 017).
package skillcheck

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/HardDie/cci-lint/pkg/config"
)

const (
	repoRoot = "../.."
	skillDir = repoRoot + "/skills/cci-lint"
)

var (
	link      = regexp.MustCompile(`\]\(([^)#:]+)\)`)
	yamlBlock = regexp.MustCompile("(?ms)^ *```yaml\n(.*?)^ *```$")
)

// pages returns the markdown files of the skill by path.
func pages(t *testing.T) map[string]string {
	t.Helper()

	files, err := filepath.Glob(skillDir + "/references/*.md")
	require.NoError(t, err)
	require.NotEmpty(t, files)

	res := map[string]string{}

	for _, f := range append(files, skillDir+"/SKILL.md") {
		data, err := os.ReadFile(f)
		require.NoError(t, err)

		res[f] = string(data)
	}

	return res
}

// The limits are those of https://agentskills.io/specification.
func TestFrontmatter(t *testing.T) {
	parts := strings.SplitN(pages(t)[skillDir+"/SKILL.md"], "---\n", 3)
	require.Len(t, parts, 3)
	assert.Empty(t, parts[0])

	var meta struct {
		Name          string
		Description   string
		License       string
		Compatibility string
	}

	// Strict: other agents may refuse keys that are not in the specification.
	dec := yaml.NewDecoder(strings.NewReader(parts[1]))
	dec.KnownFields(true)
	require.NoError(t, dec.Decode(&meta))

	assert.Equal(t, filepath.Base(skillDir), meta.Name)
	assert.NotEmpty(t, meta.Description)
	assert.LessOrEqual(t, len(meta.Description), 1024)
	assert.LessOrEqual(t, len(meta.Compatibility), 500)
}

func TestLinks(t *testing.T) {
	for page, text := range pages(t) {
		for _, m := range link.FindAllStringSubmatch(text, -1) {
			assert.FileExists(t, filepath.Join(filepath.Dir(page), m[1]), page)
		}
	}
}

// Each example of .cci-lint.yml must fit the schema.
func TestConfigExamples(t *testing.T) {
	found := 0

	for page, text := range pages(t) {
		for _, m := range yamlBlock.FindAllStringSubmatch(text, -1) {
			if !strings.Contains(m[1], `version: "1"`) {
				continue // a workflow or a hook
			}

			found++

			path := filepath.Join(t.TempDir(), ".cci-lint.yml")
			require.NoError(t, os.WriteFile(path, []byte(m[1]), 0o600))
			assert.NoError(t, config.LoadFile(path, config.NewDefault()), "%s:\n%s", page, m[1])
		}
	}

	assert.Greater(t, found, 5)
}

func TestMarketplace(t *testing.T) {
	data, err := os.ReadFile(repoRoot + "/.claude-plugin/marketplace.json")
	require.NoError(t, err)

	var m struct {
		Plugins []struct {
			Source string
			Skills []string
		}
	}

	require.NoError(t, json.Unmarshal(data, &m))
	require.Len(t, m.Plugins, 1)
	require.Len(t, m.Plugins[0].Skills, 1)
	assert.Equal(t, filepath.Clean(skillDir), filepath.Join(repoRoot, m.Plugins[0].Source, m.Plugins[0].Skills[0]))
}
