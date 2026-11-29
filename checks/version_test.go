package checks

import "testing"

func TestSatisfies(t *testing.T) {
	cases := []struct {
		v, rule string
		ok      bool
	}{
		{"20.11.0", ">=20", true}, {"18.2.0", ">=20", false}, {"1.22.3", ">=1.20, <2", true},
		{"3.12.1", "^3.10", true}, {"4.0.0", "^3.10", false}, {"1.4.9", "~1.4", true}, {"1.5.0", "~1.4", false},
		{"20.0.0", "20", true}, {"2.0.0", ">2", false}, {"2.0.0", "<=2", true}, {"2.0.0", "==2.0.0", true}, {"2.0.1", "=2.0.0", false},
	}
	for _, c := range cases {
		got, err := Satisfies(c.v, c.rule)
		if err != nil || got != c.ok {
			t.Errorf("%s %s: got %v err %v", c.v, c.rule, got, err)
		}
	}
	if _, err := Satisfies("1.0.0", ">=abc"); err == nil {
		t.Fatal("invalid rule")
	}
}

func TestCompareAndExtract(t *testing.T) {
	if Compare("3.0.1", "3.0.0") != 1 || Compare("2.9.9", "3.0.0") != -1 || Compare("v1.2", "1.2.0") != 0 {
		t.Fatal("compare")
	}
	if ExtractVersion("go version go1.26.2 linux/amd64") != "1.26.2" || ExtractVersion("none") != "" {
		t.Fatal("extract")
	}
}
