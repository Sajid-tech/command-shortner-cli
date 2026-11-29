package stack

import (
	"os"
	"testing"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/shell"
	"github.com/Sajid-tech/command-shortner-cli/testutil"
)

func TestRegistrySaveLoadAndStatus(t *testing.T) {
	s := newStack(t, "stack:\n  db: echo\n  api: echo\n")
	reg := s.Load()
	reg.Services["db"] = &ProcInfo{PID: os.Getpid(), Started: time.Now()}
	reg.Services["api"] = &ProcInfo{PID: 999999}
	s.save(reg)
	time.Sleep(20 * time.Millisecond)
	st := s.Status()
	if len(st) != 2 || st[0].Name != "api" || st[0].Running || !st[1].Running || st[1].Uptime < 20*time.Millisecond {
		t.Fatalf("%+v", st)
	}
	if s.HasLog("db") {
		t.Fatal("no log yet")
	}
}

func TestProcessesFromBeforeBootAreNotRunning(t *testing.T) {
	if _, ok := shell.BootTime(); !ok {
		t.Skip("boot time is not available on this system")
	}
	p := &ProcInfo{PID: os.Getpid(), Started: time.Unix(1, 0)}
	if p.Running() {
		t.Fatal("a process saved before the last boot must be treated as gone, even if its PID is in use")
	}
	if !(&ProcInfo{PID: os.Getpid(), Started: time.Now()}).Running() {
		t.Fatal("a current process is running")
	}
	var missing *ProcInfo
	if missing.Running() {
		t.Fatal("nil entry")
	}
}

func TestNewWithoutStack(t *testing.T) {
	testutil.Home(t)
	ws, _ := config.LoadFrom(t.TempDir())
	if _, err := New(ws); err == nil {
		t.Fatal("no stack section")
	}
}

func TestStateIsPerProject(t *testing.T) {
	a := newStack(t, "stack:\n  x: echo\n")
	b := newStack(t, "stack:\n  x: echo\n")
	if a.stateDir() == b.stateDir() {
		t.Fatal("two projects must not share running state")
	}
}
