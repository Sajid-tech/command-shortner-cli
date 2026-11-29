package shell

import (
	"regexp"
	"strings"
)

var safeArg = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)

func (s Shell) Quote(arg string) string {
	if arg != "" && safeArg.MatchString(arg) {
		return arg
	}
	switch s.Kind {
	case KindPowerShell:
		return "'" + strings.ReplaceAll(arg, "'", "''") + "'"
	case KindCmd:
		return `"` + strings.ReplaceAll(arg, `"`, `""`) + `"`
	case KindFish:
		return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(arg) + "'"
	default:
		return "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
	}
}

func QuotePosix(arg string) string { return Shell{Kind: KindPosix}.Quote(arg) }

func (s Shell) Join(args []string) string {
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = s.Quote(a)
	}
	return strings.Join(out, " ")
}

func JoinPosix(args []string) string { return Shell{Kind: KindPosix}.Join(args) }
