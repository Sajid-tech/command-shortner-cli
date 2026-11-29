package domain

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestRunSpecForOS(t *testing.T) {
	r := RunSpec{Default: "d", Darwin: "m"}
	cases := map[string]string{"linux": "d", "darwin": "m", "windows": "d"}
	for goos, want := range cases {
		if got := r.ForOS(goos); got != want {
			t.Errorf("%s: %s", goos, got)
		}
	}
	if (RunSpec{Linux: "l", Default: "d"}).Remote() != "l" || (RunSpec{Default: "d"}).Remote() != "d" {
		t.Fatal("remote prefers linux")
	}
}

func TestRunSpecYAML(t *testing.T) {
	var r RunSpec
	if err := yaml.Unmarshal([]byte("linux: ip a\nmacos: ifconfig\nwin: ipconfig\nany: echo\n"), &r); err != nil {
		t.Fatal(err)
	}
	if r.Linux != "ip a" || r.Darwin != "ifconfig" || r.Windows != "ipconfig" || r.Default != "echo" {
		t.Fatalf("%+v", r)
	}
	out, _ := yaml.Marshal(r)
	for _, want := range []string{"default: echo", "linux: ip a", "mac: ifconfig", "windows: ipconfig"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if err := yaml.Unmarshal([]byte("solaris: x\n"), &r); err == nil {
		t.Fatal("unknown OS should fail")
	}
}

func TestRunSpecVariantsAndZero(t *testing.T) {
	if !(RunSpec{}).IsZero() || (RunSpec{Windows: "x"}).IsZero() {
		t.Fatal("IsZero")
	}
	if n := len((RunSpec{Default: "a", Linux: "b"}).Variants()); n != 2 {
		t.Fatal(n)
	}
}
