package manifest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

const schemaURI = "urn:lmlm:schema:lmlm.package:v1"

// ValidateYAML validates exactly one YAML manifest against the supplied LPS v1 JSON Schema.
// It performs structural validation only; it does not resolve dependencies, acquire artifacts,
// verify artifact bytes, authenticate publishers, or grant requested capabilities.
func ValidateYAML(manifestYAML, schemaJSON []byte) error {
	var document any
	decoder := yaml.NewDecoder(bytes.NewReader(manifestYAML))
	if err := decoder.Decode(&document); err != nil {
		return fmt.Errorf("parse manifest YAML: %w", err)
	}

	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return fmt.Errorf("manifest must contain exactly one YAML document")
		}
		return fmt.Errorf("parse trailing YAML content: %w", err)
	}

	instanceJSON, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf("convert manifest to JSON data model: %w", err)
	}
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(instanceJSON))
	if err != nil {
		return fmt.Errorf("decode manifest JSON data model: %w", err)
	}

	schemaDocument, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaJSON))
	if err != nil {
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
