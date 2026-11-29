package e2e

import (
	"testing"
	"time"
)

func TestStackLifecycle(t *testing.T) {
	e := newEnv(t)
	e.write(".boost.yaml", "stack:\n  db: sh -c 'echo db-up; sleep 30'\n  api:\n    run: sh -c 'echo api-up; sleep 30'\n    wait_for: db\n")
	e.ok("up", "-d")
	time.Sleep(1500 * time.Millisecond)
	expect(t, e.ok("ps").out, "api", "db", "running")
	expect(t, e.ok("logs", "api").out, "api-up")
	expect(t, e.ok("stop", "api").out, "Stopped api")
	expect(t, e.ok("ps").out, "stopped")
	expect(t, e.ok("stop").out, "Stopped db")
}
