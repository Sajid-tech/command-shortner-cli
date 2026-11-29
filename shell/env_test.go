package shell

import (
	"reflect"
	"testing"
)

func TestMergeEnv(t *testing.T) {
	t.Setenv("BOOST_BASE_X", "base")
	got := MergeEnv([]string{"A=1", "B=2"}, map[string]string{"B": "override", "C": "$BOOST_BASE_X/c"})
	want := []string{"A=1", "B=override", "C=base/c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
	base := []string{"A=1"}
	if !reflect.DeepEqual(MergeEnv(base, nil), base) {
		t.Fatal("no extra")
	}
	if !reflect.DeepEqual(SortedEnvKeys(map[string]string{"b": "", "a": ""}), []string{"a", "b"}) {
		t.Fatal("sorted")
	}
}
