<!--
File: docs/014-testing.md
Created: 2026-09-04
Description: Test commands.
-->
# Testing

Run `go mod tidy`, `gofmt`, `go test ./... -coverprofile=coverage.out`,
`go tool cover -func=coverage.out`, and `go build ./cmd/mcmod`. Tests must
cover recursive Git expansion, loader filtering, inherited scope, cycles,
namespaced conflicts, lock reconciliation, recursive trees, and project-local
`.mcmod/config.json` and `.mcmod/cache/` isolation.

## Required CI gates

Run the same checks locally before committing:

```bash
go mod tidy
bash scripts/check-format.sh
golangci-lint run ./...
bash scripts/check-coverage.sh
go build ./cmd/mcmod
```

The coverage script fails if any `internal/` package other than the
helper-only `internal/testutil` package is below 90.0% statement coverage,
or if total statement coverage is below 90.0%. Pull request CI and tagged
release checks run the same formatter, linter, and coverage commands.

The format script uses `golangci-lint fmt --diff ./...` and fails when the
diff is non-empty. The installed v2 CLI does not provide a `fmt --check`
flag.
