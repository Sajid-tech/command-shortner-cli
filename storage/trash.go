package storage

import "time"

const maxTrash = 50

type TrashItem struct {
	Name      string    `json:"name"`
	Scope     string    `json:"scope"`
	Path      string    `json:"path"`
	Data      string    `json:"data"`
	DeletedAt time.Time `json:"deleted_at"`
}

func (s *State) PushTrash(item TrashItem) {
	s.Trash = append(s.Trash, item)
	if len(s.Trash) > maxTrash {
		s.Trash = s.Trash[len(s.Trash)-maxTrash:]
	}
}

func (s *State) PopTrash(name string) (TrashItem, bool) {
	for i := len(s.Trash) - 1; i >= 0; i-- {
		if name == "" || s.Trash[i].Name == name {
			item := s.Trash[i]
			s.Trash = append(s.Trash[:i], s.Trash[i+1:]...)
			return item, true
		}
	}
	return TrashItem{}, false
}
