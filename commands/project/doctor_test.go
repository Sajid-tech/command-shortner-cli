package project_test

import (
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestDoctor(t *testing.T) {
	setup(t, "")
	if r := cli.MustRun(t, "doctor"); !strings.Contains(r.Err, "No checks defined") {
		t.Fatal(r.All())
	}
	testutil.Project(t, map[string]string{".boost.yaml": "setup:\n  check:\n    sh: \"*\"\n    files: [.env]\n  steps: [touch .env]\n"})
	r := cli.Run(t, "doctor")
	if r.Code != 1 || !strings.Contains(r.Out, "✖ .env") || !strings.Contains(r.Err, "boost setup") {
		t.Fatal(r.All())
	}
	testutil.Files(t, ".", map[string]string{".env": ""})
	if r := cli.MustRun(t, "doctor"); !strings.Contains(r.Out, "Everything looks good") {
		t.Fatal(r.Out)
	}
}
