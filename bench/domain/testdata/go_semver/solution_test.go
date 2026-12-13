package solution

import "testing"

func TestCompare(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.0", 0},
		{"v1.2.3", "1.2.3", 0},
		{"1.0.0", "2.0.0", -1},
		{"2.1.0", "2.0.9", 1},
		{"1.10.0", "1.9.0", 1},
		{"1.0.0-alpha", "1.0.0", -1},
		{"1.0.0", "1.0.0-rc.1", 1},
		{"1.0.0-alpha", "1.0.0-alpha.1", -1},
		{"1.0.0-alpha.1", "1.0.0-alpha.beta", -1},
		{"1.0.0-alpha.beta", "1.0.0-beta", -1},
		{"1.0.0-beta", "1.0.0-beta.2", -1},
		{"1.0.0-beta.2", "1.0.0-beta.11", -1},
		{"1.0.0-beta.11", "1.0.0-rc.1", -1},
		{"1.0.0-rc.1", "1.0.0", -1},
		{"1.0.0+build.5", "1.0.0+build.9", 0},
		{"1.0.0-rc.1+abc", "1.0.0-rc.1", 0},
		{"1.0.0-RC", "1.0.0-rc", -1},
		{"0.0.0", "0.0.1", -1},
	}
	for _, c := range cases {
		got, err := Compare(c.a, c.b)
		if err != nil {
			t.Errorf("Compare(%q,%q) error: %v", c.a, c.b, err)
			continue
		}
		if got != c.want {
			t.Errorf("Compare(%q,%q) = %d, want %d", c.a, c.b, got, c.want)
		}
		rev, _ := Compare(c.b, c.a)
		if rev != -c.want {
			t.Errorf("Compare(%q,%q) = %d, want %d", c.b, c.a, rev, -c.want)
		}
	}
}

func TestInvalid(t *testing.T) {
	bad := []string{"", "1", "1.2", "1.2.3.4", "01.2.3", "1.02.3", "a.b.c", "1.2.3-", "1.2.3-alpha..1", "1.2.-3", "vv1.2.3", "1.2.3-01", " 1.2.3"}
	for _, s := range bad {
		if _, err := Compare(s, "1.0.0"); err == nil {
			t.Errorf("Compare(%q, ...) should fail", s)
		}
		if _, err := Compare("1.0.0", s); err == nil {
			t.Errorf("Compare(..., %q) should fail", s)
		}
	}
}
