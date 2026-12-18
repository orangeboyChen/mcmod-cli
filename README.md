<!--
File: README.md
Created: 2026-12-18
Description: mcmod CLI project documentation.
-->

# mcmod

> [中文文档](./README.zh-CN.md)

`mcmod` is a Go CLI for Minecraft modpack specifications, recursive Git
packspec dependencies, lock files, downloads, builds, and release indexes.

## Quick start

```bash
mcmod set cf-key <your-curseforge-api-key>
mcmod lock 1.21.1 neoforge
mcmod build 1.21.1 neoforge
```

Builds validate every selected mod JAR for duplicate classes, unreadable files,
and missing required loader metadata dependencies before creating output. The
error report lists all causes together, and validation failures leave no new artifact.
Bundled NeoForge Jar-in-Jar mods count toward required dependencies; optional
and incompatible dependencies do not.
CurseForge builds may download client JARs on their first run for this check.
The default zip build also rejects duplicate jar filenames before writing an archive.
For the default client-and-server build, both mod sets are checked before either
ZIP is written. A later filesystem write failure can still leave the first ZIP.

The editable input is `packspec.json` at the project root. Resolved locks are
written to `locks/dependencies/`; build artifacts are written to `releases/`.

`mcmod version` and `mcm version` print the CLI version from
`internal/domain/common.go`. Run **Prepare Stable Release** on `main` manually with
an explicit `vX.Y.Z` version or a `major`, `minor`, or `patch` bump. An explicit
version wins; a bump starts from the greater of the current source version and
latest stable tag. Major resets minor and patch to zero, and minor resets patch
to zero. The workflow opens a draft PR with the `release` label and dispatches
CI. Merging that PR creates the `vX.Y.Z` tag, runs lint and tests, builds
Linux amd64/arm64, Windows amd64/arm64, and macOS amd64/arm64 binaries in
parallel, and publishes the GitHub Release. Linux uses native runners; macOS
Intel is cross-compiled on a macOS runner, and Windows arm64 is cross-compiled
on a Windows runner. No QEMU is used.

Each release uses the same asset names, such as
`mcmod_cli_linux_amd64.tar.gz` and `mcmod_cli_checksums.txt`, so latest-release
links remain stable. Archives include both `mcmod` and `mcm` entrypoints.
GitHub Actions signs build provenance for the archives and checksum file with
its OIDC identity, without a private-key Secret. Each Release includes
`mcmod_cli_attestation.json`; verification checks the repository and release
workflow identity. This proves the artifacts came from this workflow, not a
personal GPG key.
The separate beta workflow publishes a `vX.Y.Z-canary.N` prerelease and keeps
its optional `base_version` input.

## Direct URL mods

Add a directly hosted jar to the root `packspec.json` with a `url` source:

```json
{"mods":{"direct-mod":{"source":{"type":"url","url":"https://example.org/mod.jar"}}}}
```

Then run `mcmod validate`, `mcmod lock`, and `mcmod build --build-type all`.
The lock stores the resolved URL and filename; the build caches and packages
the jar.

## Recursive Git packspecs

A Git source points to a repository containing its own `packspec.json`:

```json
{
  "mods": {
    "bundle": {
      "source": {"type": "git", "repo": "owner/repository"}
    }
  }
}
```

`mcmod lock` recursively reads nested `packspec.json` files, applies loader
filters and inherited scope, namespaces expanded keys by repository, and
detects cycles and key conflicts. Git repositories are packspec inputs; their
`packspec.json` is read directly and no JAR is unpacked for recursion.

## Project state

```text
packspec.json
locks/dependencies/<minecraft>-<loader>.json
locks/releases/<minecraft>.json
.mcmod/config.json                  # project CurseForge key (gitignored)
.mcmod/cache/                       # downloads and resolver IDs (gitignored)
.mcmod/cache/curseforge/...
.mcmod/cache/github-release/...
.mcmod/cache/resolved/...
```

The CLI only uses the current project directory for configuration and cache.
It does not read `HOME`, `XDG_CONFIG_HOME`, or a user/global config path.

## Commands

```text
mcmod list
mcmod lock [minecraftVersion] [loader]
mcmod tree [minecraftVersion] [loader]
mcmod build [minecraftVersion] [loader] [--target client|server|both]
mcmod validate
mcmod set cf-key <key>
mcmod config set-cf-key <key>
mcmod version
```

For a CurseForge manifest-only zip, run `mcmod build 1.21.1 neoforge --build-type cf`.
Every client mod must resolve to a CurseForge project and file ID.

See [`docs/000-index.md`](./docs/000-index.md) for the complete contract.

## Development

```bash
go mod tidy
gofmt -w $(find . -name '*.go' -not -path './.mcmod/*')
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
go build ./cmd/mcmod
```

Requires Go 1.26+.
