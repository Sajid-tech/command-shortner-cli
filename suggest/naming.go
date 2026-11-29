package suggest

import (
	"fmt"
	"regexp"
	"strings"
)

var wordPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

func NameFor(cmd string, used map[string]bool) string {
	var letters []byte
	for _, f := range strings.Fields(cmd) {
		if strings.HasPrefix(f, "-") || !wordPattern.MatchString(f) {
			continue
		}
		letters = append(letters, strings.ToLower(f)[0])
		if len(letters) >= 4 {
			break
		}
	}
	base := string(letters)
	if len(base) < 2 {
		base = "cmd"
	}
	name := base
	for i := 2; used[name]; i++ {
		name = fmt.Sprintf("%s%d", base, i)
	}
	return name
}
