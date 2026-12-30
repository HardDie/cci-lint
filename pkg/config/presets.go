package config

import (
	"embed"
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// Presets are the names usable in "presets"; each is a file in presets/ (see ADR 010).
var Presets = []string{"cert-c", "cert-c-recommendations", "google", "idtech", "linux-kernel", "misra-c-2012"}

//go:embed presets/*.yml
var presetFiles embed.FS

// addedLists are the lists that a config adds to instead of replacing the one of its presets.
var addedLists = []string{
	"linters.enable", "linters.disable", "linters.exclusions.paths", "linters.exclusions.rules",
	"linters.settings.clang-tidy.checks", "linters.settings.compiler-warnings.flags",
	"formatters.enable", "formatters.disable",
}

// expandPresets returns raw on top of the presets it names: a preset wins over the ones before it,
// and the config over all of them. Presets are config files that have no "presets" key.
func expandPresets(raw map[string]any) (map[string]any, error) {
	names := toList(raw["presets"])
	if len(names) == 0 {
		return raw, nil
	}

	res := map[string]any{}

	for _, name := range names {
		preset, err := readPreset(fmt.Sprint(name))
		if err != nil {
			return nil, err
		}

		res = overlay(res, preset)
	}

	return overlay(res, raw), nil
}

func readPreset(name string) (map[string]any, error) {
	if !slices.Contains(Presets, name) {
		return nil, fmt.Errorf("presets: unknown preset %q, want one of %s", name, strings.Join(Presets, ", "))
	}

	data, err := presetFiles.ReadFile("presets/" + name + ".yml")
	if err != nil {
		return nil, err
	}

	res := map[string]any{}
	if err := yaml.Unmarshal(data, &res); err != nil {
		return nil, fmt.Errorf("preset %s: %w", name, err)
	}

	return res, nil
}

// overlay merges two config documents; top wins.
func overlay(base, top map[string]any) map[string]any {
	res := merge(base, top, "")

	// What top turns off is off, also if base turns it on, and the other way round.
	for _, section := range []string{"linters", "formatters"} {
		merged, _ := res[section].(map[string]any)
		own, _ := top[section].(map[string]any)

		for key, opposite := range map[string]string{"enable": "disable", "disable": "enable"} {
			if merged[key] == nil || own[opposite] == nil {
				continue
			}

			var (
				mine  = toList(own[key])
				other = toList(own[opposite])
			)

			merged[key] = slices.DeleteFunc(toList(merged[key]), func(v any) bool {
				return slices.Contains(other, v) && !slices.Contains(mine, v)
			})
		}
	}

	return res
}

// layoutPath has the settings of the layout formatter.
const layoutPath = "formatters.settings.layout"

// merge changes neither of its arguments.
func merge(base, top map[string]any, path string) map[string]any {
	res := map[string]any{}
	for k, v := range base {
		res[k] = v
	}

	for k, v := range top {
		var (
			p              = path + k
			topMap, isMap  = v.(map[string]any)
			baseMap, isToo = res[k].(map[string]any)
		)

		switch {
		case slices.Contains(addedLists, p):
			res[k] = slices.Concat(toList(res[k]), toList(v))
		case isMap && p == layoutPath && topMap["base"] != nil: // another base is another style, not a mix of two
			res[k] = merge(nil, topMap, p+".")
		case isMap && isToo:
			res[k] = merge(baseMap, topMap, p+".")
		case isMap: // copied, because overlay changes sections
			res[k] = merge(nil, topMap, p+".")
		default:
			res[k] = v
		}
	}

	return res
}

// toList returns a new list; TOML has another type for lists of tables.
func toList(v any) []any {
	switch v := v.(type) {
	case []any:
		return slices.Clone(v)
	case []map[string]any:
		res := make([]any, len(v))
		for i := range v {
			res[i] = v[i]
		}

		return res
	default:
		return nil
	}
}
