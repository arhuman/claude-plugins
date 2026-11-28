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
- Reconciled drift (why these values)
- Pinned action SHAs

## Go toolchain

| Field | Value | Rule |
|-------|-------|------|
| `go` (go.mod) | project floor, e.g. `1.25.0` | The minimum version a module *consumer* must have. Set to the oldest release you still support; raise deliberately. |
| `toolchain` (go.mod) | latest patch, e.g. `go1.26.6` | The toolchain used to *build/test*. Track the latest patch for stdlib security fixes. May legitimately be newer than the `go` line. |

The `go` and `toolchain` lines differ on purpose: the first is a compatibility
floor for people importing your module, the second is the compiler you build
with. Document the gap in-repo if a reviewer might mistake it for a mistake.

## Go quality tools (pin in the Makefile `tools` target AND the CI `lint` job)

| Tool | Version | Install |
|------|---------|---------|
| golangci-lint | `v2.14.0` | `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0` |
| govulncheck | `v1.7.0` | `go install golang.org/x/vuln/cmd/govulncheck@v1.7.0` |

The golangci-lint version pinned here MUST equal the `version:` field passed to
`golangci/golangci-lint-action` in CI. Config format is golangci-lint schema
`version: "2"`.

## Repository static checks

| Tool | Version | Install |
|------|---------|---------|
| semgrep | `1.181.0` | `pip install`; runs the shared pack from `.semgrep/` |
| zizmor | `1.31.1` | `pip install`; `--offline --min-severity medium` |
| spproof | `v0.2.0` | `make tools` in this repo: the release's `install.sh` with `VERSION` pinned, checksum-verified |

The Makefile's `SPPROOF_VERSION` must equal this pin; `make policy` refuses to
run when they differ, so the two cannot drift apart silently.

## GitHub Actions (pin in every workflow)

| Action | Version | Notes |
|--------|---------|-------|
| `actions/checkout` | `v7` | `fetch-depth: 0` in release workflows (needs tags/history for changelogs). |
| `actions/setup-go` | `v7` | Prefer `go-version-file: go.mod`; use `check-latest: true` with a matrix. Handles module + build caching. v7.0.0 is an ESM/dependency migration: no input or behavior change from v6. |
| `golangci/golangci-lint-action` | `v8` | Set `version: v2.14.0` to match the pin above. |
| `goreleaser/goreleaser-action` | `v7` | `version: "~> v2"`, `args: release --clean`. Release workflow only. |
| `sigstore/cosign-installer` | `v4` | Release workflow only; needed when `goreleaser.yaml` has `signs:` (cosign keyless). |
| `anchore/sbom-action/download-syft` | `v0` | Release workflow only; needed when `goreleaser.yaml` has `sboms:` (syft). Upstream has no major above v0. |
| `actions/upload-artifact` | `v7` | Coverage/report artifacts; use `if: always()`. |
| `actions/download-artifact` | `v4` | Pairs with upload-artifact across jobs (e.g. build → publish). Not observed in the resync repos; pinned to the value in `ci/references/release-python.yml`. |
| `docker/setup-buildx-action` | `v3` | Image build jobs only. Pinned to the version in production use; upstream is already on v4. |
| `docker/build-push-action` | `v6` | Image build jobs only; pair with buildx above. Pinned to the version in production use; upstream is already on v7. |
| `aquasecurity/trivy-action` | `v0.36.0` | Image scan. The tag IS `v`-prefixed: an unprefixed `0.x.y` fails at "Set up job" with `unable to find version`, before any step runs. |
| `github/codeql-action/*` | `v3` | SAST. `init` + `autobuild` + `analyze` must all be the same major. Needs `security-events: write`. |
| `actions/setup-python` | `v7` | Only on repos that ship a Python artifact (e.g. a PyPI wheel beside the Go binary). |
| `pypa/gh-action-pypi-publish` | `v1.14.2` | PyPI/TestPyPI publish only. Trusted publishing; no API token in secrets. |

## Reconciled drift (why these values)

Observed across the reference repos before this baseline was set:

- `actions/checkout`: v4 and v7 both in use → **v7**.
- `actions/setup-go`: v5 and v6 both in use → **v7** (v6 was the reconciled
  value until v7.0.0 shipped; v7 adds no inputs, so the bump is free).
- `golangci/golangci-lint-action`: v7 and v8 both in use → **v8**.
- golangci-lint: v2.11.3 and v2.12.2 both in use → **v2.13.2** (v2.12.2 was the
  reconciled value; bumped to v2.13.2 to match the current upstream release).
- govulncheck: v1.1.4 everywhere → **v1.1.4** (no drift).
- `aquasecurity/trivy-action`: absent from this table while `standard.yml`
  graded repos on having a scan, so scan jobs were hand-written and one
  invented `0.28.0`, a tag that does not exist → **v0.36.0**, pinned here and
  templated in `ci/references/ci.yml` so nobody has to guess again.

### 2026-09-21 resync (ansible-static-lint, autopost)

- govulncheck: `v1.1.4` (autopost Makefile) vs `v1.7.0` (ansible-static-lint
  Makefile) → **v1.7.0**. The previous "no drift" line above is now historical:
  the two repos disagree, and v1.7.0 is the newer of the two. Upstream is
  already on v1.8.0, so this pin is deliberately the newest *observed*, not the
  newest *available*.
- golangci-lint: `v2.13.2` (autopost) vs `v2.13.1` (ansible-static-lint) →
  **v2.13.2** held. ansible-static-lint is one patch behind and should move up;
  it also installs the pin inline in `ci.yml` rather than via the action.
- `goreleaser/goreleaser-action`: v6 (autopost) vs v7.2.3 (ansible-static-lint)
  → **v7**.
- `sigstore/cosign-installer`: v4.1.2 observed → **v4** (table said v3).
- `actions/upload-artifact`: v7 observed in autopost → **v7** (table said v4).
- `actions/setup-go`: v7 in autopost `ci.yml` but **v6 in its `release.yml`**:
  an intra-repo split, not just cross-repo drift. → **v7**; autopost's release
  workflow is the one to fix.
- Go toolchain: floor `1.25.0` with `toolchain go1.26.6` (autopost) vs a bare
  `go 1.26.6` and no toolchain line (ansible-static-lint). The example values
  in the toolchain table now match autopost, which models the intended
  floor/toolchain split.
- Neither repo uses `golangci/golangci-lint-action`, `docker/*`, or
  `github/codeql-action/*`, so those rows are unchanged and unverified by this
  resync.
- New rows from ansible-static-lint, which ships a PyPI wheel beside the Go
  binary: `actions/setup-python` **v7**, `pypa/gh-action-pypi-publish`
  **v1.14.2**.

### 2026-10-11 golangci-lint floor for Go 1.27.2

- golangci-lint: `v2.13.2` → **v2.14.0**. Not a routine bump: the Go 1.27.2
  stdlib ships export data version 5, and v2.13.x bundles x/tools v0.49.0,
  which rejects it at typecheck (`export data version 5 is greater than
  maximum supported version 4`) on every stdlib import. v2.14.0 bundles
  x/tools v0.50.0. Any CI job on `go-version: stable` needs this floor.
- govulncheck `v1.7.0` verified working under Go 1.27.2; unchanged.

Pick the newest observed and move every repo to it; do not leave two workflows
on different majors.

## Pinned action SHAs

Every `uses:` is `owner/repo@<40-hex sha> # <tag>`. The `ci/references/*.yml` templates carry the current SHAs: copy, do not retype. Resolve a missing one with `gh api repos/<owner>/<repo>/git/ref/tags/<tag>` (dereference annotated tags); bump SHA and comment together. Not templated:

| Action | Tag | SHA |
|--------|-----|-----|
| `docker/setup-buildx-action` | `v3.12.0` | `8d2750c68a42422c14e847fe6c8ac0403b4cbd6f` |
| `docker/build-push-action` | `v6.19.2` | `10e90e3645eae34f1e60eeb005ba3a3d33f178e8` |
