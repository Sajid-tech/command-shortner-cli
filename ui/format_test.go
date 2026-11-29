package ui

import (
	"testing"
	"time"
)

func TestTruncate(t *testing.T) {
	if Truncate("hello world", 6) != "hello…" || Truncate("short", 10) != "short" || Truncate("a\nb", 10) != "a b" {
		t.Fatal("truncate")
	}
}

func TestFormatDuration(t *testing.T) {
	cases := map[time.Duration]string{250 * time.Millisecond: "250ms", 12400 * time.Millisecond: "12.4s", 130 * time.Second: "2m 10s", 3*time.Hour + 5*time.Minute: "3h 5m"}
	for d, want := range cases {
		if got := FormatDuration(d); got != want {
			t.Errorf("%v: %s", d, got)
		}
	}
}

func TestAgo(t *testing.T) {
	cases := map[time.Duration]string{0: "just now", 5 * time.Minute: "5 minutes ago", time.Hour: "1 hour ago", 3 * 24 * time.Hour: "3 days ago", 60 * 24 * time.Hour: "2 months ago", 800 * 24 * time.Hour: "2 years ago"}
	for d, want := range cases {
		if got := Ago(time.Now().Add(-d)); got != want {
			t.Errorf("%v: %s", d, got)
		}
	}
	if Ago(time.Time{}) != "never" {
		t.Fatal("zero")
	}
}

func TestThousandsAndCapture(t *testing.T) {
	if Thousands(1234567) != "1,234,567" || Thousands(12) != "12" {
		t.Fatal("thousands")
	}
	out, errOut, restore := Capture()
	Success("done %d", 1)
	Error("bad")
	restore()
	if out.String() != "✔ done 1\n" || errOut.String() != "✖ bad\n" {
		t.Fatalf("%q %q", out.String(), errOut.String())
	}
}
