package e2e

import (
	"bufio"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

func TestMCPServerOverStdio(t *testing.T) {
	e := newEnv(t)
	e.config("aliases:\n  test:\n    run: echo suite passed\n    agent: true\n  private: echo nope\n")
	cmd := exec.Command(binary, "mcp")
	cmd.Dir = e.dir
	cmd.Env = e.vars
	cmd.Stdin = strings.NewReader(strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"run_command","arguments":{"name":"test"}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"run_command","arguments":{"name":"private"}}}`,
	}, "\n") + "\n")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var replies []map[string]any
	sc := bufio.NewScanner(strings.NewReader(string(out)))
	for sc.Scan() {
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("stdout must contain only JSON, got %q", sc.Text())
		}
		replies = append(replies, m)
	}
	if len(replies) != 3 {
		t.Fatalf("%d replies: %s", len(replies), out)
	}
	text := func(i int) string {
		return replies[i]["result"].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string)
	}
	expect(t, text(1), "exit code: 0", "suite passed")
	expect(t, text(2), "not approved")
}
