package fuzzy

import "testing"

func TestDistance(t *testing.T) {
	cases := map[[2]string]int{{"", ""}: 0, {"a", ""}: 1, {"kitten", "sitting"}: 3, {"list", "lst"}: 1, {"héllo", "hello"}: 1}
	for in, want := range cases {
		if got := Distance(in[0], in[1]); got != want {
			t.Errorf("%v: %d", in, got)
		}
	}
}

func TestBestAndMatch(t *testing.T) {
	if b, ok := Best("lst", []string{"list", "add", "remove"}); !ok || b != "list" {
		t.Fatal(b)
	}
	if _, ok := Best("zzzzzz", []string{"list"}); ok {
		t.Fatal("too far")
	}
	if _, ok := Best("ab", []string{"xyz"}); ok {
		t.Fatal("short names need close matches")
	}
	if b, d, ok := Match("DEPLY", []string{"deploy", "dev"}); !ok || b != "deploy" || d != 1 {
		t.Fatal("case insensitive")
	}
}
