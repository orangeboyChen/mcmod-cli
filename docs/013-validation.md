<!-- File: docs/013-validation.md; Created: 2026-09-04; Description: Validation rules. -->
# Validation

`mcmod validate` checks required fields, supported loaders and scopes,
normalized keys, source-specific fields, lock integrity, and release index
uniqueness. Resolved IDs, file names, hashes, and resolver-produced URLs belong in locks.
The exception is `source.type: "url"`, which requires a user-supplied absolute
HTTP or HTTPS mod address in `packspec.json`. For example, set
`"source":{"type":"url","url":"https://example.org/mod.jar"}` in a mod
entry, then run `mcmod validate` before `mcmod lock`.

Run `mcmod build --target server` to check the selected archives and their
dependency versions. `mcmod validate` only checks configuration data. See
[Metadata parsing](012-metadata-parsing.md) for limits and warning behavior.
