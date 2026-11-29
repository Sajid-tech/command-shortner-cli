package checks

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/domain"
)

var GitOutput = func(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

func Guards(r *domain.Require, dir string) []Result {
	if r.IsZero() {
		return nil
	}
	var out []Result
	if r.Branch != "" {
		out = append(out, branch(dir, r.Branch))
	}
	if r.CleanGit {
		out = append(out, cleanGit(dir))
	}
	for _, t := range r.Tools {
		out = append(out, Tool(t, ""))
	}
	for _, f := range r.Files {
		out = append(out, File(dir, f))
	}
	for _, e := range r.Env {
		out = append(out, Env(e))
	}
	return out
}

func branch(dir, want string) Result {
	current, err := GitOutput(dir, "rev-parse", "--abbrev-ref", "HEAD")
	switch {
	case err != nil:
		return Result{Name: "branch", OK: false, Detail: "not a git repository"}
	case current != want:
		return Result{Name: "branch", OK: false, Detail: fmt.Sprintf("you are on branch %q, this needs %q", current, want)}
	}
	return Result{Name: "branch", OK: true, Detail: current}
}

func cleanGit(dir string) Result {
	status, err := GitOutput(dir, "status", "--porcelain")
	switch {
	case err != nil:
		return Result{Name: "clean git", OK: false, Detail: "not a git repository"}
	case status != "":
		n := len(strings.Split(status, "\n"))
		return Result{Name: "clean git", OK: false, Detail: fmt.Sprintf("you have %d uncommitted change(s)", n)}
	}
	return Result{Name: "clean git", OK: true, Detail: "no uncommitted changes"}
}
