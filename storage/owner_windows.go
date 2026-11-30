//go:build windows

package storage

func ownerOf(path string) (int, bool) { return 0, false }
