package placeholder

import (
	"reflect"
	"testing"
)

func TestVarsBasics(t *testing.T) {
	got := Vars(`git commit -m "{{message}}" && echo {{count=3}}`)
	want := []Var{{Name: "message"}, {Name: "count", Default: "3", HasDefault: true}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
}

func TestSuggestWithNestedBraces(t *testing.T) {
	v := Vars(`docker logs -f {{container: docker ps --format '{{.Names}}'}}`)
	if len(v) != 1 || v[0].Name != "container" || v[0].Suggest != "docker ps --format '{{.Names}}'" {
		t.Fatalf("%+v", v)
	}
}

func TestDefaultAndSuggestTogether(t *testing.T) {
	v := Vars(`git checkout {{branch=main: git branch}}`)
	if len(v) != 1 || v[0].Default != "main" || v[0].Suggest != "git branch" {
		t.Fatalf("%+v", v)
	}
}

func TestNotPlaceholders(t *testing.T) {
	for _, cmd := range []string{
		`docker ps --format '{{.Names}}\t{{.Status}}'`,
		`echo {{ }}`,
		`echo {{1abc}}`,
		`echo {{name:}}`,
		`echo {{unclosed`,
		`awk '{print $1}'`,
	} {
		if Has(cmd) {
			t.Errorf("%q should have no placeholders: %+v", cmd, Parse(cmd))
		}
	}
}

func TestRepeatedPlaceholderMergesInfo(t *testing.T) {
	v := Vars(`echo {{x}} {{x=1}} {{x: seq 3}}`)
	if len(v) != 1 || !v[0].HasDefault || v[0].Suggest != "seq 3" {
		t.Fatalf("%+v", v)
	}
	if !VarNames(`{{a}} {{b}}`)["b"] {
		t.Fatal("VarNames")
	}
}

func TestParsePositions(t *testing.T) {
	ps := Parse("a {{x}} b")
	if len(ps) != 1 || ps[0].Start != 2 || ps[0].End != 7 || ps[0].Raw != "{{x}}" {
		t.Fatalf("%+v", ps)
	}
}
