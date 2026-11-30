package cli

import (
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil"
)

func TestRunCapturesOutputAndCode(t *testing.T) {
	testutil.Home(t)
	r := MustRun(t, "add", "hi", "echo hi")
	if r.Code != 0 || !strings.Contains(r.All(), "hi") {
		t.Fatalf("%+v", r)
	}
	if bad := Run(t, "__has", "nope"); bad.Code != 1 {
		t.Fatalf("exit code: %+v", bad)
	}
	if r := MustRun(t, "list"); !strings.Contains(r.Out, "hi") {
		t.Fatal(r.All())
	}
}
