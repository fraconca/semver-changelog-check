package changelog

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/fraconca/semver-changelog-check/internal/semver"
)

// Compare-tag links are the reference definitions Keep a Changelog puts
// at the bottom of the file:
//
//	[Unreleased]: https://github.com/owner/repo/compare/v1.2.0...HEAD
//	[1.2.0]: https://github.com/owner/repo/compare/v1.1.0...v1.2.0
//	[1.1.0]: https://github.com/owner/repo/releases/tag/v1.1.0
//
// They are optional: a changelog without any version link is valid and
// stays untouched. But once one version link exists, the whole set is
// validated, because a stale Unreleased link or a compare that skips a
// release is exactly the kind of quiet rot this tool exists to catch.

type linkDef struct {
	label string // as written, e.g. "Unreleased" or "1.2.0"
	url   string
	line  int
}

var linkDefLine = regexp.MustCompile(`^\[([^\]]+)\]:\s*(\S+)\s*$`)

// versionLinkLabel reports whether a link label names a changelog
// section (Unreleased or a semantic version) and returns its canonical
// form, without a leading "v".
func versionLinkLabel(label string) (string, bool) {
	if label == "Unreleased" {
		return label, true
	}
	if v, err := semver.Parse(label); err == nil {
		return v.String(), true
	}
	return "", false
}

// splitLinkURL breaks a version link into the repository base and its
// endpoints. A compare link yields from/to; a release-tag link yields
// only to. ok is false for any other URL shape.
func splitLinkURL(url string) (base, from, to string, ok bool) {
	if i := strings.Index(url, "/compare/"); i >= 0 {
		rest := url[i+len("/compare/"):]
		parts := strings.Split(rest, "...")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return "", "", "", false
		}
		return url[:i], parts[0], parts[1], true
	}
	if i := strings.Index(url, "/releases/tag/"); i >= 0 {
		tag := url[i+len("/releases/tag/"):]
		if tag == "" || strings.Contains(tag, "/") {
			return "", "", "", false
		}
		return url[:i], "", tag, true
	}
	return "", "", "", false
}

func stripTagPrefix(tag string) string {
	return strings.TrimPrefix(tag, "v")
}

// validateLinks checks the version link definitions against the parsed
// sections. It is a no-op when the changelog carries no version links.
func validateLinks(doc *Document, links []linkDef) {
	byLabel := map[string]linkDef{}
	for _, l := range links {
		canonical, isVersion := versionLinkLabel(l.label)
		if !isVersion {
			continue
		}
		if l.label != canonical {
			doc.Problems = append(doc.Problems, Problem{l.line,
				fmt.Sprintf("link label [%s] should match the section heading [%s]", l.label, canonical)})
		}
		if first, dup := byLabel[canonical]; dup {
			doc.Problems = append(doc.Problems, Problem{l.line,
				fmt.Sprintf("duplicate link for [%s] (first seen on line %d)", canonical, first.line)})
			continue
		}
		byLabel[canonical] = l
	}
	if len(byLabel) == 0 {
		return
	}

	sections := map[string]bool{}
	for _, r := range doc.Releases {
		sections[r.Version] = true
		if _, ok := byLabel[r.Version]; !ok {
			doc.Problems = append(doc.Problems, Problem{r.Line,
				fmt.Sprintf("section [%s] has no link definition; version links are all-or-nothing once one exists", r.Version)})
		}
	}
	for label, l := range byLabel {
		if !sections[label] {
			doc.Problems = append(doc.Problems, Problem{l.line,
				fmt.Sprintf("link [%s] has no matching section", label)})
		}
	}

	// Released versions in document order, newest first.
	var released []string
	for _, r := range doc.Releases {
		if _, err := semver.Parse(r.Version); err == nil {
			released = append(released, r.Version)
		}
	}

	base := ""
	for _, r := range doc.Releases {
		l, ok := byLabel[r.Version]
		if !ok {
			continue
		}
		linkBase, from, to, shapeOK := splitLinkURL(l.url)
		if !shapeOK {
			doc.Problems = append(doc.Problems, Problem{l.line,
				fmt.Sprintf("link [%s] should be a compare or release-tag URL, got %q", r.Version, l.url)})
			continue
		}
		if base == "" {
			base = linkBase
		} else if linkBase != base {
			doc.Problems = append(doc.Problems, Problem{l.line,
				fmt.Sprintf("link [%s] points at %s, but the other version links point at %s", r.Version, linkBase, base)})
		}

		switch {
		case r.Version == "Unreleased":
			if to != "HEAD" {
				doc.Problems = append(doc.Problems, Problem{l.line,
					fmt.Sprintf("link [Unreleased] should compare against HEAD, got ...%s", to)})
			} else if len(released) > 0 && stripTagPrefix(from) != released[0] {
				doc.Problems = append(doc.Problems, Problem{l.line,
					fmt.Sprintf("link [Unreleased] should compare from the latest release %s, got %s", released[0], from)})
			}
		default:
			if stripTagPrefix(to) != r.Version {
				doc.Problems = append(doc.Problems, Problem{l.line,
					fmt.Sprintf("link [%s] should end at %s, got %s", r.Version, r.Version, to)})
				continue
			}
			idx := indexOf(released, r.Version)
			if idx >= 0 && idx+1 < len(released) {
				// Not the oldest release: the compare must start at
				// the previous release, not skip over it.
				if from == "" {
					doc.Problems = append(doc.Problems, Problem{l.line,
						fmt.Sprintf("link [%s] should compare from the previous release %s, not a release-tag URL", r.Version, released[idx+1])})
				} else if stripTagPrefix(from) != released[idx+1] {
					doc.Problems = append(doc.Problems, Problem{l.line,
						fmt.Sprintf("link [%s] should compare from the previous release %s, got %s", r.Version, released[idx+1], from)})
				}
			}
			// The oldest release may use a release-tag URL or a
			// compare from the initial commit; both end at itself.
		}
	}
}

func indexOf(list []string, s string) int {
	for i, item := range list {
		if item == s {
			return i
		}
	}
	return -1
}

// updateLinksForRelease rewrites the version links after a promotion:
// Unreleased now compares from the new release, and the new release
// gets its own compare link against the previous one (or a release-tag
// link when it is the first). A changelog without version links is
// returned unchanged. The tag prefix ("v" or none) and the repository
// base are taken from the existing links, never invented.
func updateLinksForRelease(content string, version semver.Version, previous *semver.Version) string {
	lines := strings.Split(content, "\n")
	unreleasedIdx := -1
	var base, prefix string
	for i, raw := range lines {
		m := linkDefLine.FindStringSubmatch(strings.TrimRight(raw, " \t\r"))
		if m == nil {
			continue
		}
		canonical, isVersion := versionLinkLabel(m[1])
		if !isVersion {
			continue
		}
		linkBase, from, to, ok := splitLinkURL(m[2])
		if !ok {
			continue
		}
		if canonical == "Unreleased" {
			unreleasedIdx = i
			base = linkBase
			if strings.HasPrefix(from, "v") {
				prefix = "v"
			}
			break
		}
		if base == "" {
			base = linkBase
			if strings.HasPrefix(to, "v") {
				prefix = "v"
			}
		}
	}
	if unreleasedIdx < 0 || base == "" {
		return content
	}

	tag := prefix + version.String()
	lines[unreleasedIdx] = fmt.Sprintf("[Unreleased]: %s/compare/%s...HEAD", base, tag)
	var newLink string
	if previous != nil {
		newLink = fmt.Sprintf("[%s]: %s/compare/%s...%s", version, base, prefix+previous.String(), tag)
	} else {
		newLink = fmt.Sprintf("[%s]: %s/releases/tag/%s", version, base, tag)
	}
	lines = append(lines[:unreleasedIdx+1],
		append([]string{newLink}, lines[unreleasedIdx+1:]...)...)
	return strings.Join(lines, "\n")
}
