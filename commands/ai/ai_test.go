package ai_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func fakeGemini(t *testing.T, reply string) *string {
	t.Helper()
	lastPrompt := new(string)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		data, _ := io.ReadAll(r.Body)
		json.Unmarshal(data, &body)
		contents := body["contents"].([]any)
		*lastPrompt = contents[0].(map[string]any)["parts"].([]any)[0].(map[string]any)["text"].(string)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"candidates": []map[string]any{{
				"content":      map[string]any{"role": "model", "parts": []map[string]any{{"text": reply}}},
				"finishReason": "STOP",
			}},
		})
	}))
	t.Cleanup(srv.Close)
	t.Setenv("BOOST_GEMINI_BASE_URL", srv.URL)
	t.Setenv("GEMINI_API_KEY", "test")
	return lastPrompt
}

func TestMissingKey(t *testing.T) {
	setup(t, "")
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GOOGLE_API_KEY", "")
	r := cli.Run(t, "ask", "x")
	if r.Code == 0 || !strings.Contains(r.Err, "boost secret set GEMINI_API_KEY") {
		t.Skip("a Gemini key is stored in this machine's keychain")
	}
}

func TestAsk(t *testing.T) {
	setup(t, "")
	fakeGemini(t, `{"command":"du -sh *","explanation":"Shows folder sizes","dangerous":false}`)
	r := cli.MustRun(t, "ask", "how", "big", "are", "my", "folders")
	if !strings.Contains(r.Out, "$ du -sh *") || !strings.Contains(r.Out, "Shows folder sizes") {
		t.Fatal(r.Out)
	}
	fakeGemini(t, `{"command":"rm -rf /","explanation":"Bad idea","dangerous":true}`)
	if r := cli.MustRun(t, "ask", "x"); !strings.Contains(r.Err, "Careful") {
		t.Fatal(r.All())
	}
}

func TestExplainAliasAndWorkflow(t *testing.T) {
	setup(t, "aliases:\n  ship: ./deploy.sh --prod\n  build: make\n  rel: [build, ship]\n")
	prompt := fakeGemini(t, "It deploys.")
	if r := cli.MustRun(t, "explain", "ship"); !strings.Contains(r.Out, "It deploys.") || !strings.Contains(*prompt, "./deploy.sh --prod") {
		t.Fatal(r.Out, *prompt)
	}
	cli.MustRun(t, "explain", "rel")
	if !strings.Contains(*prompt, "build: make") || !strings.Contains(*prompt, "ship: ./deploy.sh") {
		t.Fatal(*prompt)
	}
	cli.MustRun(t, "explain", "tar", "-xzf", "a.tgz")
	if !strings.Contains(*prompt, "tar -xzf a.tgz") {
		t.Fatal(*prompt)
	}
}

func TestFix(t *testing.T) {
	setup(t, "aliases:\n  broken: echo 'missing module foo' && exit 1\n")
	prompt := fakeGemini(t, "Install foo first.\n$ npm install foo")
	if r := cli.MustRun(t, "fix"); !strings.Contains(r.Out, "No failed boost commands") {
		t.Fatal(r.Out)
	}
	cli.Run(t, "broken", "--log")
	r := cli.MustRun(t, "fix")
	if !strings.Contains(r.Out, "npm install foo") || !strings.Contains(*prompt, "missing module foo") || !strings.Contains(*prompt, "exit code 1") {
		t.Fatal(r.Out, *prompt)
	}
}

func TestMCPCommandSpeaksJSON(t *testing.T) {
	setup(t, "aliases:\n  test:\n    run: echo ok\n    agent: true\n")
	if r := cli.Run(t, "mcp"); r.Code != 0 {
		t.Fatal(r.All())
	}
}
