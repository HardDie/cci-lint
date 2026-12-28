package clangtidy

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"

	"gopkg.in/yaml.v3"
)

const (
	optionsKey   = "CheckOptions"
	inheritName  = "InheritParentConfig"
	optionsFile  = "clang-tidy.yml"
	settingsPath = "linters.settings.clang-tidy.config-file"
)

// writeOptions writes a config file with the options of all checks and returns its path.
//
// clang-tidy has no flag for options, and --config-file replaces the search for .clang-tidy.
// But if the given file says InheritParentConfig, clang-tidy searches as usual and puts the file
// on top: nothing of the .clang-tidy files is lost, and our options win. It does so for each main
// file, and for each header where a check asks for the options of one (readability-identifier-naming).
// So one file is enough for all processes. The output of --dump-config would not do: it has only
// the options of enabled checks, and headers would get the config of the main file.
//
// A configured file can't be inherited from, so our options are written into a copy of it.
func (l *Linter) writeOptions(configFile string) (path string, remove func(), err error) {
	root := &yaml.Node{Kind: yaml.MappingNode}

	if !l.raw {
		// Nothing to inherit: named linters do not read .clang-tidy files.
	} else if configFile == "" {
		setKey(root, inheritName, &yaml.Node{Kind: yaml.ScalarNode, Value: "true"})
	} else if root, err = readConfig(configFile); err != nil {
		return "", nil, fmt.Errorf("%s: %s: %w", settingsPath, configFile, err)
	}

	if err := addOptions(root, l.options()); err != nil {
		return "", nil, fmt.Errorf("%s: %s: %w", settingsPath, configFile, err)
	}

	data, err := yaml.Marshal(root)
	if err != nil {
		return "", nil, err
	}

	dir, err := os.MkdirTemp("", "cci-lint-tidy-")
	if err != nil {
		return "", nil, err
	}

	remove = func() { _ = os.RemoveAll(dir) }
	path = filepath.Join(dir, optionsFile)

	if err := os.WriteFile(path, data, 0o600); err != nil {
		remove()
		return "", nil, err
	}

	return path, remove, nil
}

// readConfig returns the top mapping of a config file. Scalars stay as they are written.
func readConfig(path string) (*yaml.Node, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}

	if len(doc.Content) == 0 { // empty, or only comments
		return &yaml.Node{Kind: yaml.MappingNode}, nil
	}

	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, errors.New("not a mapping")
	}

	dropComments(root)

	return root, nil
}

// dropComments is there because the encoder may put a comment where it breaks a flow list.
func dropComments(n *yaml.Node) {
	n.HeadComment, n.LineComment, n.FootComment = "", "", ""
	for _, c := range n.Content {
		dropComments(c)
	}
}

// addOptions sets options in the config root, replacing those with the same key.
func addOptions(root *yaml.Node, options map[string]any) error {
	keys := sortedKeys(options)

	list := getKey(root, optionsKey)
	if list == nil || list.Kind == yaml.ScalarNode && list.Tag == "!!null" {
		list = &yaml.Node{Kind: yaml.MappingNode}
		setKey(root, optionsKey, list)
	}

	switch list.Kind {
	case yaml.MappingNode:
		for _, key := range keys {
			setKey(list, key, quoted(optionValue(options[key])))
		}
	case yaml.SequenceNode: // the old form, "- {key: x, value: y}"; the last one of a key wins
		for _, key := range keys {
			entry := &yaml.Node{Kind: yaml.MappingNode}
			setKey(entry, "key", quoted(key))
			setKey(entry, "value", quoted(optionValue(options[key])))
			list.Content = append(list.Content, entry)
		}
	default:
		return fmt.Errorf("%s is neither a mapping nor a list", optionsKey)
	}

	return nil
}

func sortedKeys(options map[string]any) []string { return slices.Sorted(maps.Keys(options)) }

// optionValue returns the text for clang-tidy, which reads all values as strings.
func optionValue(v any) string {
	if f, ok := v.(float64); ok { // any number of a JSON config; no "1e+06" for integer options
		return strconv.FormatFloat(f, 'f', -1, 64)
	}

	return fmt.Sprint(v)
}

func quoted(s string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Style: yaml.SingleQuotedStyle, Value: s}
}

func getKey(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}

	return nil
}

func setKey(m *yaml.Node, key string, value *yaml.Node) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1] = value
			return
		}
	}

	m.Content = append(m.Content, quoted(key), value)
}

// nameConfig puts the name of the configured file into messages about our copy of it. The copy
// has other line numbers, so they are dropped.
func nameConfig(stderr []byte, copied, configFile string) []byte {
	if copied == configFile || configFile == "" {
		return stderr
	}

	position := regexp.MustCompile(regexp.QuoteMeta(copied) + `(:\d+:\d+)?`)

	return position.ReplaceAllLiteral(stderr, []byte(configFile))
}
