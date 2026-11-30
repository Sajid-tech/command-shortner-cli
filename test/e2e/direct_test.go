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

func TestTypeAliasWithoutBoostInOldBash(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not installed")
	}
	e := newEnv(t)
	e.config("aliases:\n  hello: echo hello from function\n  cat: echo never\n")
	if filepath.Base(binary) != "boost" {
		t.Skip("binary name differs")
	}
	script := `
unset -f command_not_found_handle
eval "$(boost __functions bash)"
hello
type cat | head -1
`
	cmd := exec.Command(bash, "--norc", "--noprofile", "-c", script)
	cmd.Dir = e.dir
	cmd.Env = append(e.vars, "PATH="+filepath.Dir(binary)+":"+pathOf(e.vars))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	text := string(out)
	expect(t, text, "hello from function")
	if strings.Contains(text, "never") || strings.Contains(text, "cat is a function") {
		t.Fatalf("real commands always win over aliases:\n%s", text)
	}
}

func TestFullBashSetupSourcesCleanly(t *testing.T) {
	e := newEnv(t)
	if filepath.Base(binary) != "boost" {
		t.Skip("binary name differs")
	}
	for _, bash := range []string{"/bin/bash", "/usr/bin/bash"} {
		if _, err := exec.LookPath(bash); err != nil {
			continue
		}
		e.config("aliases:\n  hello: echo hello in $BASH_VERSION\n")
		script := `
eval "$(boost shell bash)" || exit 9
hello
`
		cmd := exec.Command(bash, "--norc", "--noprofile", "-c", script)
		cmd.Dir = e.dir
		cmd.Env = append(e.vars, "PATH="+filepath.Dir(binary)+":"+pathOf(e.vars))
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "hello in") {
			t.Fatalf("%s: %v\n%s", bash, err, out)
		}
		for _, bad := range []string{"syntax error", "command not found", "bad substitution", "invalid option"} {
			if strings.Contains(string(out), bad) {
				t.Fatalf("%s printed %q while loading:\n%s", bash, bad, out)
			}
		}
		return
	}
	t.Skip("bash not installed")
}

func TestTypeAliasWithoutBoostInZsh(t *testing.T) {
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh not installed")
	}
	e := newEnv(t)
	if filepath.Base(binary) != "boost" {
		t.Skip("binary name differs")
	}
	e.config("aliases:\n  hello: echo hello from zsh\n  api: echo http://localhost/users?id=1\n")
	script := `
eval "$(boost shell zsh)"
hello
api
not_a_real_command_xyz
echo "exit=$?"
`
	cmd := exec.Command(zsh, "-f", "-c", script)
	cmd.Dir = e.dir
	cmd.Env = append(e.vars, "PATH="+filepath.Dir(binary)+":"+pathOf(e.vars), "BOOST_SHELL="+zsh)
	out, _ := cmd.CombinedOutput()
	text := string(out)
	expect(t, text, "hello from zsh", "http://localhost/users?id=1", "exit=127")
	for _, bad := range []string{"compdef", "no matches found"} {
		if strings.Contains(text, bad) {
			t.Fatalf("zsh printed %q:\n%s", bad, text)
		}
	}
}
