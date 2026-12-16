package changelog

import (
	"strings"
	"testing"

	"github.com/fraconca/semver-changelog-check/internal/semver"
)

func mustParse(t *testing.T, s string) semver.Version {
	t.Helper()
	v, err := semver.Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q): %v", s, err)
	}
	return v
}

func TestPromoteUnreleased(t *testing.T) {
	got, err := PromoteUnreleased(validChangelog, mustParse(t, "1.3.0"), "2026-12-15")
	if err != nil {
		t.Fatalf("PromoteUnreleased: %v", err)
	}
	want := `# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.3.0] - 2026-12-15

### Added

- New export command.

## [1.2.0] - 2026-12-01

### Fixed

- Crash on empty input.

## [1.1.0] - 2026-11-15

### Added

- Initial release.
`
	if got != want {
		t.Errorf("promoted changelog mismatch:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
	if doc := Parse(got); len(doc.Problems) != 0 {
		t.Errorf("promoted changelog should pass check, got %v", doc.Problems)
	}
}

func TestPromoteUnreleasedFirstRelease(t *testing.T) {
	content := "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- First feature.\n"
	got, err := PromoteUnreleased(content, mustParse(t, "0.1.0"), "2026-12-15")
	if err != nil {
		t.Fatalf("PromoteUnreleased: %v", err)
	}
	for _, want := range []string{
		"## [Unreleased]\n\n## [0.1.0] - 2026-12-15\n",
		"- First feature.\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q in:\n%s", want, got)
		}
	}
	if doc := Parse(got); len(doc.Problems) != 0 {
		t.Errorf("promoted changelog should pass check, got %v", doc.Problems)
	}
}

func TestPromoteUnreleasedRefusals(t *testing.T) {
	empty := "# Changelog\n\n## [Unreleased]\n\n## [1.0.0] - 2026-12-01\n"
	cases := []struct {
		name    string
		content string
		version string
		date    string
		wantErr string
	}{
		{"empty unreleased", empty, "1.1.0", "2026-12-15", "empty"},
		{"version not after latest", validChangelog, "1.2.0", "2026-12-15", "does not come after"},
		{"version below latest", validChangelog, "1.1.0", "2026-12-15", "does not come after"},
		{"non ISO date", validChangelog, "1.3.0", "15/12/2026", "ISO 8601"},
		{"impossible date", validChangelog, "1.3.0", "2026-02-30", "ISO 8601"},
		{"build metadata", validChangelog, "1.3.0+build.5", "2026-12-15", "build metadata"},
		{"invalid changelog", "# Changes\n\n## [Unreleased]\n\n### Added\n\n- X.\n", "1.0.0", "2026-12-15", "not valid"},
	}
	for _, tc := range cases {
		_, err := PromoteUnreleased(tc.content, mustParse(t, tc.version), tc.date)
		if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
			t.Errorf("%s: err = %v, want containing %q", tc.name, err, tc.wantErr)
		}
	}
}
