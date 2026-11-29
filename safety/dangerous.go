package safety

func Dangerous(cmd string) (string, bool) {
	for _, r := range Rules {
		if r.Pattern.MatchString(cmd) {
			return r.Reason, true
		}
	}
	return "", false
}
