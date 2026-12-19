<!--
File: README.md
Created: 2026-12-18
Description: Introduces the mcmod CLI to users.
-->

# mcmod

[中文文档](./README.zh-CN.md)

`mcmod` is a CLI for building Minecraft modpacks from a `packspec.json` file.
It resolves mods for NeoForge and Fabric from CurseForge, GitHub Releases,
other Git packspecs, local JARs, or direct URLs. It writes a dependency lock,
downloads and checks the selected JARs, and builds client and server ZIPs.

## Get started

Install with Go 1.26 or newer:

```sh
go install github.com/orangeboyChen/mcmod-cli/cmd/mcmod@latest
```

In a directory containing `packspec.json`:

```sh
mcmod validate
mcmod lock
mcmod build
```

For CurseForge mods, set an API key first with `mcmod set cf-key <key>`.
`mcmod lock` writes to `locks/dependencies/`; `mcmod build` writes ZIPs to
`releases/`.

See the [packspec format](./docs/001-spec.md) and [CLI commands](./docs/002-cli-overview.md)
for details.

`mcmod build` checks dependency versions and declared incompatibilities.
Review warnings about nested classes, missing class references and Mixins
before starting Minecraft.
