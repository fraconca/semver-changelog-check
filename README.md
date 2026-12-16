![semver-changelog-check](assets/cover.jpg)

# semver-changelog-check

![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Version](https://img.shields.io/badge/Version-0.2.0-0F766E?style=for-the-badge&logo=semanticrelease&logoColor=white)
![SemVer](https://img.shields.io/badge/SemVer-2.0.0-2563EB?style=for-the-badge&logo=semver&logoColor=white)
![Keep a Changelog](https://img.shields.io/badge/Keep%20a%20Changelog-1.1.0-E05735?style=for-the-badge&logo=keepachangelog&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-F59E0B?style=for-the-badge&logo=opensourceinitiative&logoColor=white)

A small Go CLI that enforces **Semantic Versioning** and
**Keep a Changelog** discipline, with ISO 8601 dates (`YYYY-MM-DD`).

Clear versions, unambiguous dates and changes humans can read. This tool
is the executable companion to those three ideas: it validates your
`CHANGELOG.md`, checks version precedence and suggests the next version
from what is sitting in `Unreleased`.

## Install

One line, no Go required (macOS and Linux). The installer detects your
OS and architecture, downloads the release binary, verifies its SHA-256
checksum and installs it to `~/.local/bin`:

```bash
curl -fsSL https://raw.githubusercontent.com/fraconca/semver-changelog-check/main/install.sh | sh
```

With Go installed:

```bash
go install github.com/fraconca/semver-changelog-check/cmd/semver-changelog-check@latest
```

Windows binaries are on the releases page. To update later:

```bash
semver-changelog-check update
```

## Usage

### Quick reference

```bash
semver-changelog-check check              # validate ./CHANGELOG.md
semver-changelog-check check --json       # same, as JSON for CI
semver-changelog-check next               # suggest next version from Unreleased
semver-changelog-check release --dry-run  # preview moving Unreleased to a release
semver-changelog-check release            # do it, with the suggested version
semver-changelog-check version v1.2.3-rc.1+build.5
semver-changelog-check compare 1.0.0-alpha 1.0.0
semver-changelog-check bump minor 1.2.3
```

`check` exits non-zero and prints one problem per line, with line
numbers, when the changelog breaks the format:

```text
CHANGELOG.md: line 9: release 1.0.0 date "15/12/2026" is not a valid ISO 8601 date (YYYY-MM-DD)
CHANGELOG.md: line 14: unknown category "New stuff"; Keep a Changelog defines: Added, Changed, Deprecated, Removed, Fixed, Security
CHANGELOG.md: line 20: releases out of order: 2.0.0 should come before 1.0.0 (newest first)
```

### Step-by-step workflow

1. **Validate your changelog locally** as you write entries under `## [Unreleased]`:

   ```bash
   semver-changelog-check check
   ```

   Fix any formatting, date, category, or ordering issues reported with exact line numbers before committing.

2. **Automate validation in CI** using `--json` so pipelines can parse failures cleanly and block malformed changelogs:

   ```bash
   semver-changelog-check check --json
   ```

3. **Preview the next version** based on what is currently in `## [Unreleased]`:

   ```bash
   semver-changelog-check next
   ```

   Use this to sanity-check whether your unreleased `Added`, `Changed`, `Removed`, or `Fixed` items warrant a `patch`, `minor`, or `major` bump.

4. **Dry-run the release** to inspect the exact diff before modifying `CHANGELOG.md`:

   ```bash
   semver-changelog-check release --dry-run
   ```

5. **Promote `Unreleased` into a dated release** once you are happy with the preview:

   ```bash
   semver-changelog-check release
   ```

   Override the suggested version or today's date when needed with `--version` and `--date YYYY-MM-DD`.

6. **Use the SemVer utilities in scripts** whenever you need to parse, compare, or bump version strings without extra tooling:

   ```bash
   semver-changelog-check version v1.2.3-rc.1+build.5
   semver-changelog-check compare 1.0.0-alpha 1.0.0
   semver-changelog-check bump minor 1.2.3
   ```

## What it validates

- `# Changelog` title and a leading `## [Unreleased]` section.
- Release headings as `## [X.Y.Z] - YYYY-MM-DD`, with strict SemVer
  versions and real ISO 8601 dates.
- Only the six Keep a Changelog categories: Added, Changed, Deprecated,
  Removed, Fixed, Security.
- No duplicate releases, newest version first.
- SemVer precedence exactly as specified, including the prerelease
  chain `1.0.0-alpha < 1.0.0-alpha.1 < 1.0.0-beta < 1.0.0-rc.1 < 1.0.0`
  and build metadata ignored in comparisons.

## Next-version suggestion

`next` reads the `Unreleased` section and applies the SemVer contract:

| Unreleased contains | Bump |
|---|---|
| Removed or Changed | major (minor before 1.0.0) |
| Added or Deprecated | minor |
| Fixed or Security only | patch |

The suggestion is a starting point for a human decision, not a release
automation: only you know whether a change truly breaks your consumers.

## Releasing

`release` promotes the `Unreleased` section into a dated version
section and leaves a fresh empty `Unreleased` above it, preserving the
rest of the file verbatim. Without flags it uses the `next` suggestion
and today's date; `--version` and `--date YYYY-MM-DD` override both,
and `--dry-run` prints the result instead of writing. It refuses an
empty `Unreleased`, a version that does not move past the latest
release, and a changelog that `check` would reject, so a release never
produces a file the tool itself considers broken.

## Development

No third-party dependencies. Go 1.22 or newer.

```bash
go test ./...
go vet ./...
go run ./cmd/semver-changelog-check check   # dogfoods its own CHANGELOG.md
```

## Roadmap

- Compare-tag links validation (`[1.2.0]: https://.../compare/...`).
- Conventional Commits cross-check against changelog entries.
- Reusable GitHub Action wrapping `check`.

## License

MIT. See [LICENSE](LICENSE).

## Contact & Questions

[!(https://img.shields.io/badge/X-@FraConca-000000?style=for-the-badge&logo=x&logoColor=white)](https://x.com/FraConca)
[![LinkedIn](https://img.shields.io/badge/LinkedIn-Flavio%20Conca-0A66C2?style=for-the-badge&logo=linkedin&logoColor=white)](https://www.linkedin.com/in/flavio-conca/)