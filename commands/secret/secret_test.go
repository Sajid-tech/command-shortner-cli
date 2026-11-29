package secret_test

import (
	"os"
	"strings"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/secrets"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestSecretLifecycle(t *testing.T) {
	setup(t, "aliases:\n  call: echo token={{secret:API_TOKEN}}\n")
	defer secrets.UseBackend(secrets.MemoryBackend{})()
	if r := cli.MustRun(t, "secret", "list"); !strings.Contains(r.Out, "No secrets") {
		t.Fatal(r.Out)
	}
	cli.MustRun(t, "secret", "set", "API_TOKEN", "abcdefghijkl")
	if r := cli.MustRun(t, "secret", "get", "API_TOKEN"); !strings.Contains(r.Out, "ab••••••••kl") || strings.Contains(r.Out, "abcdefghijkl") {
		t.Fatal(r.Out)
	}
	if r := cli.MustRun(t, "secret", "get", "API_TOKEN", "--show"); r.Out != "abcdefghijkl\n" {
		t.Fatal(r.Out)
	}
	if r := cli.MustRun(t, "secret", "list"); !strings.Contains(r.Out, "API_TOKEN") {
		t.Fatal(r.Out)
	}
	r := cli.MustRun(t, "call")
	if !strings.Contains(r.Out, "token=abcdefghijkl") || strings.Contains(r.Err, "abcdefghijkl") {
		t.Fatal("the command gets the secret but the screen does not:\n" + r.All())
	}
	cli.MustRun(t, "secret", "rm", "API_TOKEN")
	if r := cli.Run(t, "secret", "rm", "API_TOKEN"); r.Code == 0 {
		t.Fatal("already deleted")
	}
	if r := cli.Run(t, "call"); r.Code == 0 || !strings.Contains(r.Err, "boost secret set API_TOKEN") {
		t.Fatal(r.Err)
	}
}

func TestSecretFromStdin(t *testing.T) {
	setup(t, "")
	defer secrets.UseBackend(secrets.MemoryBackend{})()
	f, _ := os.CreateTemp(t.TempDir(), "in")
	f.WriteString("piped-value\n")
	f.Seek(0, 0)
	old := os.Stdin
	os.Stdin = f
	defer func() { os.Stdin = old }()
	cli.MustRun(t, "secret", "set", "PIPED")
	if v, _ := secrets.Get("PIPED"); v != "piped-value" {
		t.Fatal(v)
	}
}
