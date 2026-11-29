package engine

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

func TestFillValuesNonInteractive(t *testing.T) {
	r := newRunner(t, "aliases: {}\n")
	vals, err := r.FillValues(context.Background(), "echo {{a=1}} {{b}}", map[string]string{"b": "x"}, "")
	if err != nil || vals["a"] != "1" || vals["b"] != "x" {
		t.Fatal(vals, err)
	}
	_, err = r.FillValues(context.Background(), "echo {{a}} {{b}}", nil, "")
	if err == nil || !strings.Contains(err.Error(), "pass a=... b=...") {
		t.Fatal(err)
	}
}

func TestSuggestions(t *testing.T) {
	r := newRunner(t, "aliases: {}\n")
	got := r.suggestions(context.Background(), "printf '* main\\n  dev\\n\\nmain\\n'", "")
	if !reflect.DeepEqual(got, []string{"main", "dev"}) {
		t.Fatalf("%q", got)
	}
	if r.suggestions(context.Background(), "exit 1", "") != nil {
		t.Fatal("failed command gives no options")
	}
}
