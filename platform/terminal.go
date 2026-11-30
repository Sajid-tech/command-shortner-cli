package platform

import (
	"os"
	"runtime"
)

func TerminalDevice(goos string) string {
	if goos == "windows" {
		return "CONOUT$"
	}
	return "/dev/tty"
}

func OpenTerminal() (*os.File, error) {
	name := TerminalDevice(runtime.GOOS)
	f, err := os.OpenFile(name, os.O_RDWR, 0)
	if err != nil {
		f, err = os.OpenFile(name, os.O_WRONLY, 0)
	}
	return f, err
}
