//go:build windows

package platform

import (
	"os"

	"golang.org/x/sys/windows"
)

func PrepareConsole(f *os.File) (bool, func()) {
	if f == nil {
		return false, func() {}
	}
	h := windows.Handle(f.Fd())
	var mode uint32
	if windows.GetConsoleMode(h, &mode) != nil {
		return false, func() {}
	}
	want := mode | windows.ENABLE_PROCESSED_OUTPUT | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
	if want == mode {
		return true, func() {}
	}
	if windows.SetConsoleMode(h, want) != nil {
		return false, func() {}
	}
	return true, func() { _ = windows.SetConsoleMode(h, mode) }
}
