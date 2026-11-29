package gistsync

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func fakeGitHub(t *testing.T) (*Client, map[string]string) {
	t.Helper()
	files := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(401)
			return
		}
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Public bool `json:"public"`
			Files  map[string]struct {
				Content string `json:"content"`
			} `json:"files"`
		}
		json.Unmarshal(body, &req)
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/gists":
			if req.Public {
				t.Error("gists must be private")
			}
			files["g1"] = req.Files[FileName].Content
			io.WriteString(w, `{"id":"g1","updated_at":"2026-01-01T00:00:00Z"}`)
		case r.Method == http.MethodPatch && r.URL.Path == "/gists/g1":
			files["g1"] = req.Files[FileName].Content
			io.WriteString(w, `{"id":"g1","updated_at":"2026-01-02T00:00:00Z"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/gists/g1":
			data, _ := json.Marshal(map[string]any{"id": "g1", "updated_at": "2026-01-02T00:00:00Z", "files": map[string]any{FileName: map[string]any{"content": files["g1"]}}})
			w.Write(data)
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(srv.Close)
	return NewClientWithToken("tok", srv.URL), files
}

func TestCreateGetUpdate(t *testing.T) {
	c, files := fakeGitHub(t)
	ctx := context.Background()
	g, err := c.Create(ctx, "aliases:\n  gs: git status\n")
	if err != nil || g.ID != "g1" || !strings.Contains(files["g1"], "gs") {
		t.Fatal(g, err)
	}
	if _, err := c.Update(ctx, "g1", "aliases: {}\n"); err != nil {
		t.Fatal(err)
	}
	got, content, err := c.Get(ctx, "g1")
	if err != nil || content != "aliases: {}\n" || got.UpdatedAt.Year() != 2026 {
		t.Fatal(content, err)
	}
	if _, _, err := c.Get(ctx, "missing"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatal(err)
	}
}

func TestBadTokenAndMissingToken(t *testing.T) {
	c, _ := fakeGitHub(t)
	c.token = "wrong"
	if _, err := c.Create(context.Background(), "x"); err == nil || !strings.Contains(err.Error(), "rejected the token") {
		t.Fatal(err)
	}
	t.Setenv("BOOST_GITHUB_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("BOOST_HOME", t.TempDir())
	if _, err := NewClient(); err == nil || !strings.Contains(err.Error(), "boost secret set GITHUB_TOKEN") {
		t.Skip("a real GITHUB_TOKEN is stored in this machine's keychain")
	}
}
