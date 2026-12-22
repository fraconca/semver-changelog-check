package changelog

import (
	"strings"
	"testing"
)

const changelogWithLinks = `# Changelog

## [Unreleased]

### Added

- New export command.

## [1.2.0] - 2026-12-01

### Fixed

- Crash on empty input.

## [1.1.0] - 2026-11-15

### Added

- Initial release.

[Unreleased]: https://github.com/example/project/compare/v1.2.0...HEAD
[1.2.0]: https://github.com/example/project/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/example/project/releases/tag/v1.1.0
`

func problemsJoined(content string) string {
	joined := ""
	for _, p := range Parse(content).Problems {
		joined += p.Message + "\n"
	}
	return joined
}

func TestParseValidLinks(t *testing.T) {
	if doc := Parse(changelogWithLinks); len(doc.Problems) != 0 {
		t.Fatalf("unexpected problems: %v", doc.Problems)
	}
	// No version links at all stays valid: links are opt-in.
	if doc := Parse(validChangelog); len(doc.Problems) != 0 {
		t.Fatalf("link-free changelog should stay valid: %v", doc.Problems)
	}
	// Tags without the "v" prefix are equally fine.
	noPrefix := strings.ReplaceAll(changelogWithLinks, "/v1.", "/1.")
	noPrefix = strings.ReplaceAll(noPrefix, "...v1.", "...1.")
	if doc := Parse(noPrefix); len(doc.Problems) != 0 {
		t.Fatalf("prefix-free tags should be valid: %v", doc.Problems)
	}
}

func TestParseLinkProblems(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    string
	}{
		{
			"stale unreleased link",
			strings.Replace(changelogWithLinks, "compare/v1.2.0...HEAD", "compare/v1.1.0...HEAD", 1),
			"link [Unreleased] should compare from the latest release 1.2.0",
		},
		{
			"compare skips previous release",
			strings.Replace(changelogWithLinks, "compare/v1.1.0...v1.2.0", "compare/v1.0.0...v1.2.0", 1),
			"link [1.2.0] should compare from the previous release 1.1.0",
		},
		{
			"missing link once one exists",
			strings.Replace(changelogWithLinks, "[1.1.0]: https://github.com/example/project/releases/tag/v1.1.0\n", "", 1),
			"section [1.1.0] has no link definition",
		},
		{
			"orphan link",
			changelogWithLinks + "[9.9.9]: https://github.com/example/project/releases/tag/v9.9.9\n",
			"link [9.9.9] has no matching section",
		},
		{
			"duplicate link",
			changelogWithLinks + "[1.2.0]: https://github.com/example/project/compare/v1.1.0...v1.2.0\n",
			"duplicate link for [1.2.0]",
		},
		{
			"link points at another repository",
			strings.Replace(changelogWithLinks, "example/project/releases", "example/other/releases", 1),
			"points at https://github.com/example/other",
		},
		{
			"label with v prefix",
			strings.Replace(changelogWithLinks, "[1.2.0]:", "[v1.2.0]:", 1),
			"link label [v1.2.0] should match the section heading [1.2.0]",
		},
		{
			"not a compare or tag URL",
			strings.Replace(changelogWithLinks, "https://github.com/example/project/releases/tag/v1.1.0", "https://example.com/notes", 1),
			"should be a compare or release-tag URL",
		},
	}
	for _, tc := range cases {
		if joined := problemsJoined(tc.content); !strings.Contains(joined, tc.want) {
			t.Errorf("%s: expected problem containing %q, got:\n%s", tc.name, tc.want, joined)
		}
	}
}

func TestPromoteUpdatesLinks(t *testing.T) {
	got, err := PromoteUnreleased(changelogWithLinks, mustParse(t, "1.3.0"), "2026-12-15")
	if err != nil {
		t.Fatalf("PromoteUnreleased: %v", err)
	}
	for _, want := range []string{
		"[Unreleased]: https://github.com/example/project/compare/v1.3.0...HEAD\n",
		"[1.3.0]: https://github.com/example/project/compare/v1.2.0...v1.3.0\n",
		"[1.2.0]: https://github.com/example/project/compare/v1.1.0...v1.2.0\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q in:\n%s", want, got)
		}
	}
	if doc := Parse(got); len(doc.Problems) != 0 {
		t.Errorf("promoted changelog should pass check, got %v", doc.Problems)
	}
}

func TestPromoteFirstReleaseLink(t *testing.T) {
	content := "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- First feature.\n\n" +
		"[Unreleased]: https://github.com/example/project/compare/HEAD...HEAD\n"
	got, err := PromoteUnreleased(content, mustParse(t, "0.1.0"), "2026-12-15")
	if err != nil {
		t.Fatalf("PromoteUnreleased: %v", err)
	}
	for _, want := range []string{
		"[Unreleased]: https://github.com/example/project/compare/0.1.0...HEAD\n",
		"[0.1.0]: https://github.com/example/project/releases/tag/0.1.0\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q in:\n%s", want, got)
		}
	}
	if doc := Parse(got); len(doc.Problems) != 0 {
		t.Errorf("promoted changelog should pass check, got %v", doc.Problems)
	}
}

func TestPromoteRefusesBrokenLinks(t *testing.T) {
	broken := strings.Replace(changelogWithLinks, "compare/v1.2.0...HEAD", "compare/v1.1.0...HEAD", 1)
	if _, err := PromoteUnreleased(broken, mustParse(t, "1.3.0"), "2026-12-15"); err == nil ||
		!strings.Contains(err.Error(), "not valid") {
		t.Errorf("broken links should block release, err = %v", err)
	}
}
