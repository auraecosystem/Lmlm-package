package manifest

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

const schemaURI = "https://lmlm.dev/schemas/lmlm.package.v1.schema.json"

// ValidateYAML validates a YAML manifest against the supplied LPS v1 JSON Schema.
// It does not resolve dependencies, download artifacts, or grant requested capabilities.
func ValidateYAML(manifestYAML, schemaJSON []byte) error {
	var document any
	decoder := yaml.NewDecoder(bytes.NewReader(manifestYAML))
	decoder.KnownFields(false)
	if err := decoder.Decode(&document); err != nil {
		return fmt.Errorf("parse manifest YAML: %w", err)
	}

	instanceJSON, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf("convert manifest to JSON data model: %w", err)
	}
	var instance any
	if err := json.Unmarshal(instanceJSON, &instance); err != nil {
		return fmt.Errorf("decode manifest data model: %w", err)
	}

	var schemaDocument any
	if err := json.Unmarshal(schemaJSON, &schemaDocument); err != nil {
		return fmt.Errorf("parse LPS JSON Schema: %w", err)
	}

	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(schemaURI, schemaDocument); err != nil {
		return fmt.Errorf("register LPS JSON Schema: %w", err)
	}
	compiled, err := compiler.Compile(schemaURI)
	if err != nil {
		return fmt.Errorf("compile LPS JSON Schema: %w", err)
	}
	if err := compiled.Validate(instance); err != nil {
		return fmt.Errorf("manifest does not satisfy lmlm.package/v1: %w", err)
	}
	return nil
}
