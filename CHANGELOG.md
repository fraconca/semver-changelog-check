# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Reusable GitHub Action (`action.yml`) wrapping `check`: one
  `uses:` step after checkout validates the changelog, installing the
  checksum-verified binary release matching the pinned tag, or the
  latest release when pinned to a branch. Optional `changelog-path`
  and `version` inputs; an invalid `version` fails saying what to
  pass instead. Linux and macOS runners.
- `commits` command cross-checking Conventional Commit subjects
  (stdin or `--file`, `--json` supported) against the `Unreleased`
  section: `feat` needs an Added entry, `fix` a Fixed one, `perf` a
  Changed one, `security` a Security one, and a breaking `!` commit
  a Changed or Removed announcement. Internal types need no entry,
  merge commits are skipped, malformed subjects and unknown types
  are reported with line numbers, and empty input errors with the
  `git log` command to produce subjects instead of passing silently.
- Compare-tag link validation in `check`: when a changelog carries
  version links, every section must have one, `Unreleased` must
  compare from the latest release to `HEAD`, and each release must
  compare from the previous one. `release` now moves the
  `Unreleased` link and generates the new release link, preserving
  the repository and tag prefix already in the file. Changelogs
  without links stay valid and untouched.

## [0.3.1] - 2026-12-16

### Fixed

- `update` now creates the `svc-check` short name when it is missing, so updating an older install gains it too.

## [0.3.0] - 2026-12-16

### Added

- Short name `svc-check`, installed as a symlink, which runs `check` on its own.
- `init` command creating a starter CHANGELOG.md, and a friendly message with next steps when no changelog is found instead of a raw OS error.

### Fixed

- `update` no longer uses the rate-limited GitHub API to find the latest release.

## [0.2.0] - 2026-12-15

### Added

- One-line `install.sh`, prebuilt release binaries for five platforms with SHA-256 checksums, and a self-update command, `semver-changelog-check update`.

- `release` command promoting the Unreleased section into a dated
  version section, with `--version`, `--date` and `--dry-run` flags.
  It defaults to the `next` suggestion and today's date, preserves the
  rest of the file verbatim, and refuses an empty Unreleased, a
  version that does not move past the latest release, or a changelog
  that `check` would reject.

## [0.1.0] - 2026-12-15

### Added

- `check` command validating a Keep a Changelog `CHANGELOG.md`: title,
  Unreleased section, bracketed SemVer release headings, ISO 8601 dates,
  the six standard categories, duplicates and newest-first order, with
  line numbers and a `--json` mode for CI.
- `next` command suggesting the next version from the Unreleased
  section, following the SemVer contract for Removed/Changed, Added and
  Fixed/Security entries.
- `version`, `compare` and `bump` commands for strict Semantic
  Versioning parsing, precedence and arithmetic, including prerelease
  ordering and build metadata handling.
- Unit tests for the semver.org precedence chain, invalid versions,
  changelog problems and next-version suggestions.

[Unreleased]: https://github.com/fraconca/semver-changelog-check/compare/v0.3.1...HEAD
[0.3.1]: https://github.com/fraconca/semver-changelog-check/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/fraconca/semver-changelog-check/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/fraconca/semver-changelog-check/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/fraconca/semver-changelog-check/releases/tag/v0.1.0
