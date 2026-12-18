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
duplicate `.class` paths, unreadable JARs, and missing required Fabric/NeoForge
dependencies. Errors are aggregated into one stable report listing all
conflicting classes, owning mods/JARs, and every missing dependency. CurseForge
builds reject client mods that lack a CurseForge modId/fileId, then resolve
and validate all client JARs before writing. The manifest-only output
cannot bypass these checks. A failed validation leaves no new artifact.
NeoForge Jar-in-Jar mods provide dependency IDs during this check. Optional
and incompatible dependencies do not cause missing-dependency errors.

## CLI Release Automation

`mcmod version`, `mcm version`, and their version flags share the
`domain.Version` value. Run **Prepare Stable Release** on `main` manually with
`version: vX.Y.Z` or `bump: major|minor|patch`. The explicit version takes
priority. A bump starts from the greater of `domain.Version` and the latest
stable tag; major resets minor and patch, and minor resets patch. The selected
version must exceed both baselines. The workflow changes `domain.Version` in
a draft PR with the `release` label and dispatches CI for its branch.

Merging that PR creates its `vX.Y.Z` tag and invokes the release build. Lint,
format, coverage, and build checks precede a six-entry matrix: native Linux
amd64/arm64, macOS amd64/arm64, and Windows amd64/arm64. macOS amd64 and
Windows arm64 are cross-compiled on their platform's runners without QEMU.
Every archive contains
`mcmod` and `mcm`; asset names omit the version and remain stable across
releases. The publish job uses GitHub OIDC to create a keyless build provenance
attestation for all archives and `mcmod_cli_checksums.txt`. The Release also
attaches the bundle as `mcmod_cli_attestation.json`. No private-key Secret is
needed. For example, after a release exists:

```bash
gh release download v1.2.3 --repo orangeboyChen/mcmod-cli --pattern 'mcmod_cli_*'
gh attestation verify mcmod_cli_linux_amd64.tar.gz \
  --repo orangeboyChen/mcmod-cli \
  --signer-workflow orangeboyChen/mcmod-cli/.github/workflows/build-release.yml \
  --bundle mcmod_cli_attestation.json
sha256sum -c mcmod_cli_checksums.txt
```

The attestation authenticates the repository's workflow identity, not the
maintainer's personal GPG identity. The fixed asset names allow the same
verification commands for every release.

The separate beta workflow still supports its optional `base_version` and
publishes a `vX.Y.Z-canary.N` prerelease through the same build matrix.

For a direct URL source, `mcmod build --build-type all --target client` downloads
the locked URL into `.mcmod/cache/url/` when needed and packages the jar under
`mods/`. The lock is required before building.
