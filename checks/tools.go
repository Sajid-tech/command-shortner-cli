package checks

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var LookPath = exec.LookPath

var RunTool = func(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).CombinedOutput()
}

func File(dir, name string) Result {
	p := name
	if !filepath.IsAbs(p) {
		p = filepath.Join(dir, p)
	}
	if _, err := os.Stat(p); err != nil {
		return Result{Name: name, OK: false, Detail: "missing"}
	}
	return Result{Name: name, OK: true, Detail: "found"}
}

func Env(name string) Result {
	if os.Getenv(name) == "" {
		return Result{Name: "$" + name, OK: false, Detail: "not set"}
	}
	return Result{Name: "$" + name, OK: true, Detail: "set"}
}

func Tool(name, constraint string) Result {
	constraint = strings.TrimSpace(constraint)
	if _, err := LookPath(name); err != nil {
		return Result{Name: name, OK: false, Detail: "not installed"}
	}
	if strings.EqualFold(constraint, "running") {
		if Running(name) {
			return Result{Name: name, OK: true, Detail: "running"}
		}
		return Result{Name: name, OK: false, Detail: "installed but not running"}
	}
	v := Version(name)
	if constraint == "" || constraint == "*" || strings.EqualFold(constraint, "installed") {
		if v == "" {
			v = "installed"
		}
		return Result{Name: name, OK: true, Detail: v}
	}
	if v == "" {
		return Result{Name: name, OK: false, Detail: "could not read version (needs " + constraint + ")"}
	}
	ok, err := Satisfies(v, constraint)
	if err != nil {
		return Result{Name: name, OK: false, Detail: err.Error()}
	}
	if !ok {
		return Result{Name: name, OK: false, Detail: fmt.Sprintf("%s installed, needs %s", v, constraint)}
	}
	return Result{Name: name, OK: true, Detail: v}
}

func Running(name string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	arg := "--version"
	if name == "docker" || name == "podman" {
		arg = "info"
	}
	_, err := RunTool(ctx, name, arg)
	return err == nil
}

func Version(name string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	args := [][]string{{"--version"}, {"version"}, {"-version"}}
	if name == "go" {
		args = [][]string{{"version"}}
	}
	for _, a := range args {
		out, err := RunTool(ctx, name, a...)
		if err != nil && len(out) == 0 {
			continue
		}
		if v := ExtractVersion(string(out)); v != "" {
			return v
		}
	}
	return ""
}
