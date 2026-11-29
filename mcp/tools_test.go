package mcp

import (
	"strings"
	"testing"
)

func TestListCommandsOnlyApproved(t *testing.T) {
	replies := exchange(t, server(t), call("list_commands", 1, `{}`))
	text, isErr := toolText(t, replies[0])
	if isErr || !strings.Contains(text, `"name": "test"`) || !strings.Contains(text, `"name": "wipe"`) || strings.Contains(text, `"secret"`) {
		t.Fatal(text)
	}
	if !strings.Contains(text, `"values": [`) {
		t.Fatal("placeholders should be listed")
	}
}

func TestRunCommandRules(t *testing.T) {
	replies := exchange(t, server(t),
		call("run_command", 1, `{"name":"test"}`),
		call("run_command", 2, `{"name":"secret"}`),
		call("run_command", 3, `{"name":"wipe"}`),
		call("run_command", 4, `{"name":"greet"}`),
		call("run_command", 5, `{"name":"greet","values":{"name":"bot"}}`),
		call("run_command", 6, `{}`),
		call("unknown_tool", 7, `{}`),
	)
	expect := []struct {
		isErr bool
		has   string
	}{
		{false, "all tests passed"},
		{true, "not approved"},
		{true, "needs confirmation"},
		{true, "missing value for name"},
		{false, "hi bot"},
		{true, "needs a \"name\""},
		{true, "unknown tool"},
	}
	for i, e := range expect {
		text, isErr := toolText(t, replies[i])
		if isErr != e.isErr || !strings.Contains(text, e.has) {
			t.Errorf("call %d: isErr=%v text=%q", i+1, isErr, text)
		}
	}
}

func TestNoApprovedCommands(t *testing.T) {
	s := server(t)
	s.Runner.WS.Global.MCP = nil
	for _, a := range s.Runner.WS.Global.Aliases {
		a.Agent = false
	}
	text, _ := toolText(t, exchange(t, s, call("list_commands", 1, `{}`))[0])
	if !strings.Contains(text, "No commands are approved") {
		t.Fatal(text)
	}
}

func TestAgentsCannotInjectShellCode(t *testing.T) {
	replies := exchange(t, server(t), call("run_command", 1, `{"name":"greet","values":{"name":"x; touch /tmp/boost-pwned"}}`))
	text, isErr := toolText(t, replies[0])
	if !isErr || !strings.Contains(text, "no shell characters") {
		t.Fatal(text)
	}
}
