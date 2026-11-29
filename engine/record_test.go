package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/secrets"
	"github.com/Sajid-tech/command-shortner-cli/storage"
)

func TestRecordHistoryAndStats(t *testing.T) {
	defer secrets.UseBackend(secrets.MemoryBackend{"boost-cli/T": "hidden-value"})()
	r := newRunner(t, "aliases:\n  call: echo {{secret:T}} {{who}}\n")
	run(t, r, "call", Request{Values: map[string]string{"who": "me"}, Extra: []string{"x"}})
	entries, _ := storage.ReadHistory()
	if len(entries) != 1 {
		t.Fatal(entries)
	}
	e := entries[0]
	if e.Name != "call" || e.Kind != "alias" || e.Values["who"] != "me" || e.Args[0] != "x" {
		t.Fatalf("%+v", e)
	}
	if strings.Contains(e.Command, "hidden-value") {
		t.Fatal("secrets must never be written to history")
	}
	if storage.LoadState().Stat("call").Runs != 1 {
		t.Fatal("stats")
	}
}

func TestShellStepsAreNotCounted(t *testing.T) {
	r := newRunner(t, "aliases:\n  wf: [\"echo inline\"]\n")
	run(t, r, "wf", Request{})
	st := storage.LoadState()
	if _, ok := st.Stats["echo inline"]; ok {
		t.Fatal("inline commands should not get stats")
	}
	if st.Stat("wf").Runs != 1 {
		t.Fatal("workflow counted")
	}
}

func TestCleanupLogs(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a-1.log", "a-2.log", "a-3.log", "b-1.log"} {
		os.WriteFile(filepath.Join(dir, n), nil, 0o644)
	}
	cleanupLogs(dir, "a-", 2)
	entries, _ := os.ReadDir(dir)
	if len(entries) != 3 {
		t.Fatal(entries)
	}
}
