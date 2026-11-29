package storage

import (
	"fmt"
	"testing"
)

func TestTrash(t *testing.T) {
	s := newState(t)
	s.PushTrash(TrashItem{Name: "a", Data: "x"})
	s.PushTrash(TrashItem{Name: "b", Data: "y"})
	s.PushTrash(TrashItem{Name: "a", Data: "z"})
	if item, ok := s.PopTrash("b"); !ok || item.Data != "y" {
		t.Fatal("pop by name")
	}
	if item, ok := s.PopTrash(""); !ok || item.Data != "z" {
		t.Fatal("pop latest")
	}
	if _, ok := s.PopTrash("missing"); ok {
		t.Fatal("missing")
	}
}

func TestTrashIsCapped(t *testing.T) {
	s := newState(t)
	for i := 0; i < maxTrash+10; i++ {
		s.PushTrash(TrashItem{Name: fmt.Sprint(i)})
	}
	if len(s.Trash) != maxTrash || s.Trash[0].Name != "10" {
		t.Fatalf("len=%d first=%s", len(s.Trash), s.Trash[0].Name)
	}
}
