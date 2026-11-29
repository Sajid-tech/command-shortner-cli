package checks

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	versionPattern = regexp.MustCompile(`(\d+)\.(\d+)(?:\.(\d+))?`)
	rulePattern    = regexp.MustCompile(`^v?\d+(\.\d+){0,2}$`)
)

func ExtractVersion(text string) string { return versionPattern.FindString(text) }

func parseVersion(v string) [3]int {
	var out [3]int
	m := versionPattern.FindStringSubmatch(v)
	if m == nil {
		out[0], _ = strconv.Atoi(strings.TrimLeft(strings.TrimSpace(v), "v"))
		return out
	}
	for i := 0; i < 3; i++ {
		out[i], _ = strconv.Atoi(m[i+1])
	}
	return out
}

func Compare(a, b string) int {
	pa, pb := parseVersion(a), parseVersion(b)
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			if pa[i] < pb[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func Satisfies(version, constraint string) (bool, error) {
	for _, part := range strings.Split(constraint, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		op := ">="
		for _, candidate := range []string{">=", "<=", "==", ">", "<", "=", "^", "~"} {
			if strings.HasPrefix(part, candidate) {
				op = candidate
				part = strings.TrimSpace(part[len(candidate):])
				break
			}
		}
		if !rulePattern.MatchString(part) {
			return false, fmt.Errorf("invalid version rule %q", constraint)
		}
		if !matches(version, op, part) {
			return false, nil
		}
	}
	return true, nil
}

func matches(version, op, target string) bool {
	c := Compare(version, target)
	pv, pt := parseVersion(version), parseVersion(target)
	switch op {
	case ">":
		return c > 0
	case "<=":
		return c <= 0
	case "<":
		return c < 0
	case "=", "==":
		return c == 0
	case "^":
		return c >= 0 && pv[0] == pt[0]
	case "~":
		return c >= 0 && pv[0] == pt[0] && pv[1] == pt[1]
	default:
		return c >= 0
	}
}
