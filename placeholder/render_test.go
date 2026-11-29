package placeholder

import "testing"

func TestRender(t *testing.T) {
	cmd := `echo {{a}} {{b=2}} {{a}} {{.Literal}}`
	if got := Render(cmd, map[string]string{"a": "1", "b": "x"}, nil); got != `echo 1 x 1 {{.Literal}}` {
		t.Fatal(got)
	}
	if got := Render(cmd, map[string]string{}, nil); got != cmd {
		t.Fatal("missing values keep the placeholder")
	}
	if Render("plain", nil, nil) != "plain" {
		t.Fatal("plain")
	}
}
