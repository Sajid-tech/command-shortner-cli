package e2e

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "boost-e2e-*")
	if err != nil {
		panic(err)
	}
	binary = filepath.Join(dir, "boost")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.Command("go", "build", "-ldflags", "-X github.com/Sajid-tech/command-shortner-cli/version.Version=9.9.9-e2e", "-o", binary, "./cmd/boost")
	build.Dir = repoRoot()
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "building boost failed: %v\n%s", err, out)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func repoRoot() string {
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		dir = filepath.Dir(dir)
	}
}

type env struct {
	t    *testing.T
	home string
	dir  string
	vars []string
}

func newEnv(t *testing.T) *env {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("e2e tests use a POSIX shell")
	}
	root := t.TempDir()
	e := &env{t: t, home: filepath.Join(root, "boost"), dir: filepath.Join(root, "work")}
	userHome := filepath.Join(root, "user")
	for _, d := range []string{e.home, e.dir, userHome} {
		os.MkdirAll(d, 0o755)
	}
	e.vars = []string{
		"HOME=" + userHome, "XDG_CONFIG_HOME=" + filepath.Join(userHome, ".config"), "BOOST_HOME=" + e.home,
		"BOOST_NO_UPDATE_CHECK=1", "BOOST_SHELL=/bin/sh", "PATH=" + os.Getenv("PATH"), "TERM=dumb", "NO_COLOR=1",
	}
	return e
}

func (e *env) set(kv ...string) { e.vars = append(e.vars, kv...) }

func (e *env) write(name, content string) string {
	p := filepath.Join(e.dir, name)
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		e.t.Fatal(err)
	}
	return p
}

func (e *env) config(yamlText string) {
	os.WriteFile(filepath.Join(e.home, "config.yaml"), []byte(yamlText), 0o644)
}

type result struct {
	out, err string
	code     int
}

func (r result) all() string { return r.out + r.err }

func (e *env) run(args ...string) result {
	e.t.Helper()
	return e.runIn(e.dir, args...)
}

func (e *env) runIn(dir string, args ...string) result {
	e.t.Helper()
	cmd := exec.Command(binary, args...)
	cmd.Dir = dir
	cmd.Env = e.vars
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		e.t.Fatal(err)
	}
	return result{out: out.String(), err: errOut.String(), code: code}
}

func (e *env) ok(args ...string) result {
	e.t.Helper()
	r := e.run(args...)
	if r.code != 0 {
		e.t.Fatalf("boost %s exited %d\n%s", strings.Join(args, " "), r.code, r.all())
	}
	return r
}

func expect(t *testing.T, text string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(text, w) {
			t.Errorf("missing %q in output:\n%s", w, text)
		}
	}
}
