package engine

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/secrets"
)

func TestPrepareRendersValuesArgsAndSecrets(t *testing.T) {
	defer secrets.UseBackend(secrets.MemoryBackend{"boost-cli/TOKEN": "s3cret"})()
	r := newRunner(t, "aliases:\n  api: curl -H 'Bearer {{secret:TOKEN}}' {{url}}\n")
	tg, _ := r.Resolve("api")
	req := &Request{Values: map[string]string{"url": "x.io"}, Extra: []string{"-v", "a b"}}
	p, err := r.Prepare(context.Background(), tg, req)
	if err != nil {
		t.Fatal(err)
	}
	if p.command != "curl -H 'Bearer s3cret' x.io -v 'a b'" {
		t.Fatal(p.command)
	}
	if strings.Contains(p.display, "s3cret") || !strings.Contains(p.display, "••••") {
		t.Fatal("display must hide secrets: " + p.display)
	}
}

func TestPrepareProfileAndOS(t *testing.T) {
	r := newRunner(t, `aliases:
  show: echo $URL
  winonly:
    run:
      windows: dir
envs:
  staging: {vars: {URL: https://staging}}
`)
	tg, _ := r.Resolve("show")
	p, err := r.Prepare(context.Background(), tg, &Request{Values: map[string]string{}, Flags: Flags{Env: "staging"}})
	if err != nil || p.env["URL"] != "https://staging" || p.env["BOOST_ENV"] != "staging" {
		t.Fatalf("%+v %v", p, err)
	}
	if _, err := r.Prepare(context.Background(), tg, &Request{Values: map[string]string{}, Flags: Flags{Env: "nope"}}); err == nil || !strings.Contains(err.Error(), "available: staging") {
		t.Fatal(err)
	}
	win, _ := r.Resolve("winonly")
	if _, err := r.Prepare(context.Background(), win, &Request{Values: map[string]string{}}); err == nil && !strings.Contains(win.Template(false), "dir") {
		t.Fatal("missing OS command should fail")
	}
}

func TestPrepareGuards(t *testing.T) {
	r := newRunner(t, "aliases:\n  g:\n    run: echo\n    require:\n      tools: [no-such-tool-xyz]\n")
	tg, _ := r.Resolve("g")
	_, err := r.Prepare(context.Background(), tg, &Request{Values: map[string]string{}})
	var ge GuardError
	if !errors.As(err, &ge) || ge.Failed[0].Name != "no-such-tool-xyz" || !strings.Contains(ge.Error(), "not installed") {
		t.Fatal(err)
	}
}
