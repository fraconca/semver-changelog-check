# SemVer Changelog ISO 8601 Check

![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Version](https://img.shields.io/badge/Version-0.3.1-0F766E?style=for-the-badge&logo=semanticrelease&logoColor=white)
![SemVer](https://img.shields.io/badge/SemVer-2.0.0-2563EB?style=for-the-badge&logo=semver&logoColor=white)
![Keep a Changelog](https://img.shields.io/badge/Keep%20a%20Changelog-1.1.0-E05735?style=for-the-badge&logo=keepachangelog&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-F59E0B?style=for-the-badge&logo=opensourceinitiative&logoColor=white)

A small Go CLI that enforces **Semantic Versioning** and
**Keep a Changelog** discipline, with ISO 8601 dates (`YYYY-MM-DD`).

Clear versions, unambiguous dates and changes humans can read. This tool
is the executable companion to those three ideas: it validates your
`CHANGELOG.md`, suggests the next version from what is sitting in
`Unreleased`, promotes `Unreleased` into a dated release section, and
answers SemVer questions (parse, compare, bump) from the command line.

It is also the tool used to release itself: its own
[CHANGELOG.md](CHANGELOG.md) is validated by `svc-check` and every
version section in it was promoted by the `release` command.

## Install

One line, no Go required (macOS and Linux). The installer detects your
OS and architecture, downloads the release binary, verifies its SHA-256
checksum against `checksums.txt` and installs it to `~/.local/bin`
(override with `INSTALL_DIR`):

```bash
curl -fsSL https://raw.githubusercontent.com/fraconca/semver-changelog-check/main/install.sh | sh
```

It installs two names for the same binary:

- `semver-changelog-check`, the full name, with subcommands.
- `svc-check`, the short name, which means "check" on its own.

If `~/.local/bin` is not on your `PATH`, the installer tells you the
line to add to your shell profile.

With Go installed instead:

```bash
go install github.com/fraconca/semver-changelog-check/cmd/semver-changelog-check@latest
```

Note that `go install` puts the binary in `~/go/bin`, which is not on
the default macOS `PATH`, and it does not create the `svc-check` short
name. The one-line installer is the recommended path.

Windows binaries (`.zip`) are on the
[releases page](https://github.com/fraconca/semver-changelog-check/releases).

## Updating

```bash
svc-check update
```

`update` checks the latest GitHub release, downloads the package for
your platform, verifies its SHA-256 checksum (and refuses to install
on a missing or mismatched checksum) and replaces the running binary
in place. The `svc-check` short name keeps working because it points
at the same file.

## Quick start

In a project that already has a changelog:

```bash
$ svc-check
CHANGELOG.md: OK (4 release sections)
```

That is the whole daily workflow: `svc-check` validates
`./CHANGELOG.md`. It also accepts a path and a JSON flag:

```bash
svc-check path/to/CHANGELOG.md
svc-check --json
```

In a project without a changelog yet, the error explains the next
step instead of dumping a raw system message:

```text
$ svc-check
error: no changelog found at CHANGELOG.md

This directory does not have one yet, or you are not at the project root.
Create a starter file with:

  svc-check init

Or point at an existing file:

  svc-check path/to/CHANGELOG.md
```

`init` writes a starter `CHANGELOG.md` in Keep a Changelog format and
refuses to overwrite an existing file:

```bash
svc-check init
svc-check
```

## Commands

Every subcommand works under both names. `svc-check` alone is
`check`; `svc-check next`, `svc-check release` and so on work too.

| Command | What it does |
|---|---|
| `svc-check [path] [--json]` | Validate a changelog (default `./CHANGELOG.md`) |
| `svc-check init [path]` | Create a starter changelog, never overwriting |
| `svc-check [path] [--json]` | Same as `svc-check` |
| `svc-check next [path] [--json]` | Suggest the next version from `Unreleased` |
| `svc-check release [--version X.Y.Z] [--date YYYY-MM-DD] [--dry-run]` | Promote `Unreleased` into a dated release section |
| `svc-check commits [path] [--file subjects.txt] [--json]` | Cross-check Conventional Commits against `Unreleased` |
| `svc-check version <v>` | Parse and normalise a version |
| `svc-check compare <a> <b>` | Print `-1`, `0` or `1` by SemVer precedence |
| `svc-check bump <major\|minor\|patch> <v>` | Print the bumped version |
| `svc-check update` | Self-update to the latest release |
| `svc-check --version` | Print the tool version |

## What `check` validates

- A `# Changelog` title and a leading `## [Unreleased]` section.
- Release headings exactly as `## [X.Y.Z] - YYYY-MM-DD`, with strict
  Semantic Versioning 2.0.0 versions and real ISO 8601 dates. A
  heading missing the brackets, a date like `15/12/2026`, or an
  impossible date like `2026-02-30` are all reported.
- Only the six Keep a Changelog categories: Added, Changed,
  Deprecated, Removed, Fixed, Security.
- No duplicate release versions.
- Releases in newest-first order.
- Compare-tag links, when the file carries them. Links are opt-in: a
  changelog with no version links is valid. Once one exists, every
  section needs one, `[Unreleased]` must compare from the latest
  release to `HEAD`, each release must compare from the previous
  release (the oldest may use a `releases/tag` URL), and all of them
  must point at the same repository. Tags may carry a `v` prefix or
  not, as long as the versions match the headings.

Problems are printed one per line, with line numbers, and the exit
code is non-zero, so it drops straight into CI:

```text
CHANGELOG.md: line 9: release 1.0.0 date "15/12/2026" is not a valid ISO 8601 date (YYYY-MM-DD)
CHANGELOG.md: line 14: unknown category "New stuff"; Keep a Changelog defines: Added, Changed, Deprecated, Removed, Fixed, Security
CHANGELOG.md: line 20: releases out of order: 2.0.0 should come before 1.0.0 (newest first)
```

With `--json`, the same result comes out as structured data:

```bash
svc-check --json
```

## Next-version suggestion

`next` reads the `Unreleased` section and applies the SemVer contract:

| Unreleased contains | Bump |
|---|---|
| Removed or Changed | major (minor before 1.0.0) |
| Added or Deprecated | minor |
| Fixed or Security only | patch |
| Nothing yet, no prior release | suggests `0.1.0` |
| Empty Unreleased | no suggestion |

The suggestion is a starting point for a human decision, not release
automation: only you know whether a change truly breaks your
consumers. `--json` includes the reasoning, so scripts can show why a
version was suggested.

## Cross-checking commits

A changelog entry forgotten is a change shipped unannounced. `commits`
reads Conventional Commit subjects, one per line, and checks that
every user-facing commit has a home in `Unreleased`:

```bash
git log --format=%s v0.3.1..HEAD | svc-check commits
svc-check commits --file subjects.txt --json
```

| Commit | Needs an `Unreleased` entry under |
|---|---|
| `feat` | Added |
| `fix` | Fixed |
| `perf` | Changed |
| `security` | Security |
| any type with `!` | Changed or Removed |
| `docs`, `style`, `refactor`, `test`, `build`, `ci`, `chore`, `revert` | none, internal work |

`security` is not a Conventional Commits type; it is accepted as an
extension because it is the only way to signal the Security category
from a commit. Merge commits are skipped, since Git writes those
subjects, not the author. Malformed subjects and unknown types are
reported with line numbers.

The check is category presence, not one entry per commit, because
entries legitimately group several commits. The reverse direction is
not checked either: an `Unreleased` entry may describe work whose
commits fall outside the range you fed in. Empty input is an error
with the command to produce subjects, never a silent pass.

## Releasing

`release` promotes the `Unreleased` entries into a dated version
section and leaves a fresh empty `Unreleased` above it, preserving the
rest of the file verbatim: prose and entry wording are untouched. When
the file carries compare-tag links, the `[Unreleased]` link is moved
to compare from the new release and the new release gets its own
compare link against the previous one (a `releases/tag` link for the
first release), keeping the repository and tag prefix already in the
file. Without links, none are invented.

```bash
svc-check release --dry-run   # preview, writes nothing
svc-check release             # suggested version, today's date
svc-check release --version 1.0.0 --date 2026-12-16
```

It refuses, with a plain-language explanation, when:

- `Unreleased` is empty (nothing to release),
- the version does not move past the latest release,
- the date is not ISO 8601, or the version carries build metadata,
- the changelog is one that `check` would reject, so a release never
  produces a file the tool itself considers broken.

## Version utilities

```bash
$ svc-check version v1.2.3-rc.1+build.5
1.2.3-rc.1+build.5

$ svc-check compare 1.0.0-alpha 1.0.0
-1

$ svc-check bump minor 1.2.3
1.3.0
```

Parsing is strict SemVer 2.0.0, with an optional leading `v`
normalised away. Precedence follows the specification exactly,
including the prerelease chain
`1.0.0-alpha < 1.0.0-alpha.1 < 1.0.0-beta < 1.0.0-rc.1 < 1.0.0`, and
build metadata is ignored in comparisons. `bump` drops prerelease and
build metadata, as a fresh release should.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | OK |
| 1 | Changelog problems found, or a runtime error |
| 2 | Usage error (unknown command or flag, invalid version) |

## CI usage

This repository is also a reusable GitHub Action wrapping `check`, so a
workflow only needs one step after checkout:

```yaml
- uses: actions/checkout@v4
- uses: fraconca/semver-changelog-check@main
```

Once a release containing the action is published, pinning the action
to that release tag installs the same release of the binary,
checksum-verified, so the check is reproducible; pinned to a branch, it
installs the latest release. Two optional inputs adjust it:

```yaml
- uses: fraconca/semver-changelog-check@main
  with:
    changelog-path: docs/CHANGELOG.md  # default: CHANGELOG.md
    version: v0.3.1                    # default: the pinned tag, else latest
```

`version` accepts a release tag such as `v0.3.1`, or `latest`; anything
else fails with a message saying what to pass instead. The action runs
on Linux and macOS runners, the platforms the installer supports, and
the step fails with exit code 1 listing every problem found, exactly
like `svc-check check` locally.

Outside GitHub Actions, the one-line installer from the Installation
section works in any CI: pin it with `VERSION=v0.3.1` for reproducible
builds, then run `svc-check`.

## Development

No third-party dependencies; the standard library only. Go 1.22 or
newer.

```bash
go test ./...
go vet ./...
go run ./cmd/svc-check   # dogfoods its own CHANGELOG.md
```

Layout:

- `cmd/semver-changelog-check/` — CLI entry point and self-update.
- `internal/semver/` — strict SemVer parsing, precedence and bumping.
- `internal/changelog/` — Keep a Changelog parsing, next-version
  suggestion and release promotion.
- `install.sh`, `scripts/build-release.sh` — one-line installer and
  the five-platform release build (macOS, Linux, Windows).

## License

MIT. See [LICENSE](LICENSE).

## Contact & Questions

[![LinkedIn](https://img.shields.io/badge/LinkedIn-Flavio%20Conca-0A66C2?style=for-the-badge&logo=linkedin&logoColor=white)](https://www.linkedin.com/in/flavio-conca/)
[![X](https://img.shields.io/badge/X-@FraConca-000000?style=for-the-badge&logo=x&logoColor=white)](https://x.com/FraConca)
[![Substack](https://img.shields.io/badge/Substack-Qodaverso-FF6719?style=for-the-badge&logo=substack&logoColor=white)](https://qodaverso.substack.com/)
