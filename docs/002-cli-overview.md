<!--
File: docs/002-cli-overview.md
Created: 2026-09-04
Description: Documents the supported mcmod command surface.
-->

# CLI Overview

Use `mcmod` or `mcm`.

```text
mcmod list
mcmod lock [minecraftVersion] [loader]
mcmod lock list|show|add|update|delete|tree
mcmod lock release set|list|show|delete
mcmod build [minecraftVersion] [loader] [--target client|server|both] [--build-type cf|all]
mcmod tree [minecraftVersion] [loader]
mcmod config [set-cf-key <key>]
mcmod set cf-key <key> [--project] [--global]
mcmod validate [--spec <path>] [--lock <path>] [--release-index <path>]
mcmod version
```

`mcmod build 1.21.1 neoforge --build-type cf` requires every shared/client
mod to have a CurseForge `modId` and `fileId` in the lock. A mixed-source pack
fails with a hint to use `--build-type all`; the CF zip remains manifest-only.

The default `--target both` checks that both the client and server targets
have mods before writing either zip. A pack with only client mods returns
`no mods for target server` and suggests `--target client`:

```text
$ mcmod build 1.21.1 neoforge
error: build 1.21.1 neoforge: no mods for target server
hint: use --target client
$ mcmod build 1.21.1 neoforge --target client
artifact client: releases/v0.1.0/example-1.21.1-neoforge-21.1.219-client.zip
```

The root command also accepts `-v` and `--version`; both flags print the same
hard-coded release version as `mcmod version`.

`lock`, `build`, and `tree` use the packspec defaults when version or loader
is omitted. `--project` and `--global` are compatibility flags: all key
commands write the current project file `.mcmod/config.json`.

`mcmod tree` prints resolved roots and recursively indents dependencies by two
spaces. Cyclic components are emitted once, with recursion guarded.

```text
Create curseforge:328085 0.6.0
  Flywheel curseforge:486392 0.6.10
```
