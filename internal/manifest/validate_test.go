package manifest

import (
	"os"
	"testing"
)

func loadSchema(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("../../schema/lmlm.package.v1.schema.json")
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	return data
}

func TestValidateYAML(t *testing.T) {
	schema := loadSchema(t)
	valid := []byte(`schema: lmlm.package/v1
package:
  id: qubuhub.neural-engine
  name: NeuralEngine
  version: 1.0.0
  description: Multimodal neural inference engine
  license: Apache-2.0
kind: runtime
compatibility:
  lmlm_runtime: ">=1.0.0 <2.0.0"
  architectures: [x86_64, aarch64]
dependencies: []
components:
  models: []
  tokenizers: []
  datasets: []
  adapters: []
  tools: []
capabilities:
  requested: []
execution:
  sandbox: required
  network: denied
integrity:
  algorithm: sha256
  artifacts: []
`)

	if err := ValidateYAML(valid, schema); err != nil {
		t.Fatalf("expected valid manifest, got: %v", err)
	}
}

func TestValidateRepositoryManifest(t *testing.T) {
	manifestYAML, err := os.ReadFile("../../manifest.yaml")
	if err != nil {
		t.Fatalf("read repository manifest: %v", err)
	}
	if err := ValidateYAML(manifestYAML, loadSchema(t)); err != nil {
		t.Fatalf("repository manifest must satisfy the canonical schema: %v", err)
	}
}

func TestValidateYAMLRejectsInvalidManifests(t *testing.T) {
	schema := loadSchema(t)
	tests := []struct {
		name string
		yaml string
	}{
		{
			name: "wrong schema version",
			yaml: `schema: lmlm.package/v2
package: {id: qubuhub.engine, name: Engine, version: 1.0.0}
kind: runtime
compatibility: {lmlm_runtime: ">=1.0.0"}
dependencies: []
capabilities: {requested: []}
execution: {sandbox: required, network: denied}
integrity: {algorithm: sha256, artifacts: []}
`,
		},
		{
			name: "unqualified package identity",
			yaml: `schema: lmlm.package/v1
package: {id: engine, name: Engine, version: 1.0.0}
kind: runtime
compatibility: {lmlm_runtime: ">=1.0.0"}
dependencies: []
capabilities: {requested: []}
execution: {sandbox: required, network: denied}
integrity: {algorithm: sha256, artifacts: []}
`,
		},
		{
			name: "invalid semantic version",
			yaml: `schema: lmlm.package/v1
package: {id: qubuhub.engine, name: Engine, version: latest}
kind: runtime
compatibility: {lmlm_runtime: ">=1.0.0"}
dependencies: []
capabilities: {requested: []}
execution: {sandbox: required, network: denied}
integrity: {algorithm: sha256, artifacts: []}
`,
		},
		{
			name: "unknown root field",
			yaml: `schema: lmlm.package/v1
package: {id: qubuhub.engine, name: Engine, version: 1.0.0}
kind: runtime
compatibility: {lmlm_runtime: ">=1.0.0"}
dependencies: []
capabilities: {requested: []}
execution: {sandbox: required, network: denied}
integrity: {algorithm: sha256, artifacts: []}
execute: true
`,
		},
		{
			name: "invalid artifact digest",
			yaml: `schema: lmlm.package/v1
package: {id: qubuhub.engine, name: Engine, version: 1.0.0}
kind: runtime
compatibility: {lmlm_runtime: ">=1.0.0"}
dependencies: []
capabilities: {requested: []}
execution: {sandbox: required, network: denied}
integrity:
  algorithm: sha256
  artifacts:
    - path: engine.bin
      sha256: not-a-sha256
`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateYAML([]byte(tt.yaml), schema); err == nil {
				t.Fatal("expected manifest validation to fail")
			}
		})
	}
}

func TestValidateYAMLRejectsMalformedYAML(t *testing.T) {
	err := ValidateYAML([]byte("schema: [unterminated"), loadSchema(t))
	if err == nil {
		t.Fatal("expected YAML parsing error")
	}
}

func TestValidateYAMLRejectsMultipleDocuments(t *testing.T) {
	manifest := []byte(`schema: lmlm.package/v1
---
schema: lmlm.package/v1
`)
	if err := ValidateYAML(manifest, loadSchema(t)); err == nil {
		t.Fatal("expected multiple YAML documents to be rejected")
	}
}
