package tasks

import (
	"path/filepath"
	"testing"
)

func TestDetectSetsDirAndOrder(t *testing.T) {
	dir := t.TempDir()
	writeAll(t, dir, map[string]string{"package.json": `{"scripts":{"build":"x"}}`, "Makefile": "build:\n\techo\n", "go.mod": "module x\n"})
	list := Detect(dir)
	if len(list) == 0 || list[0].Source != "npm" || list[0].Dir != dir {
		t.Fatalf("%+v", list)
	}
	if f, ok := Find(list, "build"); !ok || f.Source != "npm" {
		t.Fatal("plain name finds the highest priority tool")
	}
	if f, ok := Find(list, "make:build"); !ok || f.Command != "make build" {
		t.Fatal("qualified name")
	}
	if _, ok := Find(list, "nope"); ok {
		t.Fatal("missing")
	}
	if list[0].Qualified() != "npm:build" {
		t.Fatal("qualified")
	}
}

func TestDetectUp(t *testing.T) {
	root := t.TempDir()
	writeAll(t, root, map[string]string{"Makefile": "all:\n\techo\n", "a/b/.keep": ""})
	list, dir := DetectUp(filepath.Join(root, "a", "b"), root)
	if dir != root || len(list) != 1 {
		t.Fatalf("%v %s", list, dir)
	}
	if list, _ := DetectUp(filepath.Join(root, "a", "b"), filepath.Join(root, "a")); list != nil {
		t.Fatal("must not go above stop")
	}
	if Detect(t.TempDir()) != nil {
		t.Fatal("empty folder")
	}
}
