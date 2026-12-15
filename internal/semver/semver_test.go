package semver

import "testing"

func TestParseValid(t *testing.T) {
	cases := map[string]string{
		"1.2.3":             "1.2.3",
		"v1.2.3":            "1.2.3",
		"0.1.0":             "0.1.0",
		"1.0.0-alpha":       "1.0.0-alpha",
		"1.0.0-alpha.1":     "1.0.0-alpha.1",
		"1.0.0-rc.1+build5": "1.0.0-rc.1+build5",
	}
	for in, want := range cases {
		v, err := Parse(in)
		if err != nil {
			t.Errorf("Parse(%q): %v", in, err)
			continue
		}
		if v.String() != want {
			t.Errorf("Parse(%q) = %q, want %q", in, v.String(), want)
		}
	}
}

func TestParseInvalid(t *testing.T) {
	for _, in := range []string{
		"", "1.2", "1.2.3.4", "01.2.3", "1.02.3", "a.b.c",
		"1.0.0-alpha..1", "1.0.0-01", "1.0.0+", "1.0.0-alpha_beta",
	} {
		if _, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) should fail", in)
		}
	}
}

func TestComparePrecedence(t *testing.T) {
	// The canonical precedence chain from semver.org.
	chain := []string{
		"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta",
		"1.0.0-beta", "1.0.0-beta.2", "1.0.0-beta.11",
		"1.0.0-rc.1", "1.0.0", "1.0.1", "1.1.0", "2.0.0",
	}
	for i := 0; i+1 < len(chain); i++ {
		a, _ := Parse(chain[i])
		b, _ := Parse(chain[i+1])
		if Compare(a, b) != -1 {
			t.Errorf("Compare(%s, %s) should be -1", chain[i], chain[i+1])
		}
		if Compare(b, a) != 1 {
			t.Errorf("Compare(%s, %s) should be 1", chain[i+1], chain[i])
		}
	}
	a, _ := Parse("1.0.0+build.1")
	b, _ := Parse("1.0.0+build.2")
	if Compare(a, b) != 0 {
		t.Errorf("build metadata must not affect precedence")
	}
}

func TestBump(t *testing.T) {
	v, _ := Parse("1.2.3-rc.1")
	for kind, want := range map[string]string{
		"major": "2.0.0", "minor": "1.3.0", "patch": "1.2.4",
	} {
		next, err := v.Bump(kind)
		if err != nil || next.String() != want {
			t.Errorf("Bump(%s) = %v, %v; want %s", kind, next, err, want)
		}
	}
	if _, err := v.Bump("huge"); err == nil {
		t.Errorf("Bump(huge) should fail")
	}
}
