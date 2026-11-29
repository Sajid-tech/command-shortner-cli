package stack

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/shell"
)

func TestUpDetachedPsAndStop(t *testing.T) {
	s := newStack(t, "stack:\n  sleeper: sleep 30\n  other: sleep 30\n")
	if err := s.Up(context.Background(), []string{"sleeper"}, true); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	st := s.Status()
	var pid int
	for _, x := range st {
		if x.Name == "sleeper" {
			if !x.Running {
				t.Fatal("should be running")
			}
			pid = x.PID
		}
		if x.Name == "other" && x.Running {
			t.Fatal("other was not asked for")
		}
	}
	if err := s.Up(context.Background(), []string{"sleeper"}, true); err == nil || !strings.Contains(err.Error(), "already running") {
		t.Fatal("double start")
	}
	stopped, err := s.Stop(nil)
	if err != nil || len(stopped) != 1 || stopped[0] != "sleeper" {
		t.Fatal(stopped, err)
	}
	time.Sleep(200 * time.Millisecond)
	if shell.Alive(pid) {
		t.Fatal("process still alive after stop")
	}
	if _, err := s.Stop([]string{"ghost"}); err == nil {
		t.Fatal("unknown service")
	}
}

func TestUpForegroundExitsWhenServicesFinish(t *testing.T) {
	s := newStack(t, "stack:\n  once: echo finished-once\n")
	done := make(chan error, 1)
	go func() { done <- s.Up(context.Background(), nil, false) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Up did not return after all services exited")
	}
	if !s.HasLog("once") {
		t.Fatal("log should be written")
	}
}
