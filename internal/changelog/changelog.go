// Package changelog parses and validates a CHANGELOG.md written in
// the Keep a Changelog format, with Semantic Versioning releases and
// ISO 8601 dates (YYYY-MM-DD).
package changelog

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/fraconca/semver-changelog-check/internal/semver"
)

// Categories are the six change types defined by Keep a Changelog.
var Categories = []string{"Added", "Changed", "Deprecated", "Removed", "Fixed", "Security"}

// Release is one version section of the changelog.
type Release struct {
	Version    string // "Unreleased" or a semantic version
	Date       string // YYYY-MM-DD, empty for Unreleased
	Line       int
	Categories map[string][]string // category -> entries
}

// Problem is one validation failure, tied to a line when possible.
type Problem struct {
	Line    int    `json:"line,omitempty"`
	Message string `json:"message"`
}

func (p Problem) String() string {
	if p.Line > 0 {
		return fmt.Sprintf("line %d: %s", p.Line, p.Message)
	}
	return p.Message
}

// Document is a parsed changelog.
type Document struct {
	Releases []Release
	Problems []Problem
}

var (
	releaseHeading = regexp.MustCompile(`^## \[([^\]]+)\](?:\s*-\s*(\S+))?\s*$`)
	// A release heading without brackets is a common mistake worth naming.
	bareReleaseHeading = regexp.MustCompile(`^## v?\d+\.\d+\.\d+`)
	categoryHeading    = regexp.MustCompile(`^### (.+?)\s*$`)
)

// Parse reads changelog content and collects structural problems.
// It never fails hard: every issue becomes a Problem with a line number.
func Parse(content string) *Document {
	doc := &Document{}
	lines := strings.Split(content, "\n")

	hasTitle := false
	var current *Release
	currentCategory := ""
	seenVersions := map[string]int{}
	var links []linkDef

	flush := func() {
		if current != nil {
			doc.Releases = append(doc.Releases, *current)
			current = nil
			currentCategory = ""
		}
	}

	for i, raw := range lines {
		lineNo := i + 1
		line := strings.TrimRight(raw, " \t\r")

		switch {
		case line == "# Changelog":
			hasTitle = true

		case releaseHeading.MatchString(line):
			flush()
			m := releaseHeading.FindStringSubmatch(line)
			current = &Release{Version: m[1], Date: m[2], Line: lineNo, Categories: map[string][]string{}}
			if m[1] != "Unreleased" {
				if _, err := semver.Parse(m[1]); err != nil {
					doc.Problems = append(doc.Problems, Problem{lineNo,
						fmt.Sprintf("release %q is not a valid semantic version", m[1])})
				}
				if first, dup := seenVersions[m[1]]; dup {
					doc.Problems = append(doc.Problems, Problem{lineNo,
						fmt.Sprintf("duplicate release %s (first seen on line %d)", m[1], first)})
				}
				seenVersions[m[1]] = lineNo
				if m[2] == "" {
					doc.Problems = append(doc.Problems, Problem{lineNo,
						fmt.Sprintf("release %s has no date; use ## [%s] - YYYY-MM-DD", m[1], m[1])})
				} else if _, err := time.Parse("2006-01-02", m[2]); err != nil {
					doc.Problems = append(doc.Problems, Problem{lineNo,
						fmt.Sprintf("release %s date %q is not a valid ISO 8601 date (YYYY-MM-DD)", m[1], m[2])})
				}
			} else if m[2] != "" {
				doc.Problems = append(doc.Problems, Problem{lineNo,
					"Unreleased section should not carry a date"})
			}

		case bareReleaseHeading.MatchString(line):
			doc.Problems = append(doc.Problems, Problem{lineNo,
				"release heading should use brackets: ## [1.2.3] - YYYY-MM-DD"})

		case categoryHeading.MatchString(line):
			name := categoryHeading.FindStringSubmatch(line)[1]
			if current == nil {
				doc.Problems = append(doc.Problems, Problem{lineNo,
					fmt.Sprintf("category %q appears before any release heading", name)})
				continue
			}
			if !contains(Categories, name) {
				doc.Problems = append(doc.Problems, Problem{lineNo,
					fmt.Sprintf("unknown category %q; Keep a Changelog defines: %s", name, strings.Join(Categories, ", "))})
				currentCategory = ""
				continue
			}
			currentCategory = name
			if _, ok := current.Categories[name]; !ok {
				current.Categories[name] = nil
			}

		case strings.HasPrefix(line, "- ") && current != nil && currentCategory != "":
			entry := strings.TrimSpace(strings.TrimPrefix(line, "- "))
			current.Categories[currentCategory] = append(current.Categories[currentCategory], entry)

		case linkDefLine.MatchString(line):
			m := linkDefLine.FindStringSubmatch(line)
			links = append(links, linkDef{label: m[1], url: m[2], line: lineNo})
		}
	}
	flush()

	if !hasTitle {
		doc.Problems = append(doc.Problems, Problem{0, "missing \"# Changelog\" title"})
	}
	if len(doc.Releases) == 0 {
		doc.Problems = append(doc.Problems, Problem{0, "no release sections found; expected at least ## [Unreleased]"})
	} else if doc.Releases[0].Version != "Unreleased" {
		doc.Problems = append(doc.Problems, Problem{doc.Releases[0].Line,
			"first section should be ## [Unreleased], so pending changes have a home"})
	}

	// Releases must be in descending version order, newest first.
	var versions []semver.Version
	var versionLines []int
	for _, r := range doc.Releases {
		if v, err := semver.Parse(r.Version); err == nil {
			versions = append(versions, v)
			versionLines = append(versionLines, r.Line)
		}
	}
	for i := 1; i < len(versions); i++ {
		if semver.Compare(versions[i-1], versions[i]) <= 0 {
			doc.Problems = append(doc.Problems, Problem{versionLines[i],
				fmt.Sprintf("releases out of order: %s should come before %s (newest first)",
					versions[i], versions[i-1])})
		}
	}

	validateLinks(doc, links)

	sort.SliceStable(doc.Problems, func(i, j int) bool {
		return doc.Problems[i].Line < doc.Problems[j].Line
	})
	return doc
}

func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

// LatestRelease returns the newest released version, if any.
func (d *Document) LatestRelease() (semver.Version, bool) {
	for _, r := range d.Releases {
		if v, err := semver.Parse(r.Version); err == nil {
			return v, true
		}
	}
	return semver.Version{}, false
}

// SuggestNext proposes the next version from the Unreleased section:
// Removed or Changed entries mean a major bump (minor before 1.0.0,
// following the SemVer rule for initial development), Added means
// minor, and Fixed or Security alone means patch. The second return
// value explains the suggestion; ok is false when Unreleased is empty.
func (d *Document) SuggestNext() (next semver.Version, reason string, ok bool) {
	var unreleased *Release
	for i := range d.Releases {
		if d.Releases[i].Version == "Unreleased" {
			unreleased = &d.Releases[i]
			break
		}
	}
	if unreleased == nil {
		return semver.Version{}, "no Unreleased section", false
	}
	has := func(cat string) bool { return len(unreleased.Categories[cat]) > 0 }
	if !has("Added") && !has("Changed") && !has("Deprecated") &&
		!has("Removed") && !has("Fixed") && !has("Security") {
		return semver.Version{}, "Unreleased section is empty", false
	}

	latest, hasLatest := d.LatestRelease()
	if !hasLatest {
		return semver.Version{Major: 0, Minor: 1, Patch: 0},
			"first release: start at 0.1.0 and move to 1.0.0 when the public API is stable", true
	}

	kind := "patch"
	reason = "only Fixed/Security entries: patch bump"
	switch {
	case has("Removed") || has("Changed"):
		if latest.Major == 0 {
			kind = "minor"
			reason = "Removed/Changed entries before 1.0.0: minor bump (anything may change in initial development)"
		} else {
			kind = "major"
			reason = "Removed/Changed entries can break consumers: major bump"
		}
	case has("Added") || has("Deprecated"):
		kind = "minor"
		reason = "Added/Deprecated entries are backward compatible: minor bump"
	}
	next, _ = latest.Bump(kind)
	return next, reason, true
}
