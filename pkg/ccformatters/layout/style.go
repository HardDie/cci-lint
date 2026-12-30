package layout

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/HardDie/cci-lint/pkg/config"
)

// marker starts the files that StyleFile makes. Such a file never wins over the config.
const marker = "# Made by cci-lint"

// names has the values that clang-format writes in another way than our keys.
var names = map[string]string{
	"llvm": "LLVM", "gnu": "GNU", "webkit": "WebKit",
}

// option is an option of clang-format.
type option struct {
	name  string
	value any
}

// options returns the style: our keys first, then the options that the config names itself.
func options(s *config.LayoutSettings) []option {
	base := s.Base
	if base == "" {
		base = "llvm"
	}

	res := []option{{"BasedOnStyle", name(base)}}

	add := func(name string, value any) { res = append(res, option{name, value}) }

	addInt := func(option string, values ...*int) {
		for _, v := range values {
			if v != nil {
				add(option, *v)
				return
			}
		}
	}

	addBool := func(option string, v *bool) {
		if v != nil {
			add(option, *v)
		}
	}

	addName := func(option, v string) {
		if v != "" {
			add(option, name(v))
		}
	}

	addInt("ColumnLimit", s.MaxLineLength)
	addInt("IndentWidth", s.Indent)
	addInt("ContinuationIndentWidth", s.ContinuationIndent, s.Indent)
	addInt("TabWidth", s.TabColumns())
	addName("UseTab", s.Tabs)
	addName("BreakBeforeBraces", s.Braces)
	addBool("InsertBraces", s.InsertBraces)
	addBool("IndentCaseLabels", s.IndentCase)

	if s.LabelIndent != nil {
		add("IndentGotoLabels", false) // column 0; indentLabels does the rest
	}

	if s.ShortForms != nil {
		res = append(res, shortForms(*s.ShortForms)...)
	}

	addName("QualifierAlignment", s.Qualifiers)

	if s.Pointers != "" {
		add("DerivePointerAlignment", false)
		addName("PointerAlignment", s.Pointers)
	}

	if s.SortIncludes != nil {
		if *s.SortIncludes {
			add("SortIncludes", "CaseSensitive")
		} else {
			add("SortIncludes", "Never")
		}
	}

	if len(s.IncludeGroups) > 0 {
		groups := make([]map[string]any, len(s.IncludeGroups))
		for i, g := range s.IncludeGroups {
			groups[i] = map[string]any{"Regex": g.Match, "Priority": g.Group}
		}

		add("IncludeBlocks", "Regroup")
		add("IncludeCategories", groups)
	}

	addInt("MaxEmptyLinesToKeep", s.MaxEmptyLines)

	for _, key := range slices.Sorted(maps.Keys(s.ClangFormat)) {
		add(key, s.ClangFormat[key])
	}

	return res
}

func shortForms(allowed []string) []option {
	has := func(form string) bool { return slices.Contains(allowed, form) }

	pick := func(on bool, yes, no string) string {
		if on {
			return yes
		}

		return no
	}

	functions := pick(has(config.ShortInlineFunctions), "Inline", "None")
	if has(config.ShortFunctions) {
		functions = "All"
	}

	return []option{
		{"AllowShortFunctionsOnASingleLine", functions},
		{"AllowShortIfStatementsOnASingleLine", pick(has(config.ShortIfs), "WithoutElse", "Never")},
		{"AllowShortLoopsOnASingleLine", has(config.ShortLoops)},
		{"AllowShortBlocksOnASingleLine", pick(has(config.ShortBlocks), "Always", "Never")},
		{"AllowShortEnumsOnASingleLine", has(config.ShortEnums)},
		{"AllowShortCaseLabelsOnASingleLine", has(config.ShortCaseLabels)},
	}
}

// name returns the name that clang-format has for a value of ours: "linux" is Linux there.
func name(value string) string {
	if n, ok := names[value]; ok {
		return n
	}

	return strings.ToUpper(value[:1]) + value[1:]
}

// inline returns the style for --style. JSON is YAML too, and has no doubt about quotes.
func inline(s *config.LayoutSettings) (string, error) {
	var buf bytes.Buffer

	for i, o := range options(s) {
		if i == 0 {
			buf.WriteByte('{')
		} else {
			buf.WriteString(", ")
		}

		value, err := toJSON(o.value)
		if err != nil {
			return "", fmt.Errorf("formatters.settings.layout.clang-format: %s: %w", o.name, err)
		}

		fmt.Fprintf(&buf, "%q: %s", o.name, value)
	}

	buf.WriteByte('}')

	return buf.String(), nil
}

func toJSON(v any) ([]byte, error) {
	var buf bytes.Buffer

	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false) // regexes of headers have "<"

	if err := enc.Encode(v); err != nil {
		return nil, err
	}

	return bytes.TrimSpace(buf.Bytes()), nil
}

// StyleFile returns the settings as a .clang-format, for editors and other programs.
func StyleFile(s *config.LayoutSettings) ([]byte, error) {
	var buf bytes.Buffer

	buf.WriteString(marker + ` from its config. To change it, change the config and run "cci-lint config clang-format".` + "\n")

	if n := s.LabelIndent; n != nil && *n > 0 {
		fmt.Fprintf(&buf, "# Not possible here: label-indent: %d. \"cci-lint fmt\" does it.\n", *n)
	}

	doc := &yaml.Node{Kind: yaml.MappingNode}

	for _, o := range options(s) {
		var key, value yaml.Node

		key.SetString(o.name)

		// Numbers of a JSON config are strings for the YAML encoder.
		data, err := toJSON(o.value)
		if err != nil {
			return nil, fmt.Errorf("formatters.settings.layout.clang-format: %s: %w", o.name, err)
		}

		var plain any
		if err := yaml.Unmarshal(data, &plain); err != nil {
			return nil, err
		}

		if err := value.Encode(plain); err != nil {
			return nil, err
		}

		doc.Content = append(doc.Content, &key, &value)
	}

	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)

	if err := enc.Encode(doc); err != nil {
		return nil, err
	}

	return buf.Bytes(), enc.Close()
}
