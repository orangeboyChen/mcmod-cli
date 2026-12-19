<!-- File: docs/008-build-pipeline.md; Created: 2026-12-18; Description: Build pipeline. -->
# Build Pipeline

The pipeline reads the root spec, loads the selected lock, resolves cached
files, validates jars, and packages client/server artifacts. `--build-type
all` produces mcmod zips; `--build-type cf` produces a manifest-only
CurseForge zip. An incomplete lock fails before artifact output.

The default `mcmod build 1.21.1 neoforge` requests both targets. Before
writing either ZIP, it checks that each target has mods, resolves the selected
JARs, rejects duplicate JAR filenames, and validates both mod sets. A
client-only pack should use `mcmod build 1.21.1 neoforge --target client`;
otherwise the command reports `no mods for target server` and leaves no
client ZIP. A later filesystem write failure can still leave the first ZIP.

For `--build-type all`, each selected jar must have a distinct filename
because jars are stored directly under `mods/` in the zip. Run
`mcmod build 1.21.1 neoforge --target client`; if two source paths end in
`mod.jar`, the command reports the two mod keys and writes no client zip.

Before writing any artifact, the build scans every selected mod JAR. It rejects
duplicate top-level `.class` paths, unreadable JARs, and missing required Fabric/NeoForge
dependencies. Errors are aggregated into one stable report listing all
conflicting classes, owning mods/JARs, and every missing dependency. CurseForge
builds reject client mods that lack a CurseForge modId/fileId, then resolve
and validate all client JARs before writing. The manifest-only output
cannot bypass these checks. A failed validation leaves no new artifact.
NeoForge Jar-in-Jar mods provide dependency IDs during this check. Optional
and incompatible dependencies do not cause missing-dependency errors.

Builds check selected provider versions, Minecraft, and the loader for
each target. A confirmed dependency range violation or declared hard
incompatibility prevents packaging. Potential collisions between bundled
libraries, missing symbolic references and Mixin conflicts produce warnings.
See [Metadata parsing](012-metadata-parsing.md) for the supported subset.

## CLI Release Automation

`mcmod version`, `mcm version`, and their version flags share the
`domain.Version` value. The single **Release** workflow accepts an explicit
`version: vX.Y.Z` or `bump: major|minor|patch`; the explicit version wins.
Otherwise, a bump starts from the greater of `domain.Version` and the latest
stable tag. Major resets minor and patch, and minor resets patch. Stable
versions must exceed both the current CLI version and the latest stable tag.
A Canary base version may equal the current CLI version if it has not been
published as a stable tag; it must still exceed the latest stable tag. For
example, with `domain.Version = "0.1.0"` and no stable tag, selecting
`version: v0.1.0` and `canary: true` produces `v0.1.0-canary.1`.

The manual form leaves the Canary checkbox unchecked by default. Its run name
shows `Create stable release PR` when unchecked and `Publish Canary directly`
when checked; the run summary links the created PR or states the Canary tag.
With `canary: false`, a manual run on `main` changes
`domain.Version` in a draft PR with the `release` label and dispatches CI for
its branch. Merging that PR creates its `vX.Y.Z` tag and publishes the stable
Release. With `canary: true`, the same manual workflow increments the highest
`vX.Y.Z-canary.N` tag for the selected base version, tags an isolated canary
commit, and publishes a prerelease directly. For example:

```bash
gh workflow run release.yml --repo orangeboyChen/mcmod-cli --ref main -f canary=false -f bump=minor
gh workflow run release.yml --repo orangeboyChen/mcmod-cli --ref main -f canary=true -f version=v1.2.3
```

Lint, format, coverage, and build checks precede a six-entry matrix: native
Linux amd64/arm64, macOS amd64/arm64, and Windows amd64/arm64. The macOS
entries use `macos-latest` and set `GOARCH` for each target; Windows arm64 is
cross-compiled on a Windows runner. No QEMU is used. Every archive contains
`mcmod` and `mcm`; asset names omit the version
and remain stable across releases. The publish job uses GitHub OIDC to create
a keyless build provenance attestation for all archives and
`mcmod_checksums.txt`. The Release attaches the bundle as
`mcmod_attestation.json`. No private-key Secret is needed.

GitHub generates the Release body through `gh release create --generate-notes`.
After a release exists, verify its assets with:

```bash
gh release download v1.2.3 --repo orangeboyChen/mcmod-cli --pattern 'mcmod_*'
gh attestation verify mcmod_linux_amd64.tar.gz \
  --repo orangeboyChen/mcmod-cli \
  --signer-workflow orangeboyChen/mcmod-cli/.github/workflows/release.yml \
  --bundle mcmod_attestation.json
sha256sum -c mcmod_checksums.txt
```

The attestation authenticates the repository's workflow identity, not the
maintainer's personal GPG identity. The fixed asset names allow the same
verification commands for every release.

For a direct URL source, `mcmod build --build-type all --target client` downloads
the locked URL into `.mcmod/cache/url/` when needed and packages the jar under
`mods/`. The lock is required before building.
