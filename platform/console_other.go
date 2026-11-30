//go:build !windows

package platform

import "os"

func PrepareConsole(f *os.File) (bool, func()) {
	return f != nil, func() {}
}
