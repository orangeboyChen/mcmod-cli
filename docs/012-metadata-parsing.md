<!-- File: docs/012-metadata-parsing.md; Created: 2026-09-04; Description: Jar metadata validation. -->
# Metadata Parsing

Build validation reads NeoForge TOML and Fabric `fabric.mod.json` to identify
jars and check required dependencies. This is separate from recursive Git
packspec expansion, which never unpacks jars.

## NeoForge mod identity

A `neoforge.mods.toml` declares the mod's own id under `[[mods]]` and each
dependency's id under `[[dependencies.<modId>]]`. Both tables use the key name
`modId`, so a flat key/value scan picks up whichever `modId=` appears last —
normally a dependency. The jar is then indexed under its dependency's id and
also counts as *providing* that id, so a genuinely missing dependency passes
validation silently.

The mod id is therefore read from the `[[mods]]` table only. Dependencies
never contribute an id to the provided set, only to the required set.
Table headers and values may have trailing TOML comments, such as
`[[mods]] #mandatory` or `modId="jei" #mandatory`. These comments are ignored.
Dependency entries with `type="optional"`, `type="incompatible"`, or
`mandatory=false` do not count as required dependencies.

NeoForge Jar-in-Jar mods under `META-INF/jarjar/` or `META-INF/jars/` provide
their own mod IDs. Build validation reads the nested JAR metadata before
reporting a required dependency as missing. For example, Create bundles
Flywheel and Ponder, so they do not need separate top-level packspec entries.

```sh
mcmod build 1.21.1 neoforge --build-type all
```

The command still reports a missing required dependency when neither a
top-level mod nor a bundled mod provides its ID.
