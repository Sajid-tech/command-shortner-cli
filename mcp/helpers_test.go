package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/engine"
	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/testutil"
)

const mcpConfig = `aliases:
  test:
    run: echo all tests passed
    agent: true
    desc: Run tests
  greet:
    run: echo hi {{name}}
    agent: true
  wipe: rm -rf /tmp/boost-mcp-nothing-xyz
  secret: echo not allowed
mcp:
  allow: [wipe]
`

func server(t *testing.T) *Server {
	t.Helper()
	testutil.NeedPosix(t)
	home := testutil.Home(t)
	t.Setenv("BOOST_NO_PROJECT", "1")
	testutil.WriteConfig(t, home, mcpConfig)
	ws, err := config.LoadFrom(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return &Server{Runner: engine.New(ws, storage.LoadState()), Version: "test"}
}

func exchange(t *testing.T, s *Server, lines ...string) []map[string]any {
	t.Helper()
	var out bytes.Buffer
	if err := s.Serve(context.Background(), strings.NewReader(strings.Join(lines, "\n")+"\n"), &out); err != nil {
		t.Fatal(err)
	}
	var replies []map[string]any
	sc := bufio.NewScanner(&out)
	for sc.Scan() {
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("server wrote something that is not JSON: %q", sc.Text())
		}
		replies = append(replies, m)
	}
	return replies
}

func toolText(t *testing.T, reply map[string]any) (string, bool) {
	t.Helper()
	res := reply["result"].(map[string]any)
	return res["content"].([]any)[0].(map[string]any)["text"].(string), res["isError"].(bool)
}

func call(name string, id int, args string) string {
	return `{"jsonrpc":"2.0","id":` + string(rune('0'+id)) + `,"method":"tools/call","params":{"name":"` + name + `","arguments":` + args + `}}`
}
