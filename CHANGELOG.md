# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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
