package changelog

import (
	"fmt"
	"strings"
	"time"

	"github.com/fraconca/semver-changelog-check/internal/semver"
)

// PromoteUnreleased turns the Unreleased section into a dated release
// section and leaves a fresh empty Unreleased above it, which is the
// manual edit every Keep a Changelog release starts with.
//
// The rest of the document is preserved verbatim: only the two
// headings are inserted, so hand-written prose and entry wording
// survive untouched. When the changelog carries compare-tag links,
// the Unreleased link is moved to the new release and the new
// release gets its own link; without links, none are invented.
//
// It refuses to guess when the document is already invalid, when
// Unreleased has no entries, or when version does not move past the
// latest release, because each of those would produce a changelog
// that check would then reject.
func PromoteUnreleased(content string, version semver.Version, date string) (string, error) {
	if version.Build != "" {
		return "", fmt.Errorf("release version %s carries build metadata; Keep a Changelog headings use the plain version", version)
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return "", fmt.Errorf("date %q is not a valid ISO 8601 date (YYYY-MM-DD)", date)
	}

	doc := Parse(content)
	if len(doc.Problems) > 0 {
		return "", fmt.Errorf("changelog is not valid, fix it before releasing: %s", doc.Problems[0])
	}

	var unreleased *Release
	for i := range doc.Releases {
		if doc.Releases[i].Version == "Unreleased" {
			unreleased = &doc.Releases[i]
			break
		}
	}
	if unreleased == nil {
		return "", fmt.Errorf("no Unreleased section to promote")
	}
	entries := 0
	for _, list := range unreleased.Categories {
		entries += len(list)
	}
	if entries == 0 {
		return "", fmt.Errorf("Unreleased section is empty; nothing to release")
	}
	if latest, ok := doc.LatestRelease(); ok && semver.Compare(version, latest) <= 0 {
		return "", fmt.Errorf("version %s does not come after latest release %s", version, latest)
	}

	lines := strings.Split(content, "\n")
	start := unreleased.Line - 1 // zero-based index of the Unreleased heading
	end := len(lines)
	for _, r := range doc.Releases {
		if r.Line-1 > start {
			end = r.Line - 1
			break
		}
	}
	body := trimBlankLines(lines[start+1 : end])

	out := make([]string, 0, len(lines)+4)
	out = append(out, lines[:start]...)
	out = append(out, "## [Unreleased]", "")
	out = append(out, fmt.Sprintf("## [%s] - %s", version, date), "")
	out = append(out, body...)
	if end < len(lines) {
		out = append(out, "")
		out = append(out, lines[end:]...)
	} else {
		out = append(out, "")
	}
	result := strings.Join(out, "\n")
	if !strings.HasSuffix(result, "\n") {
		result += "\n"
	}
	var previous *semver.Version
	if latest, ok := doc.LatestRelease(); ok {
		previous = &latest
	}
	return updateLinksForRelease(result, version, previous), nil
}

func trimBlankLines(lines []string) []string {
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}
