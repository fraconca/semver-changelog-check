// Package semver implements Semantic Versioning 2.0.0 parsing,
// precedence comparison and bumping, with no third-party dependencies.
package semver

import (
	"fmt"
	"strconv"
	"strings"
)

// Version is a parsed semantic version.
type Version struct {
	Major      uint64
	Minor      uint64
	Patch      uint64
	Prerelease string // dot-separated identifiers, empty for a release
	Build      string // build metadata, ignored in precedence
}

// Parse parses a strict semantic version. A leading "v" is accepted
// and normalized away, because git tags commonly carry it.
func Parse(raw string) (Version, error) {
	s := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "v"))
	if s == "" {
		return Version{}, fmt.Errorf("empty version")
	}
	var v Version
	if i := strings.Index(s, "+"); i >= 0 {
		v.Build = s[i+1:]
		s = s[:i]
		if err := validateIdentifiers(v.Build, false); err != nil {
			return Version{}, fmt.Errorf("invalid build metadata in %q: %w", raw, err)
		}
	}
	if i := strings.Index(s, "-"); i >= 0 {
		v.Prerelease = s[i+1:]
		s = s[:i]
		if err := validateIdentifiers(v.Prerelease, true); err != nil {
			return Version{}, fmt.Errorf("invalid prerelease in %q: %w", raw, err)
		}
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return Version{}, fmt.Errorf("invalid version %q: expected MAJOR.MINOR.PATCH", raw)
	}
	nums := make([]uint64, 3)
	for i, p := range parts {
		n, err := parseCoreNumber(p)
		if err != nil {
			return Version{}, fmt.Errorf("invalid version %q: %w", raw, err)
		}
		nums[i] = n
	}
	v.Major, v.Minor, v.Patch = nums[0], nums[1], nums[2]
	return v, nil
}

func parseCoreNumber(p string) (uint64, error) {
	if p == "" {
		return 0, fmt.Errorf("empty numeric component")
	}
	if len(p) > 1 && p[0] == '0' {
		return 0, fmt.Errorf("numeric component %q has a leading zero", p)
	}
	n, err := strconv.ParseUint(p, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("component %q is not a number", p)
	}
	return n, nil
}

func validateIdentifiers(s string, prerelease bool) error {
	if s == "" {
		return fmt.Errorf("empty identifier list")
	}
	for _, id := range strings.Split(s, ".") {
		if id == "" {
			return fmt.Errorf("empty identifier")
		}
		for _, r := range id {
			ok := r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '-'
			if !ok {
				return fmt.Errorf("identifier %q contains invalid character %q", id, r)
			}
		}
		if prerelease && isNumeric(id) && len(id) > 1 && id[0] == '0' {
			return fmt.Errorf("numeric prerelease identifier %q has a leading zero", id)
		}
	}
	return nil
}

func isNumeric(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

// String returns the normalized version, without a leading "v".
func (v Version) String() string {
	s := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if v.Prerelease != "" {
		s += "-" + v.Prerelease
	}
	if v.Build != "" {
		s += "+" + v.Build
	}
	return s
}

// Compare returns -1, 0 or 1 following SemVer precedence rules.
// Build metadata is ignored. A prerelease precedes its release.
func Compare(a, b Version) int {
	if c := compareUint(a.Major, b.Major); c != 0 {
		return c
	}
	if c := compareUint(a.Minor, b.Minor); c != 0 {
		return c
	}
	if c := compareUint(a.Patch, b.Patch); c != 0 {
		return c
	}
	return comparePrerelease(a.Prerelease, b.Prerelease)
}

func compareUint(a, b uint64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func comparePrerelease(a, b string) int {
	if a == b {
		return 0
	}
	if a == "" {
		return 1 // release > prerelease
	}
	if b == "" {
		return -1
	}
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		x, y := as[i], bs[i]
		if x == y {
			continue
		}
		xn, yn := isNumeric(x), isNumeric(y)
		switch {
		case xn && yn:
			xi, _ := strconv.ParseUint(x, 10, 64)
			yi, _ := strconv.ParseUint(y, 10, 64)
			return compareUint(xi, yi)
		case xn:
			return -1 // numeric identifiers have lower precedence
		case yn:
			return 1
		default:
			return strings.Compare(x, y)
		}
	}
	return compareUint(uint64(len(as)), uint64(len(bs)))
}

// Bump returns the next version for kind: major, minor or patch.
// Prerelease and build metadata are dropped.
func (v Version) Bump(kind string) (Version, error) {
	next := Version{Major: v.Major, Minor: v.Minor, Patch: v.Patch}
	switch kind {
	case "major":
		next.Major++
		next.Minor, next.Patch = 0, 0
	case "minor":
		next.Minor++
		next.Patch = 0
	case "patch":
		next.Patch++
	default:
		return Version{}, fmt.Errorf("unknown bump %q: use major, minor or patch", kind)
	}
	return next, nil
}
