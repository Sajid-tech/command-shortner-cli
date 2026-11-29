package domain

import "testing"

func TestValidateName(t *testing.T) {
	for _, ok := range []string{"gs", "deploy-prod", "my_alias", "v2.build", "9lives"} {
		if err := ValidateName(ok); err != nil {
			t.Errorf("%q should be valid: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "has space", "a:b", "-x", "@host", "a/b", ".hidden", "ünï"} {
		if err := ValidateName(bad); err == nil {
			t.Errorf("%q should be invalid", bad)
		}
	}
}
