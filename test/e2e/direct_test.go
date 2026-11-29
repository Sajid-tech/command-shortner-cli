package e2e

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypeAliasWithoutBoostInBash(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not installed")
	}
	if v, _ := exec.Command(bash, "-c", "echo ${BASH_VERSINFO[0]}").Output(); strings.TrimSpace(string(v)) < "4" {
		t.Skip("bash 4 or newer is needed to type aliases without boost")
	}
	e := newEnv(t)
	e.config("aliases:\n  hello: echo hello direct\n  greet: echo \"hi {{name=you}}\"\n")
	binDir := filepath.Dir(binary)
	if filepath.Base(binary) != "boost" {
		t.Skip("binary name differs")
	}
	script := `
command_not_found_handle() { echo "previous handler: $1"; return 127; }
eval "$(boost shell bash)"
hello
greet name=Sam
boost hello
not_a_real_command_xyz
echo "exit=$?"
eval "$(boost shell bash)"
hello
`
	cmd := exec.Command(bash, "--norc", "--noprofile", "-c", script)
	cmd.Dir = e.dir
	cmd.Env = append(e.vars, "PATH="+binDir+":"+pathOf(e.vars))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	text := string(out)
	expect(t, text, "hello direct", "hi Sam", "previous handler: not_a_real_command_xyz", "exit=127")
	if strings.Count(text, "\nhello direct\n")+boolToInt(strings.HasPrefix(text, "hello direct\n")) != 3 {
		t.Fatalf("typing the alias, boost <alias>, and re-sourcing should all work:\n%s", text)
	}
}

func pathOf(vars []string) string {
	for _, v := range vars {
		if strings.HasPrefix(v, "PATH=") {
			return strings.TrimPrefix(v, "PATH=")
		}
	}
	return ""
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
