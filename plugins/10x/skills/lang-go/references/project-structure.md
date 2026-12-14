# Project Structure and Module Management

## Standard Directory Layout

Slots, created only as needed:

```text
cmd/<binary>/main.go       binary entry points
internal/app/             composition root
internal/<domain>/        business logic and persistence files
internal/api/             HTTP adapter, if independently useful
internal/testutil/        shared fixtures, goldens, fakes
pkg/                      intentionally public library API only
api/openapi.yaml, proto/  contracts (proto under api/)
configs/                  config templates
deployments/              Docker, Kubernetes, Terraform
scripts/                  build, migration, maintenance
test/                     integration data/helpers
docs/                     architecture and ADRs
go.mod, go.sum, Makefile, README.md
```

## The Layout Is a Ceiling, Not a Default

Start with one package per domain; split files by imports: `customer.go` (stdlib logic), `customer_store.go` (SQL/GORM), `customer_email.go` (SMTP). Functions express generalization, files separation, packages independence. Add `api/`, `service/`, `repository/` only when importing each buys an independently useful capability. Collapse forwarding-only layers. `pkg/models` only for genuinely public vocabulary; [type ownership](../SKILL.md#agent-behavior) still applies.

## internal/: Enforced Visibility Boundary

Non-public code goes under `internal/`; Go restricts imports to the tree rooted at its parent.

## Composition Root (internal/app)

Build config, logger, DB and domain services once into `App`/`Store` in `internal/app` and pass it down: no dependency globals, no `init()` wiring, no command building its own DB/logger. All CLI, HTTP, MCP and gRPC entry points translate transport into calls on one business layer (`internal/<domain>`).

Keep executable logic testable in `run(ctx context.Context, args []string, out io.Writer) error` (parse, construct, execute) unless main trivially delegates to Cobra `Execute()` or `app.Run()`:

```go
func main() {
    if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}
```
## go.mod Basics

For module/compiler version edits, load [pinned versions](../../_shared/references/versions.md). `go` is the consumer compatibility floor, raised deliberately; `toolchain` is the build/test compiler, tracking security patches. Document a gap that would otherwise confuse. `replace module => ../local-copy` for local dev; `retract vX.Y.Z` with a reason for a bad release.

## Module Commands

`go mod init <module>`, `go mod download` caches, `go mod verify` checks downloads, `go mod vendor` for offline builds, `go get pkg@version` pins, `go get -u ./...` updates minor/patch, `go mod why pkg` explains inclusion. Import-change tidy is in the [completion gate](../SKILL.md#definition-of-done).

## Monorepo with go.work

For interdependent repo modules: `go work init ./services/api ./services/worker`, `go work use ./shared/models`, then `go work sync`. `go.work` lists them in `use (...)`; its Go version comes from the shared version policy, not a stale template.

## Build Tags

`//go:build` goes before `package`, then a blank line: `linux && amd64`, `linux || darwin`, `!windows`, `integration`. Run integration tests with `go test -tags=integration ./...`; variant gates:  [testing](testing.md#build-tag-matrix).

## Makefile

For Go targets, load [makefile](../../makefile/SKILL.md) and its [Go template](../../makefile/references/makefile-go.md). It owns build/test/lint/fmt/clean/run/help, generation, cross-compilation, Docker targets and numeric coverage mechanics; do not duplicate it here. Target the correct `cmd/<binary>`, GOOS/GOARCH for required variants.

## Dockerfile Multi-Stage Build

For Go containers, load [docker](../../docker/SKILL.md) and its [Go API Dockerfile](../../docker/references/go-api-dockerfile.md). Use the correct command path, cache go.mod/go.sum downloads before copying source, match CGO/driver needs. The template owns stages, runtime image, certificates/timezone data, ports and startup.

## Version Injection via ldflags

For build metadata, load [Go version template](../../makefile/references/version-go.md) and [Go build targets](../../makefile/references/makefile-go.md). Keep `-X` paths matching the actual package; expose version, commit, build time and runtime Go version through the canonical API, not a second variable/template contract.

## go generate and Tool Dependencies

Pin generators (e.g. mockery, stringer, swag) in go.mod via build-excluded `tools.go` blank imports:

```go
//go:build tools

package tools

import _ "github.com/vektra/mockery/v2"
```

Put `//go:generate mockery --name=UserRepository --output=./mocks` beside the generated concern; run `go generate ./...`.

## Configuration Management

Env vars plus typed config structs, or functional options; never hardcode config. Check required values with `os.LookupEnv`, failing fast. Config groups server host/port/read/write timeouts and database URL/open/idle connection limits. Parse typed values explicitly; default only optional settings.

## Quick Reference

Gate: each new package justifies independent caller value; one composition root, one business layer; canonical build/config references loaded for changed surfaces.
