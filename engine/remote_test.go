package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fakeSSH(t *testing.T) {
	t.Helper()
	bin := t.TempDir()
	script := "#!/bin/sh\nfor last; do :; done\nhost=\"\"\nfor a; do case \"$a\" in -*|BatchMode=yes) ;; *) [ -z \"$host\" ] && host=$a ;; esac; done\necho \"ssh-to=$host cmd=$last\"\n"
	os.WriteFile(filepath.Join(bin, "ssh"), []byte(script), 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestRemoteSingleAndGroups(t *testing.T) {
	fakeSSH(t)
	r := newRunner(t, `aliases:
  disk:
    run:
      linux: df -h
      default: df
    cwd: /srv/app
    env: {MODE: prod}
hosts:
  web: deploy@10.0.0.1
  workers: [w@10.0.0.2, w@10.0.0.3]
settings:
  notify_after: -1
`)
	code, out, err := run(t, r, "disk", Request{Flags: Flags{Hosts: []string{"web"}}})
	if err != nil || code != 0 || !strings.Contains(out, "ssh-to=deploy@10.0.0.1 cmd=cd /srv/app && export MODE=prod && df -h") {
		t.Fatal(out, err)
	}
	_, out, _ = run(t, r, "disk", Request{Flags: Flags{Hosts: []string{"all"}}})
	for _, h := range []string{"[deploy@10.0.0.1]", "[w@10.0.0.2]", "[w@10.0.0.3]"} {
		if !strings.Contains(out, h) {
			t.Errorf("missing %s in\n%s", h, out)
		}
	}
}

func TestResolveHosts(t *testing.T) {
	r := newRunner(t, "hosts:\n  web: [a, b]\n")
	got, _ := r.resolveHosts([]string{"web", "a", "raw@x"})
	if strings.Join(got, ",") != "a,b,raw@x" {
		t.Fatal(got)
	}
	empty := newRunner(t, "aliases: {}\n")
	if _, err := empty.resolveHosts([]string{"all"}); err == nil {
		t.Fatal("@all without hosts")
	}
}
