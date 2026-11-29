package ui

import "testing"

func TestListHeight(t *testing.T) {
	cases := []struct {
		options, rows int
		height        int
		fixed         bool
	}{
		{11, 30, 0, false},
		{24, 30, 0, false},
		{25, 30, 26, true},
		{40, 30, 26, true},
		{8, 10, 7, true},
		{4, 10, 0, false},
		{20, 8, 7, true},
	}
	for _, c := range cases {
		h, fixed := listHeight(c.options, c.rows)
		if h != c.height || fixed != c.fixed {
			t.Errorf("%d options in %d rows: got %d %v, want %d %v", c.options, c.rows, h, fixed, c.height, c.fixed)
		}
	}
}
