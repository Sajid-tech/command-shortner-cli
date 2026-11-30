package shell

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func fakeWindowsPath(found map[string]string) func(string) (string, error) {
	return func(name string) (string, error) {
		if p, ok := found[strings.ToLower(name)]; ok {
			return p, nil
		}
		return "", errors.New("not found")
	}
}

var windowsTools = fakeWindowsPath(map[string]string{
	"git":                              `C:\Program Files\Git\cmd\git.exe`,
	"npm":                              `C:\Program Files\nodejs\npm.cmd`,
	"node":                             `C:\Program Files\nodejs\node.exe`,
	"findstr":                          `C:\Windows\System32\findstr.exe`,
	"code":                             `C:\Users\me\AppData\Local\Programs\code\bin\code.cmd`,
	"tool":                             `C:\tools\tool.ps1`,
	`c:\program files\nodejs\node.exe`: `C:\Program Files\nodejs\node.exe`,
	"echo":                             `C:\Program Files\Git\usr\bin\echo.exe`,
	"date":                             `C:\Program Files\Git\usr\bin\date.exe`,
})

func TestCmdCanRun(t *testing.T) {
	yes := []string{
		"git stash && git checkout dev && git pull && git stash pop",
		"git status",
		"npm run build && code .",
		`git commit -m "fix: it's done; really (yes) {ok}" && git push`,
		"git log --oneline | findstr fix",
		"npm test || git stash",
		"node app.js > out.txt 2>&1",
		`"C:\Program Files\nodejs\node.exe" -v`,
		"git log HEAD~1",
	}
	no := []string{
		"",
		"date && clear",
		"cd app && npm start",
		"echo hi && git status",
		"git commit -m 'msg with spaces'",
		"Get-ChildItem",
		"git status; git log",
		"$env:X = 1",
		"echo %PATH%",
		`git commit -m "costs $5"`,
		"git status & git log",
		"git status && ",
		"git status |",
		"(git status)",
		"tool run",
		"unknown-thing && git status",
		"FOO=1 node app.js",
		"git log --format=%h",
		"git status\ngit log",
		`git commit -m "open`,
		"npm run a ^&& b",
		"@git status",
	}
	for _, c := range yes {
		if !CmdCanRun(c, windowsTools) {
			t.Errorf("cmd should run %q", c)
		}
	}
	for _, c := range no {
		if CmdCanRun(c, windowsTools) {
			t.Errorf("cmd should not run %q", c)
		}
	}
}

func TestFirstWord(t *testing.T) {
	cases := map[string]string{"git status": "git", `"C:\a b\x.exe" -v`: `C:\a b\x.exe`, "node>out": "node", `"open`: "", "  npm\tci": "npm"}
	for in, want := range cases {
		if got := firstWord(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

func TestCmdLine(t *testing.T) {
	got := CmdLine(`C:\Windows\System32\cmd.exe`, []string{"/d", "/s", "/c"}, `git commit -m "a b"`)
	if got != `C:\Windows\System32\cmd.exe /d /s /c "git commit -m "a b""` {
		t.Fatal(got)
	}
	if !strings.HasPrefix(CmdLine(`C:\Program Files\cmd.exe`, nil, "x"), `"C:\Program Files\cmd.exe"`) {
		t.Fatal("quote path with spaces")
	}
}

func TestCmdPath(t *testing.T) {
	t.Setenv("ComSpec", `D:\cmd.exe`)
	if CmdPath() != `D:\cmd.exe` {
		t.Fatal("ComSpec")
	}
	t.Setenv("ComSpec", "")
	if CmdPath() != "cmd.exe" {
		t.Fatal("fallback")
	}
}

func TestWindowsDefaultAndFor(t *testing.T) {
	old := LookPath
	defer func() { LookPath = old }()
	LookPath = windowsTools

	legacy := windowsDefault(windowsTools)
	if legacy.Kind != KindPowerShell || !legacy.Legacy || !legacy.Auto || legacy.Path != "powershell" {
		t.Fatalf("no pwsh: %#v", legacy)
	}
	modern := windowsDefault(fakeWindowsPath(map[string]string{"pwsh": `C:\pwsh\pwsh.exe`}))
	if modern.Legacy || modern.Path != `C:\pwsh\pwsh.exe` || !modern.Auto {
		t.Fatalf("pwsh: %#v", modern)
	}

	t.Setenv("ComSpec", `C:\Windows\System32\cmd.exe`)
	if got := legacy.For("git stash && git pull"); got.Kind != KindCmd {
		t.Fatalf("plain program chain should use cmd: %#v", got)
	}
	if got := legacy.For("date && clear"); got.Kind != KindPowerShell {
		t.Fatalf("builtins need PowerShell: %#v", got)
	}
	chosen := FromPath("powershell")
	if got := chosen.For("git stash && git pull"); got.Kind != KindPowerShell {
		t.Fatal("a shell the user picked is always used")
	}
}

func TestCommandArgsPerShell(t *testing.T) {
	ps := FromPath("powershell").Command(context.Background(), "a && b")
	script := ps.Args[len(ps.Args)-1]
	if strings.Contains(script, "&&") || !strings.Contains(script, "$__boostOk") {
		t.Fatalf("Windows PowerShell must not see &&: %q", script)
	}
	pwsh := FromPath("pwsh").Command(context.Background(), "a && b")
	if !strings.HasPrefix(pwsh.Args[len(pwsh.Args)-1], "a && b") {
		t.Fatal("pwsh keeps &&")
	}
	cmd := FromPath("cmd").Command(context.Background(), `git commit -m "x"`)
	if cmd.Args[len(cmd.Args)-1] != `git commit -m "x"` {
		t.Fatal(cmd.Args)
	}
	sh := FromPath("/bin/sh").Command(context.Background(), "a && b")
	if sh.Args[len(sh.Args)-1] != "a && b" {
		t.Fatal("posix untouched")
	}
}
