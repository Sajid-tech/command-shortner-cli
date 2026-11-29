package transfer

import "testing"

func TestReadShellAliases(t *testing.T) {
	files := []string{
		testdata(t, "shell-rc", "zshrc"), testdata(t, "shell-rc", "bashrc"),
		testdata(t, "shell-rc", "config.fish"), testdata(t, "shell-rc", "profile.ps1"),
	}
	got := map[string]string{}
	for _, a := range ReadShellAliases(files) {
		got[a.Name] = a.Command
	}
	want := map[string]string{
		"gs": "git status", "ll": "ls -la", "k": "kubectl", "q": "it's", "dash": "echo dash",
		"dc": "docker compose", "gp": "git push", "gl": "git log --oneline", "dco": "docker compose", "tf": "terraform",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: got %q want %q", k, got[k], v)
		}
	}
	for _, missing := range []string{"commented", "withargs", "bad"} {
		if _, ok := got[missing]; ok {
			t.Errorf("%s should not be imported", missing)
		}
	}
	if len(ShellRCFiles()) < 5 {
		t.Fatal("rc file list")
	}
}
