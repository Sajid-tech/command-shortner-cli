//go:build windows

package platform

import (
	"os"
	"testing"
)

func TestPrepareConsoleOnPipeIsNotAConsole(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if ok, restore := PrepareConsole(w); ok {
		restore()
		t.Fatal("a pipe is not a console, so the banner falls back to plain text")
	}
}
