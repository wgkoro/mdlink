# Changelog

## [v1.1.0](https://github.com/wgkoro/mdlink/releases/tag/v1.1.0) — 2026-12-30

### Added

- [Batch queries](docs/usage.md#query-several-edited-files) ([#15](https://github.com/wgkoro/mdlink/issues/15)). Run `mdlink batch --root . A.md B.md` to get outgoing links and backlinks for each file, followed by unresolved links in the selected files. All backlink targets share one scan. Output is JSON only.
- [Command overview](https://github.com/wgkoro/mdlink/issues/14). `mdlink --help`, `mdlink -h`, and `mdlink help` list commands and examples without requiring a Markdown root.

### Changed

- [Source locations](https://github.com/wgkoro/mdlink/issues/16). Link diagnostics and unresolved occurrences now include one-based `line` and `column` values. Columns count Unicode code points. The zero-based byte `offset` is unchanged.
- [Fragment diagnostics](https://github.com/wgkoro/mdlink/issues/13). When unsupported target syntax prevents heading validation, `target_syntax` and `target_line` identify the blocking construct separately from the source link. Matching rules and strict exit codes are unchanged.

### Compatibility

The [JSON schema](docs/json-schema-v1.md) remains at version 1. Allow the additional fields in strict JSON decoders and update exact text comparisons for the new diagnostic fields. See the [v1.1.0 release notes](docs/release-notes/v1.1.0.md) for examples.

## [v1.0.0](https://github.com/wgkoro/mdlink/releases/tag/v1.0.0) — 2026-09-22

Initial public release with `outgoing`, `backlinks`, and `unresolved` queries for Markdown links and Wikilinks, JSON output, and strict checks for CI. See the [v1.0.0 release notes](docs/release-notes/v1.0.0.md).
