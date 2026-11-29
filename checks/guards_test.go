package checks

import (
	"errors"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/domain"
)

func fakeGit(t *testing.T, branch, status string, isRepo bool) {
	t.Helper()
	old := GitOutput
	t.Cleanup(func() { GitOutput = old })
	GitOutput = func(dir string, args ...string) (string, error) {
		if !isRepo {
			return "", errors.New("not a repo")
		}
		if args[0] == "rev-parse" {
			return branch, nil
		}
		return status, nil
	}
}

func TestGuardsPass(t *testing.T) {
	fakeGit(t, "main", "", true)
	res := Guards(&domain.Require{Branch: "main", CleanGit: true}, t.TempDir())
	if len(Failed(res)) != 0 || len(res) != 2 {
		t.Fatalf("%+v", res)
	}
}

func TestGuardsFail(t *testing.T) {
	fakeGit(t, "feature/x", " M a.go\n?? b.go", true)
	failed := Failed(Guards(&domain.Require{Branch: "main", CleanGit: true, Files: domain.StringList{"missing.txt"}, Env: domain.StringList{"BOOST_NOPE_XYZ"}}, t.TempDir()))
	if len(failed) != 4 {
		t.Fatalf("%+v", failed)
	}
	if failed[0].Detail != `you are on branch "feature/x", this needs "main"` || failed[1].Detail != "you have 2 uncommitted change(s)" {
		t.Fatalf("%+v", failed)
	}
}

func TestGuardsOutsideRepo(t *testing.T) {
	fakeGit(t, "", "", false)
	failed := Failed(Guards(&domain.Require{Branch: "main", CleanGit: true}, t.TempDir()))
	if len(failed) != 2 || failed[0].Detail != "not a git repository" {
		t.Fatalf("%+v", failed)
	}
	if Guards(nil, "") != nil {
		t.Fatal("nil require")
	}
}
