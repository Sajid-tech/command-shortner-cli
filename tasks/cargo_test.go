package tasks

import "testing"

func TestCargoTasks(t *testing.T) {
	got := cargoTasks(fixture(t, "rust"))
	expectCommands(t, got, map[string]string{"build": "cargo build", "test": "cargo test", "lint": "cargo clippy"})
	if cargoTasks(t.TempDir()) != nil {
		t.Fatal("no Cargo.toml")
	}
}
