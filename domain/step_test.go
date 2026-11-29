package domain

import (
	"reflect"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestParseChain(t *testing.T) {
	got := ParseChain(" lint + test , build,, deploy ")
	want := []Step{{"lint", "test"}, {"build"}, {"deploy"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
	if CountSteps(got) != 4 {
		t.Fatal("count")
	}
	if ParseChain(" , ") != nil {
		t.Fatal("empty chain")
	}
}

func TestStepYAML(t *testing.T) {
	var steps []Step
	if err := yaml.Unmarshal([]byte("[a, [b, c]]"), &steps); err != nil {
		t.Fatal(err)
	}
	if steps[0].Parallel() || !steps[1].Parallel() {
		t.Fatalf("%v", steps)
	}
	out, _ := yaml.Marshal(steps)
	if string(out) != "- a\n- - b\n  - c\n" {
		t.Fatalf("%q", out)
	}
}

func TestStringList(t *testing.T) {
	var s StringList
	if err := yaml.Unmarshal([]byte("one"), &s); err != nil || len(s) != 1 {
		t.Fatal("scalar")
	}
	if err := yaml.Unmarshal([]byte("[a, b]"), &s); err != nil || len(s) != 2 {
		t.Fatal("list")
	}
	if err := yaml.Unmarshal([]byte("{a: 1}"), &s); err == nil {
		t.Fatal("map should fail")
	}
}
