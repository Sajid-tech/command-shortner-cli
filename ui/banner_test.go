package ui

import (
	"strings"
	"testing"
)

func TestRenderWelcomeInstalled(t *testing.T) {
	out := StripANSI(RenderWelcome(nil, Welcome{Kind: WelcomeInstalled, Version: "3.0.0"}))
	for _, want := range []string{"█▄▄ █▀█ █▀█ █▀ ▀█▀", "boost 3.0.0", "made by Sajid Hussain", "Installed", `boost add gs "git status"`, "boost shell", RepoURL} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	for _, line := range strings.Split(out, "\n") {
		if len([]rune(line)) > 90 {
			t.Errorf("line too wide for small terminals: %q", line)
		}
	}
}

func TestRenderWelcomeUpdated(t *testing.T) {
	out := StripANSI(RenderWelcome(nil, Welcome{Kind: WelcomeUpdated, Version: "3.1.0", Previous: "3.0.0"}))
	for _, want := range []string{"Updated 3.0.0 → 3.1.0", "/releases/tag/v3.1.0"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if strings.Contains(out, "Installed") {
		t.Fatal("update banner should not say installed")
	}
	plain := StripANSI(RenderWelcome(nil, Welcome{Kind: WelcomeUpdated, Version: "3.1.0"}))
	if !strings.Contains(plain, "Updated 3.1.0") {
		t.Fatal(plain)
	}
}

func TestGradientMix(t *testing.T) {
	if mix("#000000", "#ffffff", 0) != "#000000" || mix("#000000", "#ffffff", 1) != "#ffffff" || mix("#000000", "#ffffff", 0.5) != "#808080" {
		t.Fatal("mix")
	}
}

func TestRenderWelcomeCurrent(t *testing.T) {
	out := StripANSI(RenderWelcome(nil, Welcome{Kind: WelcomeCurrent, Version: "3.0.0"}))
	for _, want := range []string{"█▄▄", "Already installed", "3.0.0 is the latest version", "aliases and settings are kept"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if strings.Contains(out, "is available") {
		t.Fatal("no update line when current")
	}
	behind := StripANSI(RenderWelcome(nil, Welcome{Kind: WelcomeCurrent, Version: "3.0.0", Latest: "3.1.0"}))
	if !strings.Contains(behind, "boost 3.1.0 is available") || !strings.Contains(behind, UpdateCommand) || strings.Contains(behind, "latest version") {
		t.Fatal(behind)
	}
	for _, line := range strings.Split(behind, "\n") {
		if len([]rune(line)) > 90 {
			t.Errorf("line too wide: %q", line)
		}
	}
}
