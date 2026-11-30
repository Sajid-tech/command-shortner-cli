package shell

import (
	"strings"
	"testing"
)

func TestSplitPowerShellChain(t *testing.T) {
	cases := []struct {
		in   string
		want []chainPart
	}{
		{"git stash && git checkout dev && git pull && git stash pop", []chainPart{
			{opFirst, "git stash"}, {opAnd, "git checkout dev"}, {opAnd, "git pull"}, {opAnd, "git stash pop"}}},
		{"date && clear", []chainPart{{opFirst, "date"}, {opAnd, "clear"}}},
		{"a || b", []chainPart{{opFirst, "a"}, {opOr, "b"}}},
		{"a && b; c", []chainPart{{opFirst, "a"}, {opAnd, "b"}, {opThen, "c"}}},
		{"a &&\n  b", []chainPart{{opFirst, "a"}, {opAnd, "b"}}},
		{"a | sort &&\nb", []chainPart{{opFirst, "a | sort"}, {opAnd, "b"}}},
		{"Get-Item x |\n Select Name && b", []chainPart{{opFirst, "Get-Item x |\n Select Name"}, {opAnd, "b"}}},
		{`git commit -m "a && b" && git push`, []chainPart{{opFirst, `git commit -m "a && b"`}, {opAnd, "git push"}}},
		{`echo 'it''s && ok' || echo no`, []chainPart{{opFirst, `echo 'it''s && ok'`}, {opOr, "echo no"}}},
		{"echo `&`& && b", []chainPart{{opFirst, "echo `&`&"}, {opAnd, "b"}}},
		{"if ($x) { a && b } && c", []chainPart{{opFirst, "if ($x) { a && b }"}, {opAnd, "c"}}},
		{"cmd 2>&1 && b", []chainPart{{opFirst, "cmd 2>&1"}, {opAnd, "b"}}},
		{"a && b # note && c", []chainPart{{opFirst, "a"}, {opAnd, "b # note && c"}}},
	}
	for _, c := range cases {
		got, ok := splitPowerShellChain(c.in)
		if !ok {
			t.Errorf("%q: not split", c.in)
			continue
		}
		if len(got) != len(c.want) {
			t.Errorf("%q: got %#v", c.in, got)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%q part %d: got %#v want %#v", c.in, i, got[i], c.want[i])
			}
		}
	}
}

func TestSplitPowerShellChainLeavesOthersAlone(t *testing.T) {
	for _, in := range []string{
		"git status",
		"a; b",
		"a | b",
		`echo "unterminated && x`,
		"a && ",
		"&& a",
		"a && && b",
		"a; && b",
		"a ) && b",
		"$s = @\"\nx && y\n\"@\necho $s && b",
		"Write-Host 'x' # a && b",
	} {
		if parts, ok := splitPowerShellChain(in); ok {
			t.Errorf("%q should not be translated, got %#v", in, parts)
		}
	}
}

func TestPowerShellScript(t *testing.T) {
	legacy := PowerShellScript("git stash && git pull || echo failed", true)
	for _, want := range []string{
		"$__boostOk = $true",
		"git stash\n$__boostOk = $?",
		"if ($__boostOk) {\ngit pull\n$__boostOk = $?\n}",
		"if (-not $__boostOk) {\necho failed\n$__boostOk = $?\n}",
		"exit $LASTEXITCODE",
	} {
		if !strings.Contains(legacy, want) {
			t.Errorf("legacy script missing %q:\n%s", want, legacy)
		}
	}
	if strings.Contains(legacy, "&&") || strings.Contains(legacy, "||") {
		t.Fatalf("legacy script still has chain operators:\n%s", legacy)
	}
	modern := PowerShellScript("git stash && git pull", false)
	if !strings.HasPrefix(modern, "git stash && git pull\n") || !strings.HasSuffix(modern, exitWithStatus) {
		t.Fatalf("modern script: %q", modern)
	}
	plain := PowerShellScript("Get-Date", true)
	if plain != "Get-Date\n"+exitWithStatus {
		t.Fatalf("plain: %q", plain)
	}
}
