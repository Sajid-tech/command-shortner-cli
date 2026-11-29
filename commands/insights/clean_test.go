package insights_test

import (
	"strings"
	"testing"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/testutil/cli"
)

func TestCleanListsOldAliases(t *testing.T) {
	setup(t, "aliases:\n  old: echo old\n  fresh: echo fresh\n")
	if r := cli.MustRun(t, "clean"); !strings.Contains(r.Out, "Nothing to clean") {
		t.Fatal(r.Out)
	}
	st := storage.LoadState()
	st.Stat("old").LastUsed = time.Now().Add(-200 * 24 * time.Hour)
	st.Stat("fresh").LastUsed = time.Now()
	st.Save()
	r := cli.MustRun(t, "clean")
	if !strings.Contains(r.Out, "old") || strings.Contains(r.Out, "fresh") || !strings.Contains(r.Out, "boost remove") {
		t.Fatal(r.Out)
	}
	if r := cli.MustRun(t, "clean", "--days", "365"); !strings.Contains(r.Out, "Nothing to clean") {
		t.Fatal(r.Out)
	}
}
