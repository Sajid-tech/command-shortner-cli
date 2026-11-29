package config

import (
	"path/filepath"
	"testing"

	"github.com/Sajid-tech/command-shortner-cli/testutil"
)

func TestFindProjectFileWalksUp(t *testing.T) {
	testutil.Home(t)
	root := t.TempDir()
	testutil.Files(t, root, map[string]string{".boost.yml": "aliases: {}\n", "a/b/c/.keep": ""})
	got := FindProjectFile(filepath.Join(root, "a", "b", "c"))
	if got != filepath.Join(root, ".boost.yml") {
		t.Fatalf("got %q", got)
	}
	if ProjectFileIn(root) == "" || ProjectFileIn(filepath.Join(root, "a")) != "" {
		t.Fatal("ProjectFileIn")
	}
}

func TestFindProjectFileCanBeDisabled(t *testing.T) {
	testutil.Home(t)
	root := t.TempDir()
	testutil.Files(t, root, map[string]string{".boost.yaml": "aliases: {}\n"})
	t.Setenv("BOOST_NO_PROJECT", "1")
	if FindProjectFile(root) != "" {
		t.Fatal("should ignore project files")
	}
}

func TestFindProjectFileNone(t *testing.T) {
	testutil.Home(t)
	if FindProjectFile(t.TempDir()) != "" {
		t.Fatal("no file expected")
	}
}
