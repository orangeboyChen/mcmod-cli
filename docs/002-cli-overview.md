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
mcmod help [command]
```

Run `mcmod --help` to see every command family in the `Usage:` block,
including `lock tree`, `validate`, `config`, `version`, and `help`:

```text
Usage:
  mcmod lock tree [<minecraftVersion>] [<loader>]
  mcmod validate [--spec <path>] [--lock <path>] [--release-index <path>]
  mcmod config [set-cf-key <key>]
  mcmod version
  mcmod help [command]
```

`mcmod build 1.21.1 neoforge --build-type cf` requires every shared/client
mod to have a CurseForge `modId` and `fileId` in the lock. A mixed-source pack
fails with a hint to use `--build-type all`; the CF zip remains manifest-only.

For `--build-type all`, two selected mods whose jar paths end in the same
filename are rejected before an artifact is written. For example, if
`alpha/mod.jar` and `beta/mod.jar` are both selected:

```text
$ mcmod build 1.21.1 neoforge --target client
error: build 1.21.1 neoforge client: build: duplicate mod jar filename "mod.jar" for "alpha" and "beta"
hint: use distinct jar filenames
```

The default `--target both` checks that both targets contain mods, resolves
their JARs, and validates both mod sets before writing either ZIP. For a pack
with only client mods, `mcmod build 1.21.1 neoforge` exits with
`no mods for target server` and `hint: use --target client`; no ZIP is written.
Use `--target client` to build that pack. A missing server JAR or duplicate
server JAR filename also fails before the client ZIP is written.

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

## Build diagnostics

Run `mcmod build 1.21.1 neoforge --target server` to check server dependencies.
A confirmed conflict exits with code 1 before packaging. For example, a
provider below the required lower bound produces the following section.

```text
incompatible dependencies:
  - consumer requires api [2,3) (installed 1.0.0)
```

Advisories on stderr start with `warning [server]:` or `warning [client]:`.
These leave the exit status unchanged. They include differences in nested
classes, possible missing classes, competing Mixin overwrites, conflicting
Mixin configs, discouraged combinations and undecidable versions.
