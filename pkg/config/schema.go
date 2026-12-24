package config

import (
	"bytes"
	"encoding/json"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"

	schemafiles "github.com/HardDie/cci-lint/jsonschema"
)

var (
	schemaOnce sync.Once
	schema     *jsonschema.Schema
	errSchema  error
)

func compiledSchema() (*jsonschema.Schema, error) {
	schemaOnce.Do(func() {
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemafiles.Schema))
		if err != nil {
			errSchema = err
			return
		}

		c := jsonschema.NewCompiler()
		if err := c.AddResource(schemafiles.SchemaURL, doc); err != nil {
			errSchema = err
			return
		}

		schema, errSchema = c.Compile(schemafiles.SchemaURL)
	})

	return schema, errSchema
}

// Validate checks a decoded config document against the embedded JSON Schema.
func Validate(raw map[string]any) error {
	sch, err := compiledSchema()
	if err != nil {
		return err
	}

	// Round-trip through JSON so YAML and TOML values become JSON types.
	data, err := json.Marshal(raw)
	if err != nil {
		return err
	}

	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return err
	}

	return sch.Validate(inst)
}
