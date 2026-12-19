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

## Static compatibility checks

Run `mcmod build --target client` or `mcmod build --target server`. The
scanner follows JARs in `META-INF/jarjar/` and `META-INF/jars/` up to six
levels deep. It limits scanned entries to 128 MiB each and reads at most
512 MiB of inspected entry data per outer JAR. Exceeding a limit fails the
build. It never loads JVM code.

- NeoForge dependencies apply on their declared side. Required dependencies
  must exist. Installed optional dependencies are checked against their
  ranges. Matching `incompatible` declarations fail, and `discouraged`
  declarations warn. Fabric reads `depends`, `breaks` and `conflicts`, with
  the last producing warnings.
- Numeric Maven intervals such as `[1,2)`, `(,2]` and `[1.2]` are supported.
  Fabric supports numeric equality, inequalities, suffix wildcards, space
  conjunctions and alternative arrays. Numeric comparisons ignore build
  metadata after `+`. Unsupported expressions or ambiguous qualifiers
  produce warnings. Multiple providers block a build only if all violate
  the constraint. NeoForge 1.21.1 also accepts platform dependencies on
  Minecraft 1.21 and NeoForge 21.0.166 following FML VersionSupportMatrix.
- Top-level duplicate class paths remain errors. Nested definitions with
  different SHA-256 digests are grouped by owner and warned about because
  the loader may select one shared dependency. Identical nested classes and
  nested module descriptors are skipped.
- JVM class constants and field and method descriptors are checked against
  classes in the selected JARs. Only missing classes in an observed package
  are reported, with up to five examples per archive. Platform classes,
  entirely absent packages, reflection and dynamic loading are outside this
  check. Malformed class files produce a warning.
- Mixin configuration resources with the same path containing `mixin` and
  different content warn. So do competing `@Overwrite` methods with the same
  target, name and descriptor. Plugins, remapping, injection order, redirects
  and conditional integrations require runtime testing.
