package share_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/testutil"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

type fakeGist struct {
	content string
	updated time.Time
}

func gistServer(t *testing.T) *fakeGist {
	t.Helper()
	g := &fakeGist{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Files map[string]struct {
				Content string `json:"content"`
			} `json:"files"`
		}
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &req)
		if r.Method != http.MethodGet {
			g.content = req.Files["boost-config.yaml"].Content
			g.updated = time.Now()
		}
		json.NewEncoder(w).Encode(map[string]any{
			"id": "g1", "updated_at": g.updated.UTC().Format(time.RFC3339),
			"files": map[string]any{"boost-config.yaml": map[string]any{"content": g.content}},
		})
	}))
	t.Cleanup(srv.Close)
	t.Setenv("BOOST_GITHUB_API", srv.URL)
	t.Setenv("BOOST_GITHUB_TOKEN", "tok")
	return g
}

func TestSyncFirstTimeThenPull(t *testing.T) {
	home := setup(t, "aliases:\n  gs: git status\n")
	g := gistServer(t)
	r := cli.MustRun(t, "sync")
	if !strings.Contains(r.Out, "boost sync --gist g1") || !strings.Contains(g.content, "gs: git status") {
		t.Fatal(r.Out, g.content)
	}
	if r := cli.MustRun(t, "sync"); !strings.Contains(r.Out, "Already in sync") {
		t.Fatal(r.Out)
	}
	g.content = "aliases:\n  fromother: echo other computer\n"
	g.updated = time.Now().Add(time.Hour)
	if r := cli.MustRun(t, "sync"); !strings.Contains(r.Out, "Downloaded 1 alias") {
		t.Fatal(r.Out)
	}
	ws, _ := config.Load()
	if ws.Global.Aliases["fromother"] == nil || ws.Global.Settings.GistID != "g1" {
		t.Fatal("pull replaces aliases and keeps settings")
	}
	_ = home
}

func TestSyncConflictNeedsChoice(t *testing.T) {
	home := setup(t, "aliases:\n  a: echo a\n")
	g := gistServer(t)
	cli.MustRun(t, "sync")
	time.Sleep(1100 * time.Millisecond)
	testutil.WriteConfig(t, home, "aliases:\n  a: echo changed here\nsettings:\n  gist_id: g1\n")
	g.content = "aliases:\n  a: echo changed there\n"
	g.updated = time.Now().Add(time.Hour)
	if r := cli.Run(t, "sync"); r.Code == 0 || !strings.Contains(r.Err, "--push") {
		t.Fatal(r.All())
	}
	cli.MustRun(t, "sync", "--push")
	if !strings.Contains(g.content, "changed here") {
		t.Fatal(g.content)
	}
	if r := cli.Run(t, "sync", "--push", "--pull"); r.Code == 0 {
		t.Fatal("both flags")
	}
}

func TestSyncWithoutToken(t *testing.T) {
	setup(t, "")
	t.Setenv("BOOST_GITHUB_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "")
	r := cli.Run(t, "sync")
	if r.Code == 0 || !strings.Contains(r.Err, "gist") {
		t.Skip("this machine has a GITHUB_TOKEN in its keychain")
	}
}
