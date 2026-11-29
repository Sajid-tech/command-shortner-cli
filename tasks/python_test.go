package tasks

import "testing"

func TestPythonTasks(t *testing.T) {
	got := pythonTasks(fixture(t, "python"))
	expectCommands(t, got, map[string]string{"serve": "uv run serve", "fmt": "poe fmt", "lint": "pdm run lint"})
	expectMissing(t, got, "_")
}

func TestPoetryScripts(t *testing.T) {
	dir := t.TempDir()
	writeAll(t, dir, map[string]string{"pyproject.toml": "[tool.poetry.scripts]\napp = \"pkg:main\"\n", "poetry.lock": ""})
	expectCommands(t, pythonTasks(dir), map[string]string{"app": "poetry run app"})
	writeAll(t, dir, map[string]string{"pyproject.toml": "not = [valid"})
	if pythonTasks(dir) != nil {
		t.Fatal("broken toml")
	}
}
