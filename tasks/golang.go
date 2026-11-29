package tasks

func goTasks(dir string) []Task {
	if !exists(dir, "go.mod") {
		return nil
	}
	out := []Task{
		{Name: "build", Source: "go", Command: "go build ./...", Desc: "Build all packages"},
		{Name: "test", Source: "go", Command: "go test ./...", Desc: "Run tests"},
		{Name: "vet", Source: "go", Command: "go vet ./...", Desc: "Find suspicious code"},
		{Name: "fmt", Source: "go", Command: "gofmt -l -w .", Desc: "Format code"},
		{Name: "tidy", Source: "go", Command: "go mod tidy", Desc: "Tidy go.mod"},
	}
	if exists(dir, "main.go") {
		out = append(out, Task{Name: "run", Source: "go", Command: "go run .", Desc: "Run the program"})
	}
	return out
}
