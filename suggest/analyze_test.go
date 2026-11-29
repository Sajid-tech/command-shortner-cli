package suggest

import (
	"testing"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/suggest/history"
)

func TestAnalyze(t *testing.T) {
	defer func(old func(string) bool) { IsCommand = old }(IsCommand)
	IsCommand = func(string) bool { return false }
	now := time.Now()
	var cmds []history.Command
	for i := 0; i < 4; i++ {
		cmds = append(cmds, history.Command{Text: "docker compose logs -f --tail=100 api", Time: now})
	}
	for i := 0; i < 3; i++ {
		cmds = append(cmds, history.Command{Text: "kubectl get pods -n production", Time: now.Add(-30 * 24 * time.Hour)})
		cmds = append(cmds, history.Command{Text: "git push origin main --tags", Time: now})
	}
	cmds = append(cmds,
		history.Command{Text: "ls -la /some/long/path/here", Time: now},
		history.Command{Text: "boost add x y z long command", Time: now},
	)
	got := Analyze(cmds, map[string]bool{"git push origin main --tags": true}, map[string]bool{"dcla": true}, 3)
	if len(got) != 1 || got[0].Count != 4 || got[0].Name != "dcla2" {
		t.Fatalf("%+v", got)
	}
}

func TestAnalyzeWithoutTimestamps(t *testing.T) {
	var cmds []history.Command
	for i := 0; i < 3; i++ {
		cmds = append(cmds, history.Command{Text: "terraform plan -out tfplan"})
	}
	if got := Analyze(cmds, nil, nil, 3); len(got) != 1 {
		t.Fatal(got)
	}
}

func TestInteresting(t *testing.T) {
	for cmd, want := range map[string]bool{"cd /very/long/path/somewhere": false, "short cmd": false, "docker ps --all --quiet": true, "echo a\nb long enough text": false, "boost something long here": false} {
		if Interesting(cmd) != want {
			t.Errorf("%q", cmd)
		}
	}
}
