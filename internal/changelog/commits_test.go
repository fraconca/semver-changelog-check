package changelog

import (
	"strings"
	"testing"
)

const crossCheckDoc = `# Changelog

## [Unreleased]

### Added

- Something new.

## [0.1.0] - 2026-12-15

### Added

- First release.
`

func TestParseCommits(t *testing.T) {
	commits, problems := ParseCommits(strings.Join([]string{
		"feat(cli): add commits command",
		"fix!: drop the old flag",
		"",
		"Merge pull request #12 from fraconca/feat/x",
		"just a message",
		"feature: wrong type name",
		"docs: update README",
	}, "\n"))
	if len(commits) != 3 {
		t.Fatalf("expected 3 commits, got %d: %+v", len(commits), commits)
	}
	if commits[0].Type != "feat" || commits[0].Scope != "cli" || commits[0].Breaking {
		t.Errorf("first commit parsed wrong: %+v", commits[0])
	}
	if !commits[1].Breaking || commits[1].Type != "fix" {
		t.Errorf("breaking commit parsed wrong: %+v", commits[1])
	}
	if len(problems) != 2 {
		t.Fatalf("expected 2 problems, got %v", problems)
	}
	if problems[0].Line != 5 || !strings.Contains(problems[0].Message, "not a Conventional Commit") {
		t.Errorf("malformed line problem wrong: %v", problems[0])
	}
	if problems[1].Line != 6 || !strings.Contains(problems[1].Message, "unknown type") {
		t.Errorf("unknown type problem wrong: %v", problems[1])
	}
}

func TestCrossCheckCommits(t *testing.T) {
	doc := Parse(crossCheckDoc)
	cases := []struct {
		name     string
		subjects string
		want     int
		mention  string
	}{
		{"feat covered by Added", "feat: new thing", 0, ""},
		{"internal types need no entry", "docs: readme\nchore: tidy\nrefactor: split file\nci: cache", 0, ""},
		{"fix without Fixed", "fix: repair crash", 1, "no Fixed entry"},
		{"perf without Changed", "perf: faster parse", 1, "no Changed entry"},
		{"security without Security", "security: patch hole", 1, "no Security entry"},
		{"breaking feat with only Added", "feat!: replace API", 1, "breaking commit"},
		{"repeated category reported once", "fix: one\nfix: two", 1, "no Fixed entry"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			commits, parseProblems := ParseCommits(tc.subjects)
			if len(parseProblems) > 0 {
				t.Fatalf("unexpected parse problems: %v", parseProblems)
			}
			problems := doc.CrossCheckCommits(commits)
			if len(problems) != tc.want {
				t.Fatalf("expected %d problems, got %v", tc.want, problems)
			}
			if tc.mention != "" && !strings.Contains(problems[0].Message, tc.mention) {
				t.Errorf("problem should mention %q: %v", tc.mention, problems[0])
			}
		})
	}
}

func TestCrossCheckBreakingCoveredByRemoved(t *testing.T) {
	doc := Parse("# Changelog\n\n## [Unreleased]\n\n### Removed\n\n- Old API.\n")
	commits, _ := ParseCommits("feat!: replace API")
	// Added is still missing for the feat itself, but the breaking
	// announcement is covered by Removed.
	problems := doc.CrossCheckCommits(commits)
	if len(problems) != 1 || !strings.Contains(problems[0].Message, "no Added entry") {
		t.Fatalf("expected only the Added problem, got %v", problems)
	}
}

func TestCrossCheckNoUnreleased(t *testing.T) {
	doc := Parse("# Changelog\n\n## [0.1.0] - 2026-12-15\n\n### Added\n\n- First.\n")
	commits, _ := ParseCommits("feat: new thing")
	problems := doc.CrossCheckCommits(commits)
	if len(problems) != 1 || !strings.Contains(problems[0].Message, "no Unreleased") {
		t.Fatalf("expected no-Unreleased problem, got %v", problems)
	}
}
