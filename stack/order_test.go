package stack

import (
	"strings"
	"testing"
)

const orderYAML = `stack:
  db: echo db
  cache: echo cache
  api:
    run: echo api
    wait_for: [db, cache]
  web:
    run: echo web
    wait_for: api
    cwd: web
`

func TestOrderRespectsWaitFor(t *testing.T) {
	s := newStack(t, orderYAML)
	order, err := s.Order(nil)
	if err != nil {
		t.Fatal(err)
	}
	pos := map[string]int{}
	for i, n := range order {
		pos[n] = i
	}
	if len(order) != 4 || pos["api"] < pos["db"] || pos["api"] < pos["cache"] || pos["web"] < pos["api"] {
		t.Fatal(order)
	}
}

func TestOrderOnlyIncludesDependencies(t *testing.T) {
	s := newStack(t, orderYAML)
	order, _ := s.Order([]string{"api"})
	if strings.Join(order, ",") != "cache,db,api" {
		t.Fatal(order)
	}
	if _, err := s.Order([]string{"nope"}); err == nil {
		t.Fatal("unknown service")
	}
}

func TestOrderLoopAndUnknownDependency(t *testing.T) {
	s := newStack(t, "stack:\n  a: {run: x, wait_for: b}\n  b: {run: y, wait_for: a}\n")
	if _, err := s.Order(nil); err == nil || !strings.Contains(err.Error(), "loop") {
		t.Fatal(err)
	}
	s = newStack(t, "stack:\n  a: {run: x, wait_for: ghost}\n")
	if _, err := s.Order(nil); err == nil || !strings.Contains(err.Error(), "ghost") {
		t.Fatal(err)
	}
}

func TestServiceDir(t *testing.T) {
	s := newStack(t, orderYAML)
	if !strings.HasSuffix(s.serviceDir(s.Services["web"]), "web") || s.serviceDir(s.Services["db"]) != s.Dir {
		t.Fatal("service dir")
	}
}
