// Package jsonschema embeds the JSON Schema of the configuration file.
package jsonschema

import _ "embed"

// SchemaURL is the schema's $id.
const SchemaURL = "https://raw.githubusercontent.com/HardDie/cci-lint/main/jsonschema/cci-lint.jsonschema.json"

// Schema is the raw cci-lint.jsonschema.json.
//
//go:embed cci-lint.jsonschema.json
var Schema []byte
