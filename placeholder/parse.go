package placeholder

import (
	"regexp"
	"strings"
)

type Placeholder struct {
	Raw        string
	Name       string
	Default    string
	HasDefault bool
	Suggest    string
	Secret     bool
	Start      int
	End        int
}

type Var struct {
	Name       string
	Default    string
	HasDefault bool
	Suggest    string
}

var (
	innerPattern  = regexp.MustCompile(`(?s)^\s*([A-Za-z_][A-Za-z0-9_-]*)\s*(?:=([^:]*))?(?::(.*))?$`)
	secretPattern = regexp.MustCompile(`^\s*secret\s*:\s*([A-Za-z_][A-Za-z0-9_.-]*)\s*$`)
)

func Parse(cmd string) []Placeholder {
	var out []Placeholder
	i := 0
	for i < len(cmd) {
		start := strings.Index(cmd[i:], "{{")
		if start < 0 {
			break
		}
		start += i
		end := matchClose(cmd, start)
		if end < 0 {
			break
		}
		if p, ok := parseInner(cmd[start+2 : end]); ok {
			p.Raw = cmd[start : end+2]
			p.Start = start
			p.End = end + 2
			out = append(out, p)
		}
		i = end + 2
	}
	return out
}

func matchClose(s string, start int) int {
	depth := 0
	for i := start; i+1 < len(s); i++ {
		switch {
		case s[i] == '{' && s[i+1] == '{':
			depth++
			i++
		case s[i] == '}' && s[i+1] == '}':
			depth--
			if depth == 0 {
				return i
			}
			i++
		}
	}
	return -1
}

func parseInner(inner string) (Placeholder, bool) {
	if m := secretPattern.FindStringSubmatch(inner); m != nil {
		return Placeholder{Name: m[1], Secret: true}, true
	}
	m := innerPattern.FindStringSubmatchIndex(inner)
	if m == nil {
		return Placeholder{}, false
	}
	p := Placeholder{Name: inner[m[2]:m[3]]}
	if m[4] >= 0 {
		p.HasDefault = true
		p.Default = strings.TrimSpace(inner[m[4]:m[5]])
	}
	if m[6] >= 0 {
		p.Suggest = strings.TrimSpace(inner[m[6]:m[7]])
		if p.Suggest == "" {
			return Placeholder{}, false
		}
	}
	return p, true
}

func Vars(cmd string) []Var {
	var out []Var
	index := map[string]int{}
	for _, p := range Parse(cmd) {
		if p.Secret {
			continue
		}
		if i, ok := index[p.Name]; ok {
			if !out[i].HasDefault && p.HasDefault {
				out[i].Default, out[i].HasDefault = p.Default, true
			}
			if out[i].Suggest == "" {
				out[i].Suggest = p.Suggest
			}
			continue
		}
		index[p.Name] = len(out)
		out = append(out, Var{Name: p.Name, Default: p.Default, HasDefault: p.HasDefault, Suggest: p.Suggest})
	}
	return out
}

func VarNames(cmd string) map[string]bool {
	out := map[string]bool{}
	for _, v := range Vars(cmd) {
		out[v.Name] = true
	}
	return out
}

func Has(cmd string) bool { return len(Parse(cmd)) > 0 }
