package shell

import (
	"fmt"
	"os/exec"
	"strings"
)

var builtins = map[string]bool{
	"alias": true, "bg": true, "bind": true, "break": true, "builtin": true, "case": true, "cd": true,
	"command": true, "continue": true, "declare": true, "do": true, "done": true, "echo": true, "elif": true,
	"else": true, "esac": true, "eval": true, "exec": true, "exit": true, "export": true, "false": true,
	"fc": true, "fg": true, "fi": true, "for": true, "function": true, "getopts": true, "hash": true,
	"help": true, "history": true, "if": true, "in": true, "jobs": true, "kill": true, "let": true,
	"local": true, "logout": true, "popd": true, "printf": true, "pushd": true, "pwd": true, "read": true,
	"readonly": true, "return": true, "select": true, "set": true, "shift": true, "source": true,
	"test": true, "then": true, "time": true, "times": true, "trap": true, "true": true, "type": true,
	"typeset": true, "ulimit": true, "umask": true, "unalias": true, "unset": true, "until": true,
	"wait": true, "while": true, "cls": true, "dir": true, "copy": true, "del": true, "move": true,
	"ren": true, "md": true, "rd": true, "start": true, "where": true,
}

var LookPath = exec.LookPath

type Clash struct {
	Name   string
	Reason string
}

func (c Clash) Message() string {
	return fmt.Sprintf("%q is already %s on your computer, so typing %s on its own runs that, not your alias. You can still run your alias with: boost %s", c.Name, c.Reason, c.Name, c.Name)
}

func FindClash(name string) (Clash, bool) {
	if builtins[strings.ToLower(name)] {
		return Clash{Name: name, Reason: "a shell command"}, true
	}
	if path, err := LookPath(name); err == nil && path != "" {
		return Clash{Name: name, Reason: "a program (" + path + ")"}, true
	}
	return Clash{}, false
}
