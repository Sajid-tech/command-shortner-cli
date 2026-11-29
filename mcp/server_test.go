package mcp

import "testing"

func TestInitializeDefaultVersionAndToolsList(t *testing.T) {
	s := server(t)
	replies := exchange(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":"bad"}`,
	)
	if replies[0]["result"].(map[string]any)["protocolVersion"] != "2025-06-18" {
		t.Fatal("default protocol version")
	}
	tools := replies[1]["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 2 || tools[0].(map[string]any)["name"] != "list_commands" || tools[1].(map[string]any)["name"] != "run_command" {
		t.Fatalf("%v", tools)
	}
	if replies[2]["error"].(map[string]any)["code"].(float64) != -32602 {
		t.Fatal("invalid params")
	}
}
