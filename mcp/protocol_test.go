package mcp

import "testing"

func TestProtocolBasics(t *testing.T) {
	s := server(t)
	replies := exchange(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"ping"}`,
		`not json`,
		`{"jsonrpc":"2.0","id":3,"method":"no/such"}`,
		``,
	)
	if len(replies) != 4 {
		t.Fatalf("notifications get no reply; got %d replies", len(replies))
	}
	init := replies[0]["result"].(map[string]any)
	if init["protocolVersion"] != "2025-06-18" || init["serverInfo"].(map[string]any)["name"] != "boost" {
		t.Fatalf("%v", init)
	}
	if replies[2]["error"].(map[string]any)["code"].(float64) != -32700 {
		t.Fatal("parse error")
	}
	if replies[3]["error"].(map[string]any)["code"].(float64) != -32601 {
		t.Fatal("unknown method")
	}
}

func TestTextResult(t *testing.T) {
	r := textResult("hi", true)
	if r["isError"] != true || r["content"].([]map[string]any)[0]["text"] != "hi" {
		t.Fatal(r)
	}
}
