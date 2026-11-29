package shell

import "testing"

func TestQuote(t *testing.T) {
	cases := []struct {
		kind     Kind
		in, want string
	}{
		{KindPosix, "plain", "plain"}, {KindPosix, "two words", "'two words'"}, {KindPosix, "it's", `'it'\''s'`},
		{KindPosix, "", "''"}, {KindPosix, "--flag=x", "--flag=x"}, {KindPosix, "$HOME", "'$HOME'"},
		{KindPowerShell, "it's here", "'it''s here'"}, {KindCmd, `say "hi"`, `"say ""hi"""`}, {KindFish, `a'b\c`, `'a\'b\\c'`},
	}
	for _, c := range cases {
		if got := (Shell{Kind: c.kind}).Quote(c.in); got != c.want {
			t.Errorf("%s %q: got %s want %s", c.kind, c.in, got, c.want)
		}
	}
	if JoinPosix([]string{"a b", "c"}) != "'a b' c" || QuotePosix("x y") != "'x y'" {
		t.Fatal("join")
	}
}
