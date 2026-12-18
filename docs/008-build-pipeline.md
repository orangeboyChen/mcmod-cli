<!-- File: docs/008-build-pipeline.md; Created: 2026-09-04; Description: Build pipeline. -->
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

`mcm version`, `mcm -v`, and `mcm --version` share the hard-coded
`domain.Version` value. Stable and beta workflows build native Linux
amd64/arm64, Windows amd64, and macOS amd64/arm64 archives in parallel.
Stable bumps create a `release`-labeled version PR; beta publishes a
`vX.Y.Z-canary.N` prerelease directly. Both accept an optional `base_version`
(`x.y.z`), which is used directly when supplied.

For a direct URL source, `mcmod build --build-type all --target client` downloads
the locked URL into `.mcmod/cache/url/` when needed and packages the jar under
`mods/`. The lock is required before building.
