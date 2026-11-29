package suggest

import "testing"

func TestNameFor(t *testing.T) {
	defer func(old func(string) bool) { IsCommand = old }(IsCommand)
	IsCommand = func(string) bool { return false }
	cases := map[string]string{
		"docker compose logs -f api":      "dcla",
		"git status":                      "gs",
		"kubectl get pods -n kube-system": "kgpk",
		"./run.sh --fast":                 "cmd",
		"npm run build && npm run deploy": "nrbn",
	}
	for cmd, want := range cases {
		if got := NameFor(cmd, map[string]bool{}); got != want {
			t.Errorf("%q: %s", cmd, got)
		}
	}
	if NameFor("git status", map[string]bool{"gs": true, "gs2": true}) != "gs3" {
		t.Fatal("unique")
	}
}

func TestNameForSkipsRealCommands(t *testing.T) {
	defer func(old func(string) bool) { IsCommand = old }(IsCommand)
	IsCommand = func(name string) bool { return name == "gs" }
	if got := NameFor("git status", map[string]bool{}); got != "gs2" {
		t.Fatal(got)
	}
}
