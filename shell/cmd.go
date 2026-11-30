package shell

import (
	"os"
	"path/filepath"
	"strings"
)

var cmdBuiltins = map[string]bool{
	"assoc": true, "break": true, "call": true, "cd": true, "chdir": true, "cls": true, "color": true,
	"copy": true, "date": true, "del": true, "dir": true, "echo": true, "endlocal": true, "erase": true,
	"exit": true, "for": true, "ftype": true, "goto": true, "if": true, "md": true, "mkdir": true,
	"mklink": true, "move": true, "path": true, "pause": true, "popd": true, "prompt": true, "pushd": true,
	"rd": true, "rem": true, "ren": true, "rename": true, "rmdir": true, "set": true, "setlocal": true,
	"shift": true, "start": true, "time": true, "title": true, "type": true, "ver": true, "verify": true,
	"vol": true,
}

var runnableByCmd = map[string]bool{".exe": true, ".com": true, ".bat": true, ".cmd": true}

const (
	unsafeForCmdAnywhere = "$%`\r\n"
	unsafeForCmdOutside  = "'^;{}()@"
)

func CmdPath() string {
	if p := os.Getenv("ComSpec"); p != "" {
		return p
	}
	return "cmd.exe"
}

func CmdCanRun(command string, lookPath func(string) (string, error)) bool {
	if strings.TrimSpace(command) == "" || strings.ContainsAny(command, unsafeForCmdAnywhere) {
		return false
	}
	segments, ok := splitCmdPipeline(command)
	if !ok {
		return false
	}
	for _, seg := range segments {
		name := firstWord(seg)
		if name == "" || strings.Contains(name, "=") {
			return false
		}
		base := strings.ToLower(strings.TrimSuffix(filepath.Base(name), filepath.Ext(name)))
		if cmdBuiltins[strings.ToLower(name)] || cmdBuiltins[base] {
			return false
		}
		path, err := lookPath(name)
		if err != nil || !runnableByCmd[strings.ToLower(filepath.Ext(path))] {
			return false
		}
	}
	return true
}

func splitCmdPipeline(command string) ([]string, bool) {
	var segments []string
	var cur strings.Builder
	inQuote := false
	end := func() bool {
		text := strings.TrimSpace(cur.String())
		cur.Reset()
		if text == "" {
			return false
		}
		segments = append(segments, text)
		return true
	}
	for i := 0; i < len(command); i++ {
		c := command[i]
		if c == '"' {
			inQuote = !inQuote
			cur.WriteByte(c)
			continue
		}
		if inQuote {
			cur.WriteByte(c)
			continue
		}
		if strings.IndexByte(unsafeForCmdOutside, c) >= 0 {
			return nil, false
		}
		switch {
		case (c == '&' || c == '|') && i+1 < len(command) && command[i+1] == c:
			if !end() {
				return nil, false
			}
			i++
		case c == '|':
			if !end() {
				return nil, false
			}
		case c == '&':
			if i == 0 || command[i-1] != '>' {
				return nil, false
			}
			cur.WriteByte(c)
		default:
			cur.WriteByte(c)
		}
	}
	if inQuote || !end() {
		return nil, false
	}
	return segments, true
}

func firstWord(segment string) string {
	segment = strings.TrimSpace(segment)
	if strings.HasPrefix(segment, `"`) {
		if end := strings.IndexByte(segment[1:], '"'); end >= 0 {
			return segment[1 : end+1]
		}
		return ""
	}
	if i := strings.IndexAny(segment, " \t<>"); i >= 0 {
		return segment[:i]
	}
	return segment
}
