package placeholder

const Mask = "••••"

func Secrets(cmd string) []string {
	var out []string
	seen := map[string]bool{}
	for _, p := range Parse(cmd) {
		if p.Secret && !seen[p.Name] {
			seen[p.Name] = true
			out = append(out, p.Name)
		}
	}
	return out
}

func MaskSecrets(cmd string) map[string]string {
	out := map[string]string{}
	for _, s := range Secrets(cmd) {
		out[s] = Mask
	}
	return out
}
