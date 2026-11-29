package tasks

import "testing"

func TestNodeTasks(t *testing.T) {
	got := nodeTasks(fixture(t, "node"))
	expectCommands(t, got, map[string]string{"dev": "pnpm run dev", "test": "pnpm run test", "prepare": "pnpm run prepare"})
	expectMissing(t, got, "pretest")
	if byName(got)["dev"].Desc != "echo dev server" {
		t.Fatal("desc is the script")
	}
}

func TestNodeRunners(t *testing.T) {
	for lock, want := range map[string]string{"yarn.lock": "yarn dev", "bun.lock": "bun run dev", "": "npm run dev"} {
		dir := t.TempDir()
		files := map[string]string{"package.json": `{"scripts":{"dev":"x"}}`}
		if lock != "" {
			files[lock] = ""
		}
		writeAll(t, dir, files)
		if got := nodeTasks(dir); got[0].Command != want {
			t.Errorf("%s: %s", lock, got[0].Command)
		}
	}
	dir := t.TempDir()
	writeAll(t, dir, map[string]string{"package.json": "{broken"})
	if nodeTasks(dir) != nil {
		t.Fatal("broken json")
	}
}
