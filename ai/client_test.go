package ai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/secrets"
)

type captured struct {
	path string
	key  string
	body map[string]any
}

func fakeGemini(t *testing.T, status int, reply string, finish string) (*Client, *captured) {
	t.Helper()
	got := &captured{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		json.Unmarshal(data, &got.body)
		got.path = r.URL.Path
		got.key = r.Header.Get("x-goog-api-key")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if status != 200 {
			msg := "nope"
			if status == 400 {
				msg = "API key not valid. Please pass a valid API key."
			}
			json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"code": status, "message": msg, "status": "ERR"}})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"candidates": []map[string]any{{
				"content":      map[string]any{"role": "model", "parts": []map[string]any{{"text": reply}}},
				"finishReason": finish,
			}},
		})
	}))
	t.Cleanup(srv.Close)
	c, err := New(context.Background(), Options{APIKey: "test-key", BaseURL: srv.URL, Shell: "posix"})
	if err != nil {
		t.Fatal(err)
	}
	return c, got
}

func userText(t *testing.T, body map[string]any) string {
	t.Helper()
	contents := body["contents"].([]any)
	return contents[0].(map[string]any)["parts"].([]any)[0].(map[string]any)["text"].(string)
}

func TestAskUsesJSONSchema(t *testing.T) {
	c, got := fakeGemini(t, 200, `{"command":"find . -size +100M","explanation":"Finds big files","dangerous":false}`, "STOP")
	s, err := c.Ask(context.Background(), "find big files")
	if err != nil || s.Command != "find . -size +100M" || s.Dangerous {
		t.Fatal(s, err)
	}
	if !strings.Contains(got.path, "models/"+DefaultModel+":generateContent") || got.key != "test-key" {
		t.Fatalf("path=%s key=%s", got.path, got.key)
	}
	cfg := got.body["generationConfig"].(map[string]any)
	if cfg["responseMimeType"] != "application/json" || cfg["responseJsonSchema"] == nil {
		t.Fatalf("%v", cfg)
	}
	if !strings.Contains(userText(t, got.body), "find big files") {
		t.Fatal("prompt")
	}
	if got.body["systemInstruction"] == nil {
		t.Fatal("system instruction")
	}
}

func TestExplainAndFix(t *testing.T) {
	c, got := fakeGemini(t, 200, "It lists files.", "STOP")
	text, err := c.Explain(context.Background(), "ls -la")
	if err != nil || text != "It lists files." {
		t.Fatal(text, err)
	}
	if _, ok := got.body["generationConfig"].(map[string]any)["responseMimeType"]; ok {
		t.Fatal("plain answers don't use JSON mode")
	}
	if _, err := c.Fix(context.Background(), "npm test", 1, strings.Repeat("x", 10000)); err != nil {
		t.Fatal(err)
	}
	prompt := userText(t, got.body)
	if !strings.Contains(prompt, "exit code 1") || len(prompt) > 7000 {
		t.Fatalf("fix prompt should include the code and a trimmed output (len %d)", len(prompt))
	}
}

func TestFriendlyErrors(t *testing.T) {
	cases := map[int]string{400: "boost secret set GEMINI_API_KEY", 403: "rejected", 429: "rate limiting", 404: "ai_model", 500: "Gemini API error (500)"}
	for status, want := range cases {
		c, _ := fakeGemini(t, status, "", "")
		_, err := c.Explain(context.Background(), "x")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%d: %v", status, err)
		}
	}
}

func TestSafetyBlockAndBadAnswers(t *testing.T) {
	c, _ := fakeGemini(t, 200, "", "SAFETY")
	if _, err := c.Explain(context.Background(), "x"); err == nil || !strings.Contains(err.Error(), "declined") {
		t.Fatal(err)
	}
	c, _ = fakeGemini(t, 200, "not json", "STOP")
	if _, err := c.Ask(context.Background(), "x"); err == nil {
		t.Fatal("bad answer")
	}
	if TailOutput(strings.Repeat("a", 7000)) != strings.Repeat("a", 6000) {
		t.Fatal("tail")
	}
}

func TestAPIKeyLookup(t *testing.T) {
	defer secrets.UseBackend(secrets.MemoryBackend{})()
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GOOGLE_API_KEY", "")
	if _, err := New(context.Background(), Options{}); err == nil || !strings.Contains(err.Error(), "aistudio.google.com/apikey") {
		t.Fatal(err)
	}
	secrets.Set(KeyName, "from-keychain")
	if APIKey() != "from-keychain" {
		t.Fatal("keychain")
	}
	t.Setenv("GOOGLE_API_KEY", "google")
	if APIKey() != "google" {
		t.Fatal("env beats keychain")
	}
	t.Setenv("GEMINI_API_KEY", "gemini")
	if APIKey() != "gemini" {
		t.Fatal("GEMINI_API_KEY first")
	}
	c, err := New(context.Background(), Options{Model: "gemini-4-hydrogen"})
	if err != nil || c.Model() != "gemini-4-hydrogen" {
		t.Fatal(err)
	}
}
