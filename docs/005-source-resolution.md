<!-- File: docs/005-source-resolution.md; Created: 2026-09-04; Description: Source backends. -->
# Source Resolution

CurseForge resolves a query or slug to a file for the requested Minecraft
version and loader. GitHub releases resolve a tag and asset pattern. Local
resolves a project-relative jar path. URL uses an explicit download URL.

Git sources point to a GitHub repository containing `packspec.json` at its
root on `main` or `master`. `mcmod lock` reads, filters, and recursively
expands that file. The repository itself is never treated as a jar.

A direct URL source uses the user-supplied address without a resolver API. The
lock stores that URL and a filename derived from its path. For an endpoint
without a `.jar` suffix, mcmod adds `.jar` to the cached filename. The URL,
including its query string, identifies a distinct cache entry.

```json
{"mods":{"direct-mod":{"source":{"type":"url","url":"https://example.org/mod.jar?version=1"}}}}
```

Run `mcmod validate` and `mcmod lock` after saving this in a complete root
`packspec.json`. The lock entry has `source.type: "url"`, `source.url`, and
`source.fileName`; it does not require CurseForge IDs.
