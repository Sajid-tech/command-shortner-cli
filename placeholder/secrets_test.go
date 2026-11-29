package placeholder

import (
	"reflect"
	"testing"
)

func TestSecrets(t *testing.T) {
	cmd := `curl -H "Bearer {{secret:API_TOKEN}}" -u {{ secret : USER.NAME }} {{url}} {{secret:API_TOKEN}}`
	if got := Secrets(cmd); !reflect.DeepEqual(got, []string{"API_TOKEN", "USER.NAME"}) {
		t.Fatalf("%v", got)
	}
	if v := Vars(cmd); len(v) != 1 || v[0].Name != "url" {
		t.Fatal("secrets are not normal vars")
	}
	masked := Render(cmd, map[string]string{"url": "u"}, MaskSecrets(cmd))
	if masked != `curl -H "Bearer ••••" -u •••• u ••••` {
		t.Fatal(masked)
	}
	real := Render(cmd, map[string]string{"url": "u"}, map[string]string{"API_TOKEN": "t", "USER.NAME": "n"})
	if real != `curl -H "Bearer t" -u n u t` {
		t.Fatal(real)
	}
}
