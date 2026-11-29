package checks

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

func fakeTools(t *testing.T, installed map[string]string, running map[string]bool) {
	t.Helper()
	oldLook, oldRun := LookPath, RunTool
	t.Cleanup(func() { LookPath, RunTool = oldLook, oldRun })
	LookPath = func(name string) (string, error) {
		if _, ok := installed[name]; ok {
			return "/usr/bin/" + name, nil
		}
		return "", errors.New("not found")
	}
	RunTool = func(ctx context.Context, name string, args ...string) ([]byte, error) {
		if len(args) > 0 && args[0] == "info" {
			if running[name] {
				return []byte("ok"), nil
			}
			return nil, errors.New("daemon down")
		}
		return []byte(name + " version " + installed[name]), nil
	}
}

func TestTool(t *testing.T) {
	fakeTools(t, map[string]string{"node": "22.3.0", "docker": "27.0.1", "weird": "unknown"}, map[string]bool{})
	cases := []struct {
		name, rule string
		ok         bool
		detail     string
	}{
		{"node", ">=20", true, "22.3.0"},
		{"node", ">=24", false, "needs >=24"},
		{"node", "*", true, "22.3.0"},
		{"missing", "", false, "not installed"},
		{"docker", "running", false, "not running"},
		{"weird", ">=1", false, "could not read version"},
		{"node", ">=x", false, "invalid version rule"},
	}
	for _, c := range cases {
		r := Tool(c.name, c.rule)
		if r.OK != c.ok || !strings.Contains(r.Detail, c.detail) {
			t.Errorf("%s %s: %+v", c.name, c.rule, r)
		}
	}
}

func TestDockerRunning(t *testing.T) {
	fakeTools(t, map[string]string{"docker": "27.0.0"}, map[string]bool{"docker": true})
	if r := Tool("docker", "running"); !r.OK {
		t.Fatal(r)
	}
}

func TestFileAndEnv(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(dir+"/.env", nil, 0o644)
	if !File(dir, ".env").OK || File(dir, "nope").OK {
		t.Fatal("file")
	}
	t.Setenv("BOOST_T_SET", "1")
	if !Env("BOOST_T_SET").OK || Env("BOOST_T_UNSET_XYZ").OK {
		t.Fatal("env")
	}
	if len(Failed([]Result{{OK: true}, {OK: false}})) != 1 {
		t.Fatal("failed")
	}
}
