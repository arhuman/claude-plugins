# Go version package

Other half of the ldflags contract in `makefile-go.md`. Of three build paths,
only two apply `-ldflags`:

| Path | Stamps ldflags | Version source |
| ---- | -------------- | -------------- |
| `make build` | yes | `git describe --tags --always --dirty` |
| goreleaser (tag) | yes | `v{{ .Version }}` |
| `go install <module>/cmd/<tool>@latest` | **no** | `debug.ReadBuildInfo()` only |

A linker-only package reports `dev (unknown, unknown)` for a tagged release
installed the usual way, while the Makefile probe passes (the Makefile stamps).
The fallback below closes that path.

## Contents

- Rules
- Template
- Verifying it

## Rules

- Name the variables exactly as the Makefile's `VERSION_PKG` expects (`Version`,
  `GitCommit`, `BuildDate`): the linker sets, by qualified name, only a
  package-level variable initialised to a constant string.
- When a value is still the placeholder, fall back to `debug.ReadBuildInfo()`:
  `info.Main.Version` (module install), `vcs.revision`/`vcs.time` (working-tree
  build). Treat `"(devel)"` as absent, like `dev`.
- Never print a placeholder; drop the parenthetical: `mytool v1.4.0`, not
  `mytool v1.4.0 (unknown, unknown)` (reads like a broken build).
- Invent nothing: only a working-tree build has VCS settings; a module install
  has no commit or date, so omit them.
- One resolved value backs `--version`, the SARIF/JSON tool version, the user
  agent and every other version report, so they cannot drift.
- Same `v` prefix on all three paths: goreleaser's `.Version` strips it, so the
  config restores it (`v{{ .Version }}`); `git describe` and the module version
  keep it.

## Template

`internal/version/version.go` (drop the package wrapper if `VERSION_PKG` is
`main`, and keep the variable names):

```go
// Package version reports which build of this binary is running.
package version

import "runtime/debug"

// Stamped at link time via -ldflags -X: see the Makefile's VERSION_PKG and
// .goreleaser.yaml. Exported because the linker addresses a variable by its
// qualified name, and can only set one initialised to a constant string.
var (
	Version   = "dev"
	GitCommit = "unknown"
	BuildDate = "unknown"
)

// The values the three variables hold when nothing stamped them.
const (
	devVersion  = "dev"
	unknownMeta = "unknown"
)

// Build is what this binary reports about itself, resolved once at startup.
var Build = resolve(Metadata{Version, GitCommit, BuildDate}, readBuildInfo())

func readBuildInfo() *debug.BuildInfo {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return nil
	}
	return info
}

// Metadata is the version, commit and build date this binary reports. Commit
// and date are empty when the build carries nothing to fill them, and the
// rendered line then omits them rather than printing a placeholder.
type Metadata struct {
	Version string
	Commit  string
	Date    string
}

// resolve derives the reported metadata from the linker-stamped values, falling
// back to the build info the toolchain embeds. Split from the package-level
// variable so the fallbacks can be tested without relinking the test binary.
//
// info may be nil, which happens only for a binary built without module
// information at all.
func resolve(stamped Metadata, info *debug.BuildInfo) Metadata {
	m := stamped
	if m.Commit == unknownMeta {
		m.Commit = ""
	}
	if m.Date == unknownMeta {
		m.Date = ""
	}
	if info == nil {
		return m
	}
	if m.Version == devVersion && info.Main.Version != "" && info.Main.Version != "(devel)" {
		m.Version = info.Main.Version
	}
	var revision string
	var modified bool
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.time":
			if m.Date == "" {
				m.Date = s.Value
			}
		case "vcs.modified":
			modified = s.Value == "true"
		}
	}
	// Read after the loop, not inside it: the settings carry no ordering
	// guarantee, and the dirty marker would be lost if it came second.
	if m.Commit == "" && revision != "" {
		m.Commit = shortRevision(revision)
		if modified {
			m.Commit += "-dirty"
		}
	}
	return m
}

// shortRevision abbreviates a commit hash to the width the Makefile and
// goreleaser stamp, so the three build paths print the same shape.
func shortRevision(rev string) string {
	const short = 7
	if len(rev) <= short {
		return rev
	}
	return rev[:short]
}

// String renders the metadata as it appears after the program name.
func (m Metadata) String() string {
	switch {
	case m.Commit == "" && m.Date == "":
		return m.Version
	case m.Date == "":
		return m.Version + " (" + m.Commit + ")"
	case m.Commit == "":
		return m.Version + " (" + m.Date + ")"
	default:
		return m.Version + " (" + m.Commit + ", " + m.Date + ")"
	}
}
```

The CLI prints one line and exits; no other version literal exists:

```go
if *showVersion {
	fmt.Fprintf(stdout, "mytool %s\n", version.Build)
	return 0
}
```

## Verifying it

Unit tests of `resolve` cover the branches, not that the module path carries a
version. Prove that once end to end with a local file proxy:

```sh
MOD=github.com/USER/PROJECT; V=v0.9.9
mkdir -p /tmp/proxy/$MOD/@v /tmp/stage/$MOD@$V
git archive HEAD | tar -x -C /tmp/stage/$MOD@$V
(cd /tmp/stage && zip -qr /tmp/proxy/$MOD/@v/$V.zip $MOD@$V)
cp /tmp/stage/$MOD@$V/go.mod /tmp/proxy/$MOD/@v/$V.mod
printf '{"Version":"%s"}\n' $V > /tmp/proxy/$MOD/@v/$V.info
GOSUMDB=off GOPROXY=file:///tmp/proxy GOBIN=/tmp/gobin go install $MOD/cmd/PROJECT@$V
/tmp/gobin/PROJECT --version   # want: PROJECT v0.9.9
```

The zip's single top-level directory must be `<module>@<version>`; the major
version must match the module path (`v0`/`v1`: no `/vN` suffix). Afterwards
delete the fake version from `$GOPATH/pkg/mod/cache/download`.
