# LMLM Package

The package specification and package-management foundation for the LMLM ecosystem.

## Specification

- [LPS-001 — Foundational Architecture](docs/Lps.asc)
- [LPS-002 — Manifest JSON Schema and Validation Rules](docs/LPS-002.md)
- Canonical manifest: `lmlm.package.yaml`
- Schema identifier: `lmlm.package/v1`
- JSON Schema: [schema/lmlm.package.v1.schema.json](schema/lmlm.package.v1.schema.json)

## Validate a manifest

Requires Go 1.23 or later.

```sh
go test ./...
go run ./cmd/lmlm-pkg-validate ./path/to/lmlm.package.yaml
```

To use a schema file at another location:

```sh
go run ./cmd/lmlm-pkg-validate -schema ./schema/lmlm.package.v1.schema.json ./path/to/lmlm.package.yaml
```

Validation checks manifest structure and declared field constraints. It does not resolve dependencies, download artifacts, verify artifact bytes or publisher signatures, grant capabilities, or execute package contents.

## Project status

The specification and initial structural validator are drafts. Dependency resolution, lockfiles, artifact acquisition, cryptographic provenance, transactional installation, and runtime integration are not implemented yet.
