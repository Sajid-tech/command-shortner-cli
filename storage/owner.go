package storage

import (
	"os"
	"path/filepath"
	"strconv"
)

var Geteuid = os.Geteuid

func SudoUser() (uid, gid int, ok bool) {
	if Geteuid() != 0 {
		return 0, 0, false
	}
	uid, errU := strconv.Atoi(os.Getenv("SUDO_UID"))
	gid, errG := strconv.Atoi(os.Getenv("SUDO_GID"))
	if errU != nil || errG != nil || uid <= 0 {
		return 0, 0, false
	}
	return uid, gid, true
}

func GiveBackToSudoUser(path string) {
	uid, gid, ok := SudoUser()
	if !ok {
		return
	}
	var created []string
	for p := filepath.Clean(path); ; p = filepath.Dir(p) {
		owner, exists := ownerOf(p)
		switch {
		case exists && owner == uid:
			for _, c := range created {
				_ = os.Lchown(c, uid, gid)
			}
			return
		case exists && owner != 0:
			return
		case exists:
			created = append(created, p)
		}
		if filepath.Dir(p) == p {
			return
		}
	}
}
