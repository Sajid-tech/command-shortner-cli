package shell

import (
	"context"
	"os/exec"
	"strings"
	"testing"
)

func TestZshArgs(t *testing.T) {
	s := FromPath("/bin/zsh")
	if s.Kind != KindPosix || strings.Join(s.Args, " ") != "-o nonomatch -c" {
		t.Fatalf("%#v", s)
	}
}

func TestZshPassesUnmatchedPatternsLikeBash(t *testing.T) {
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh not installed")
	}
	cmd := FromPath(zsh).Command(context.Background(), "echo http://localhost:3000/users?id=1 && echo no-*-match-here")
	cmd.Dir = t.TempDir()
	out, err := cmd.CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "http://localhost:3000/users?id=1\nno-*-match-here" {
		t.Fatalf("zsh must not fail with 'no matches found': %v\n%s", err, out)
	}
}
