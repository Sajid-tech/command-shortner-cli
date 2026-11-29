package engine

import (
	"reflect"
	"testing"
)

func TestParseFlagsShortcutMode(t *testing.T) {
	f, err := ParseFlags([]string{"--dry-run", "-5", "msg=hi", "@prod", "@types/node", "@latest", "--env", "staging", "--log", "--resume", "--", "--yes"}, false, map[string]bool{"prod": true})
	if err != nil {
		t.Fatal(err)
	}
	if !f.DryRun || f.Yes || f.Env != "staging" || !f.Log || !f.Resume {
		t.Fatalf("%+v", f)
	}
	if !reflect.DeepEqual(f.Hosts, []string{"prod"}) {
		t.Fatalf("hosts %v", f.Hosts)
	}
	if !reflect.DeepEqual(f.Rest, []string{"-5", "msg=hi", "@types/node", "@latest"}) || !reflect.DeepEqual(f.Forced, []string{"--yes"}) {
		t.Fatalf("rest %v forced %v", f.Rest, f.Forced)
	}
}

func TestParseFlagsRunMode(t *testing.T) {
	f, _ := ParseFlags([]string{"-s", "-y", "-n", "-e", "qa", "-h"}, true, nil)
	if !f.Silent || !f.Yes || !f.DryRun || f.Env != "qa" || !f.Help {
		t.Fatalf("%+v", f)
	}
	pass, _ := ParseFlags([]string{"-s", "-h"}, false, nil)
	if pass.Silent || pass.Help || len(pass.Rest) != 2 {
		t.Fatal("short flags pass through in shortcut mode")
	}
	if _, err := ParseFlags([]string{"--env"}, false, nil); err == nil {
		t.Fatal("--env needs a value")
	}
	eq, _ := ParseFlags([]string{"--env=prod"}, false, nil)
	if eq.Env != "prod" {
		t.Fatal("--env=")
	}
}

func TestHosts(t *testing.T) {
	f, _ := ParseFlags([]string{"@all", "@me@server.com", "@10.0.0.1", "@unknown"}, false, nil)
	if !reflect.DeepEqual(f.Hosts, []string{"all", "me@server.com", "10.0.0.1"}) || f.Rest[0] != "@unknown" {
		t.Fatalf("%+v", f)
	}
}

func TestSplitValues(t *testing.T) {
	values, extra := SplitValues([]string{"message=fix bug", "FOO=bar", "-v"}, map[string]bool{"message": true})
	if values["message"] != "fix bug" || !reflect.DeepEqual(extra, []string{"FOO=bar", "-v"}) {
		t.Fatalf("%v %v", values, extra)
	}
}
