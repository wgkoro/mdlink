# mdlink

mdlink is a read-only CLI for exploring Markdown links and Wikilinks. It reads files directly, so you can run it in any Markdown directory without setting up an index, database, or background service.

```sh
mdlink outgoing --root . architecture.md   # What does this file link to?
mdlink backlinks --root . architecture.md  # Which files link here?
mdlink unresolved --root . --strict        # Fail CI on link diagnostics
mdlink batch --root . README.md design.md  # Run all three queries in one scan
```

Run `mdlink --help`, `mdlink -h`, or `mdlink help` to list commands, even outside a Markdown directory. Use `mdlink batch --help` for command options.

## Installation

Download the archive from the [latest release](https://github.com/wgkoro/mdlink/releases/latest), then place the binary for your OS and CPU on your PATH as `mdlink`. You do not need Go installed to run it.

The release archive includes binaries for all four platforms. `<version>` below is the release tag:

| Platform | Binary |
| --- | --- |
| macOS / Apple Silicon | `mdlink-<version>-darwin-arm64` |
| macOS / Intel | `mdlink-<version>-darwin-amd64` |
| Linux / x86_64 | `mdlink-<version>-linux-amd64` |
| Linux / ARM64 | `mdlink-<version>-linux-arm64` |

On macOS with Apple Silicon, download the archive and its matching `.sha256` file into an empty directory. Verify the checksum before extracting the archive.

```sh
shasum -a 256 -c mdlink-*.tar.gz.sha256 &&
  tar -xzf mdlink-*.tar.gz &&
  mkdir -p "$HOME/.local/bin" &&
  install -m 755 mdlink-*-darwin-arm64 "$HOME/.local/bin/mdlink"
export PATH="$HOME/.local/bin:$PATH"
mdlink version
```

To keep the command available in future shell sessions, add `$HOME/.local/bin` to your shell's PATH configuration.

The v1.1.0 release includes two verification reports. `verification-local.json` records the published archive hash and macOS arm64 checks. `verification-linux-amd64.json` records the Linux amd64 build and checks. Both list hashes for all four binaries.

### Build from source

Install the Go version specified in [go.mod](go.mod), then run the following from the root of your cloned repository. The first build downloads the required Go modules.

```sh
go build -o mdlink ./cmd/mdlink
./mdlink version
```

A regular source build reports its version as `dev`. Place the binary on your PATH to use the examples below.

## Quick start

Create two Markdown files in a temporary directory:

```sh
demo=$(mktemp -d)
printf '# Alpha\n\n[[Beta]]\n[Beta](Beta.md)\n' > "$demo/Alpha.md"
printf '# Beta\n' > "$demo/Beta.md"

mdlink outgoing --root "$demo" --counts Alpha.md
# 2<TAB>Beta.md

mdlink backlinks --root "$demo" --counts Beta.md
# 2<TAB>Alpha.md

mdlink unresolved --root "$demo" --strict
# No output; exit code 0
```

`--counts` reports link occurrences. A Wikilink and a Markdown link to the same file each count as one occurrence. `<TAB>` represents a tab character.

### Check several changed files

```sh
mdlink batch --root "$demo" --check-fragments Alpha.md Beta.md
```

`batch` builds one file catalog and scans Markdown sources once for all requested backlinks. Pass exact root-relative `.md` paths after the options. The command removes duplicate paths and sorts the rest.

The JSON `queries` array contains five responses in this order:

1. Outgoing links from `Alpha.md` and backlinks to `Alpha.md`.
2. Outgoing links from `Beta.md` and backlinks to `Beta.md`.
3. Unresolved links in the two selected files.

Each query includes its own results and diagnostics, even when empty. Backlinks include links from **all** scanned files. Only the unresolved query checks fragments, which may require additional reads of target files. See [batch usage](docs/usage.md#query-several-edited-files).

## Usage

Place options before file names. For `outgoing` and `backlinks`, use a root-relative path or a name that identifies one file. A backlink target can also be an image or other attachment.

Choose the directory with `--root DIR`. If omitted, mdlink uses `MDLINK_ROOT`, then searches upward for the nearest directory containing `.obsidian/`. If neither is available, pass `--root .` to scan the current directory.

### Locate a broken link

Add a missing link to the quick start example:

```sh
printf 'Intro\n猫 [[Missing]]\n' > "$demo/Example.md"
mdlink unresolved --root "$demo" --source Example.md
```

The command prints `Missing` to stdout and the following diagnostic to stderr:

```text
unresolved-link: "Example.md" phase=source offset=10 line=2 column=3 raw_target="Missing"
diagnostics: 1
```

The first `[` is on line 2, column 3. Lines and columns start at 1, and columns count Unicode code points. The byte offset starts at 0. JSON includes the same positions on link diagnostics and in `unresolved.results[].sources[]`.

### Find what blocks a fragment check

A link to an existing heading can produce `unsupported-fragment` if another heading in the same file contains unsupported syntax. Try this in the temporary directory from the quick start:

```sh
printf '[[Beta#Known]]\n' > "$demo/Source.md"
printf '# <em>Alpha</em>\n# Known\n' > "$demo/Beta.md"
mdlink unresolved --root "$demo" --source Source.md --check-fragments
```

The diagnostic identifies two locations:

- `line=1 column=1` points to the link in `Source.md`.
- `target="Beta.md"`, `target_syntax="raw-html"`, and `target_line=1` point to the HTML that prevents heading validation, even though `# Known` appears on line 2.

### Check unresolved links in CI

After installing `mdlink` in your CI environment, run:

```sh
mdlink unresolved --root docs --strict --format json
```

`--strict` covers **all diagnostics**, including unresolved links, skipped symlinks, and read failures.

| Exit code | Meaning |
| --- | --- |
| 0 | Success. Without `--strict`, diagnostics alone do not change the exit code. |
| 1 | Runtime error, such as an I/O, traversal, or output failure |
| 2 | Input error, such as an invalid argument, root, or target |
| 3 | Diagnostics were reported with `--strict`; results are still returned |

For single queries, `--format json` includes counts and diagnostics in one response. `batch` always returns JSON. See the [JSON contract](docs/json-schema-v1.md) for field definitions and the [CLI reference](docs/usage.md) for options and source selection.

## Exclude files with .mdlinkignore

mdlink applies `.gitignore` rules by default. To exclude files from mdlink while keeping them in Git, add a `.mdlinkignore` file at the root:

```gitignore
archive/
templates/
generated.md
```

Excluded files are also removed from link resolution candidates, so links to them become unresolved. `.mdlinkignore` remains active even with `--no-gitignore`. See the [exclusion rules](docs/limitations.md#mdlinkignore-scope) for scope and re-inclusion behavior.

## Supported links

| Syntax | Behavior |
| --- | --- |
| `[text](file.md)` / `![alt](image.png)` | Resolved to the destination file |
| Reference links such as `[text][ref]` | Resolved using single-line definitions within the same file |
| `[[Note]]` / `[[Note\|label]]` / `![[Note]]` | Resolved to the destination file |
| `[[Note#Heading]]` / `[[Note#^block-id]]` | Resolved to the destination file; add `--check-fragments` to validate the heading or block ID |
| External URLs and links in code, HTML comments, or `%%...%%` comments | Ignored |

mdlink supports the syntax and resolution rules described in [scope and limitations](docs/limitations.md). It does not implement all CommonMark syntax or validate Markdown `#anchor` targets.

## Limitations

- Symlinks are skipped and reported by default. Check diagnostics before treating an empty result as a complete scan.
- File names are case-sensitive. mdlink reports ambiguous names and does not resolve frontmatter aliases.

## Documentation

- [CLI reference](docs/usage.md): all options, source selection, output, and fragment validation
- [Scope and limitations](docs/limitations.md)
- [JSON schema v1](docs/json-schema-v1.md)
- [Development](docs/development.md): prerequisites, checks, and contributing
- [Release procedure](docs/releasing.md): packaging, publication, and downloaded-asset verification
- [Performance](docs/performance/README.md): release-build measurements and benchmark commands
- [Changelog](CHANGELOG.md): changes by version
- [v1.1.0 release notes](docs/release-notes/v1.1.0.md)
- [Releases](https://github.com/wgkoro/mdlink/releases)

If you are reading the bundled README, open repository-only links such as the changelog and development guides in the [source repository](https://github.com/wgkoro/mdlink) at the commit shown by `mdlink version`.

## License

[MIT License](LICENSE). See [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES.md) for notices covering the Go runtime, standard library, and dependencies.
