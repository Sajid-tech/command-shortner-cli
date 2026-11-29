package engine

import (
	"fmt"
	"regexp"
	"strings"
)

type Flags struct {
	Silent bool
	DryRun bool
	Yes    bool
	Log    bool
	Resume bool
	Help   bool
	Env    string
	Hosts  []string
	Rest   []string
	Forced []string
}

var hostToken = regexp.MustCompile(`^@[A-Za-z0-9_.@-]+$`)

var keyValue = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_-]*)=(.*)$`)

func ParseFlags(args []string, allowShort bool, knownHosts map[string]bool) (Flags, error) {
	var f Flags
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			f.Forced = append(f.Forced, args[i+1:]...)
			break
		}
		switch {
		case a == "--silent" || (allowShort && a == "-s"):
			f.Silent = true
		case a == "--dry-run" || (allowShort && a == "-n"):
			f.DryRun = true
		case a == "--yes" || (allowShort && a == "-y"):
			f.Yes = true
		case a == "--log":
			f.Log = true
		case a == "--resume":
			f.Resume = true
		case allowShort && (a == "--help" || a == "-h"):
			f.Help = true
		case a == "--env" || (allowShort && a == "-e"):
			if i+1 >= len(args) {
				return f, fmt.Errorf("%s needs an environment name", a)
			}
			i++
			f.Env = args[i]
		case strings.HasPrefix(a, "--env="):
			f.Env = strings.TrimPrefix(a, "--env=")
		case isHost(a, knownHosts):
			f.Hosts = append(f.Hosts, strings.TrimPrefix(a, "@"))
		default:
			f.Rest = append(f.Rest, a)
		}
	}
	return f, nil
}

func isHost(a string, known map[string]bool) bool {
	if !hostToken.MatchString(a) {
		return false
	}
	name := strings.TrimPrefix(a, "@")
	return known[name] || name == "all" || strings.Contains(name, "@") || strings.Count(name, ".") >= 1
}

func SplitValues(rest []string, varNames map[string]bool) (map[string]string, []string) {
	values := map[string]string{}
	var extra []string
	for _, a := range rest {
		if m := keyValue.FindStringSubmatch(a); m != nil && varNames[m[1]] {
			values[m[1]] = m[2]
			continue
		}
		extra = append(extra, a)
	}
	return values, extra
}
