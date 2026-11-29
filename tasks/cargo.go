package tasks

func cargoTasks(dir string) []Task {
	if !exists(dir, "Cargo.toml") {
		return nil
	}
	return []Task{
		{Name: "build", Source: "cargo", Command: "cargo build", Desc: "Compile the project"},
		{Name: "test", Source: "cargo", Command: "cargo test", Desc: "Run tests"},
		{Name: "run", Source: "cargo", Command: "cargo run", Desc: "Run the main binary"},
		{Name: "check", Source: "cargo", Command: "cargo check", Desc: "Check for errors"},
		{Name: "lint", Source: "cargo", Command: "cargo clippy", Desc: "Run clippy"},
		{Name: "fmt", Source: "cargo", Command: "cargo fmt", Desc: "Format code"},
	}
}
