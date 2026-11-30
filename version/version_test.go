package version

import "testing"

func TestStringUsesBuildVersion(t *testing.T) {
	old := Version
	defer func() { Version = old }()
	Version = "3.1.0"
	if String() != "3.1.0" || IsDev() {
		t.Fatal(String())
	}
	Version = ""
	if got := String(); got == "" {
		t.Fatal("never empty")
	}
	if String() == "dev" && !IsDev() {
		t.Fatal("dev builds are dev")
	}
}
