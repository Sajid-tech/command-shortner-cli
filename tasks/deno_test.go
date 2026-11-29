package tasks

import "testing"

func TestDenoTasks(t *testing.T) {
	got := denoTasks(fixture(t, "deno"))
	expectCommands(t, got, map[string]string{"start": "deno task start", "check": "deno task check"})
	if byName(got)["check"].Desc != "Type check" {
		t.Fatal("desc from object form")
	}
}

func TestStripJSONComments(t *testing.T) {
	in := `{"a": "keep // this", /* block */ "b": 1 // line
}`
	if got := string(stripJSONComments([]byte(in))); got != "{\"a\": \"keep // this\",  \"b\": 1 \n}" {
		t.Fatalf("%q", got)
	}
}
