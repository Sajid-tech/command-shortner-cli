package placeholder

import "strings"

func Render(cmd string, values map[string]string, secrets map[string]string) string {
	ps := Parse(cmd)
	if len(ps) == 0 {
		return cmd
	}
	var b strings.Builder
	last := 0
	for _, p := range ps {
		b.WriteString(cmd[last:p.Start])
		source := values
		if p.Secret {
			source = secrets
		}
		if v, ok := source[p.Name]; ok {
			b.WriteString(v)
		} else {
			b.WriteString(p.Raw)
		}
		last = p.End
	}
	b.WriteString(cmd[last:])
	return b.String()
}
