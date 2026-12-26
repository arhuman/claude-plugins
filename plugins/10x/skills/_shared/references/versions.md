# Pinned Tool & Action Versions (single source of truth)

This file is the one place the 10x Go/CI/Makefile skills agree on versions.
`lang-go`, `makefile`, and `ci` all point here so a `make tools`
target, a `.golangci.yml`, and a CI workflow never pin three different
golangci-lint versions.

These are a moving target. Treat the values below as the baseline to scaffold
with, and bump them in one edit here rather than per-skill. When bumping, keep
the CI action `version:` field, the Makefile `tools` target, and any committed
config identical.

## Contents

- Go toolchain
- Go quality tools (pin in the Makefile `tools` target AND the CI `lint` job)
- Repository static checks
- GitHub Actions (pin in every workflow)
- How pins move
- Pinned action SHAs

## Go toolchain

| Field | Value | Rule |
|-------|-------|------|
| `go` (go.mod) | project floor, e.g. `1.26.0` | The minimum version a module *consumer* must have. Set to the oldest release you still support; raise deliberately. |
| `toolchain` (go.mod) | latest patch, e.g. `go1.27.5` | The toolchain used to *build/test*. Track the latest patch for stdlib security fixes. May legitimately be newer than the `go` line. |

The `go` and `toolchain` lines differ on purpose: the first is a compatibility
floor for people importing your module, the second is the compiler you build
with. Document the gap in-repo if a reviewer might mistake it for a mistake.

## Go quality tools (pin in the Makefile `tools` target AND the CI `lint` job)

| Tool | Version | Install |
|------|---------|---------|
| golangci-lint | `v2.16.0` | `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0` |
| govulncheck | `v1.11.0` | `go install golang.org/x/vuln/cmd/govulncheck@v1.11.0` |

The golangci-lint version pinned here MUST equal the `version:` field passed to
`golangci/golangci-lint-action` in CI. Config format is golangci-lint schema
`version: "2"`.

## Repository static checks

| Tool | Version | Install |
|------|---------|---------|
| semgrep | `1.190.0` | `pip install`; runs the shared pack from `.semgrep/` |
| zizmor | `1.33.1` | `pip install`; `--offline --min-severity medium` |
| spproof | `v0.2.0` | `make tools` in this repo: the release's `install.sh` with `VERSION` pinned, checksum-verified |

The Makefile's `SPPROOF_VERSION` must equal this pin; `make policy` refuses to
run when they differ, so the two cannot drift apart silently.

## GitHub Actions (pin in every workflow)

| Action | Version | Notes |
|--------|---------|-------|
| `actions/checkout` | `v7` | `fetch-depth: 0` in release workflows (needs tags/history for changelogs). |
| `actions/setup-go` | `v7` | Prefer `go-version-file: go.mod`; use `check-latest: true` with a matrix. Handles module + build caching. v7.0.0 is an ESM/dependency migration: no input or behavior change from v6. |
| `golangci/golangci-lint-action` | `v10` | Set `version: v2.16.0` to match the pin above. |
| `goreleaser/goreleaser-action` | `v7` | `version: "~> v2"`, `args: release --clean`. Release workflow only. |
| `sigstore/cosign-installer` | `v4` | Release workflow only; needed when `goreleaser.yaml` has `signs:` (cosign keyless). |
| `anchore/sbom-action/download-syft` | `v0` | Release workflow only; needed when `goreleaser.yaml` has `sboms:` (syft). Upstream has no major above v0. |
| `actions/upload-artifact` | `v7` | Coverage/report artifacts; use `if: always()`. |
| `actions/download-artifact` | `v8` | Pairs with upload-artifact across jobs (e.g. build → publish). A digest mismatch fails the job since v8. Not observed in the resync repos; pinned to the value in `ci/references/release-python.yml`. |
| `docker/setup-buildx-action` | `v3` | Image build jobs only. Pinned to the version in production use; upstream is already on v4. |
| `docker/build-push-action` | `v6` | Image build jobs only; pair with buildx above. Pinned to the version in production use; upstream is already on v7. |
| `aquasecurity/trivy-action` | `v0.36.0` | Image scan. The tag IS `v`-prefixed: an unprefixed `0.x.y` fails at "Set up job" with `unable to find version`, before any step runs. |
| `github/codeql-action/*` | `v4` | SAST. `init` + `autobuild` + `analyze` must all be the same major. Needs `security-events: write`. |
| `actions/setup-python` | `v7` | Only on repos that ship a Python artifact (e.g. a PyPI wheel beside the Go binary). |
| `pypa/gh-action-pypi-publish` | `v1.14.3` | PyPI/TestPyPI publish only. Trusted publishing; no API token in secrets. |

## How pins move

- `make tools-update` (makefile skill) finds the latest release of each tool pin in a repo. Raise this file and the templates (`makefile/references/makefile-go.md`, `ci/references/ci.yml`) in the same sweep, then move every repo up; never leave two repos or workflows on different majors.
- golangci-lint floor is v2.14.0: the Go 1.27.2 stdlib ships export data version 5, which v2.13.x (x/tools v0.49.0) rejects at typecheck on every stdlib import.
- trivy-action is pinned and templated because an unpinned scan job once invented the nonexistent tag `0.28.0`.
- 2026-12-14: golangci-lint v2.16.0, govulncheck v1.11.0, semgrep 1.189.0, zizmor 1.33.1, rolled out with `make tools-update`.
- 2026-12-26: semgrep 1.190.0, swag v1.16.6, Go floor 1.26 and toolchain 1.27.5, actions and Docker base images raised in the templates only; no repo moved yet.

## Pinned action SHAs

Every `uses:` is `owner/repo@<40-hex sha> # <tag>`. The `ci/references/*.yml` templates carry the current SHAs: copy, do not retype. Resolve a missing one with `gh api repos/<owner>/<repo>/git/ref/tags/<tag>` (dereference annotated tags); bump SHA and comment together. Not templated:

| Action | Tag | SHA |
|--------|-----|-----|
| `docker/setup-buildx-action` | `v3.12.0` | `8d2750c68a42422c14e847fe6c8ac0403b4cbd6f` |
| `docker/build-push-action` | `v6.19.2` | `10e90e3645eae34f1e60eeb005ba3a3d33f178e8` |
