# Agent Instructions

<Overview>
Trust is a small Go library that builds an in-memory X.509 CA certificate pool for use in scratch containers.
It combines a bundled Mozilla CA certificate bundle with PEM files supplied by callers.
</Overview>

<TechStack>
- Go: latest (the repository requires Go 1.26 in `go.mod`, while CI tracks the latest stable Go release)
- Standard library `crypto/x509`, `crypto/tls`, and `net/http`
- Test dependencies: Goblin and Gomega
- Vendored dependencies managed through `go mod vendor`
- GitHub Actions and Forge for automation
- SemVer releases apply; the module remains pre-1.0 and unstable
- The library package has no CLI entry point
</TechStack>

<BuildValidate>
```sh
go fmt ./...
```

```sh
go vet ./...
```

```sh
go build ./...
```

```sh
go test ./...
```
</BuildValidate>

<RepositoryLayout>
| Path | Purpose |
| --- | --- |
| `trust.go` | Public `Pool` API and CA pool construction |
| `globalchain.go` | Generated, embedded Mozilla CA certificate bundle |
| `trust_test.go` | Package-level unit test for certificate loading |
| `trust_example_test.go` | External-package usage example |
| `testCA.pem` | Test certificate fixture added to the pool |
| `testCA.key` | Test certificate private key |
| `forge.yaml` | Forge build, test, certificate, lint, and root-CA tasks |
| `.github/workflows/build.yml` | CI linting and unit-test workflow |
| `go.mod` / `go.sum` | Module and dependency declarations |
| `vendor/` | Generated third-party source used for vendoring |
</RepositoryLayout>

<ArchitectureNotes>
`Pool` owns an `*x509.CertPool` and an ordered list of PEM file paths.
`CACerts` initializes the pool when needed, appends the embedded Mozilla bundle, then appends each configured file.
The package has no runtime configuration, database, network client, or service boundary of its own.
Tests run locally against the checked-in test certificate fixtures; no database or live external service is involved.
`New` creates an empty pool, while `AddCAFile` queues additional PEM files until `CACerts` is called.
File reads and PEM append failures stop pool construction and return a contextual error.
The bundled CA data is public certificate material, not runtime application state.
Repeated `CACerts` calls operate on the existing pool instance and may append the same data again.
</ArchitectureNotes>

<KeyConventions>
- Preserve backward-compatible behavior and signatures in the public `Pool` API.
- Wrap errors with operation context and retain the wrapped cause; preserve lowercase error text.
- Keep certificate parsing and file I/O in `trust.go`; update `globalchain.go` only through the repository's CA bundle workflow.
- Add tests for behavior changes, using the checked-in certificate for custom PEM-file behavior.
- Never hand-edit `vendor/`; change dependencies through `go.mod` and regenerate with `go mod vendor`.
- Run validation in this order: `go fmt`, `go vet`, `go build`, then `go test`.
- CI and Forge both test with `go test ./...`; use the standard test runner for local validation.
- Keep exported API comments accurate and `trust_example_test.go` usable as an external-package example.
</KeyConventions>

<KnownLandmines>
- `globalchain.go` is large and generated; avoid manual edits.
- `testCA.key` and `testCA.pem` are test fixtures, not runtime secrets or production credentials.
- `go.mod` requires Go 1.26 or newer.
- Refresh `globalchain.go` only as an intentional root-CA bundle update.
- Do not replace the test key or certificate fixture without updating affected tests.
</KnownLandmines>
