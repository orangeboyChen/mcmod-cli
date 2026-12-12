<!-- File: docs/010-downloader.md; Created: 2026-09-04; Description: Downloads and cache. -->
# Downloader

Jars are cached under `.mcmod/cache/curseforge/...` or
`.mcmod/cache/github-release/...`.
Downloads are streamed to a temporary file in the cache directory, hashed with
SHA256, and published atomically after the complete response is received. An
interrupted or empty response leaves no cached jar, so the next build retries
the download.

Run `mcmod build 1.21.1 neoforge --target client` to populate the cache.
CurseForge uses its CDN by default and can opt into the download-url API with
`MCMOD_CURSEFORGE_USE_DOWNLOAD_URL=1`. Local and Git packspec sources require
no jar download.

Direct URL sources use `.mcmod/cache/url/<sha256-of-url>/<fileName>`. The hash
includes query parameters, so two URLs ending in the same name stay separate.
The download is first written to a temporary file and published only after a
successful transfer. For example, after setting a `url` source in
`packspec.json`, run `mcmod lock && mcmod build --target client`.
