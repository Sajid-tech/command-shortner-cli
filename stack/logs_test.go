package stack

import (
	"bytes"
	"context"
	"os"
	"testing"
	"time"
)

func TestLogs(t *testing.T) {
	s := newStack(t, "stack:\n  api: echo\n")
	if err := s.Logs(context.Background(), "api", false, &bytes.Buffer{}); err == nil {
		t.Fatal("no logs yet")
	}
	os.MkdirAll(s.stateDir(), 0o755)
	os.WriteFile(s.LogPath("api"), []byte("line one\n"), 0o644)
	var buf bytes.Buffer
	if err := s.Logs(context.Background(), "api", false, &buf); err != nil || buf.String() != "line one\n" {
		t.Fatal(buf.String(), err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()
	var follow bytes.Buffer
	go func() {
		time.Sleep(200 * time.Millisecond)
		f, _ := os.OpenFile(s.LogPath("api"), os.O_APPEND|os.O_WRONLY, 0o644)
		f.WriteString("line two\n")
		f.Close()
	}()
	s.Logs(ctx, "api", true, &follow)
	if follow.String() != "line one\nline two\n" {
		t.Fatalf("%q", follow.String())
	}
}
