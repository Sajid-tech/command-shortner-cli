package safety

import (
	"strings"
	"testing"
)

func TestCheckAgentValue(t *testing.T) {
	for _, ok := range []string{"", "bot", "feature/login-2", "user@example.com", "a b c", "key=value", "50%", "v1.2.3"} {
		if err := CheckAgentValue("x", ok); err != nil {
			t.Errorf("%q should be allowed: %v", ok, err)
		}
	}
	for _, bad := range []string{"x; rm -rf ~", "$(whoami)", "`id`", "a && b", "a | b", "a > /etc/passwd", "it's", `say "hi"`, "a\nb", "~/.ssh"} {
		if err := CheckAgentValue("x", bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
	if err := CheckAgentValue("x", strings.Repeat("a", 501)); err == nil {
		t.Fatal("too long")
	}
}
