package changelog

import (
	"strings"
	"testing"
)

const validChangelog = `# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- New export command.

## [1.2.0] - 2026-12-01

### Fixed

- Crash on empty input.

## [1.1.0] - 2026-11-15

### Added

- Initial release.
`

func TestParseValid(t *testing.T) {
	doc := Parse(validChangelog)
	if len(doc.Problems) != 0 {
		t.Fatalf("unexpected problems: %v", doc.Problems)
	}
	if len(doc.Releases) != 3 {
		t.Fatalf("releases = %d, want 3", len(doc.Releases))
	}
	latest, ok := doc.LatestRelease()
	if !ok || latest.String() != "1.2.0" {
		t.Errorf("latest = %v, %v; want 1.2.0", latest, ok)
	}
}

func TestParseProblems(t *testing.T) {
	broken := `# Changes

## 1.0.0 - 15/12/2026

### New stuff

- Something.

## [1.0.0] - 2026-13-40

## [1.0.0] - 2026-12-15

## [2.0.0] - 2026-12-16
`
	doc := Parse(broken)
	joined := ""
	for _, p := range doc.Problems {
		joined += p.Message + "\n"
	}
	for _, want := range []string{
		"missing \"# Changelog\" title",
		"brackets",
		"first section should be ## [Unreleased]",
		"not a valid ISO 8601 date",
		"duplicate release 1.0.0",
		"out of order",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected problem containing %q, got:\n%s", want, joined)
		}
	}
}

func TestSuggestNext(t *testing.T) {
	cases := []struct {
		name       string
		unreleased string
		latest     string
		want       string
	}{
		{"added is minor", "### Added\n\n- X.\n", "1.2.3", "1.3.0"},
		{"fixed is patch", "### Fixed\n\n- X.\n", "1.2.3", "1.2.4"},
		{"removed is major", "### Removed\n\n- X.\n", "1.2.3", "2.0.0"},
		{"removed before 1.0 is minor", "### Removed\n\n- X.\n", "0.4.2", "0.5.0"},
		{"security is patch", "### Security\n\n- X.\n", "1.2.3", "1.2.4"},
	}
	for _, tc := range cases {
		content := "# Changelog\n\n## [Unreleased]\n\n" + tc.unreleased +
			"\n## [" + tc.latest + "] - 2026-12-01\n"
		next, _, ok := Parse(content).SuggestNext()
		if !ok || next.String() != tc.want {
			t.Errorf("%s: next = %v ok=%v, want %s", tc.name, next, ok, tc.want)
		}
	}

	empty := "# Changelog\n\n## [Unreleased]\n\n## [1.0.0] - 2026-12-01\n"
	if _, _, ok := Parse(empty).SuggestNext(); ok {
		t.Errorf("empty Unreleased should not suggest a version")
	}

	first := "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- X.\n"
	next, _, ok := Parse(first).SuggestNext()
	if !ok || next.String() != "0.1.0" {
		t.Errorf("first release = %v ok=%v, want 0.1.0", next, ok)
	}
}
