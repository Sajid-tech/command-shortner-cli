package platform

import (
	"encoding/base64"
	"os"
	"strings"
	"testing"
)

func TestClipboardTools(t *testing.T) {
	if clipboardTools("darwin", false)[0].name != "pbcopy" {
		t.Fatal("mac")
	}
	if clipboardTools("windows", false)[0].name != "powershell" {
		t.Fatal("windows")
	}
	if clipboardTools("linux", true)[0].name != "wl-copy" || clipboardTools("linux", false)[0].name != "xclip" {
		t.Fatal("linux")
	}
}

func TestOSC52(t *testing.T) {
	s := OSC52("hi")
	if !strings.HasPrefix(s, "\x1b]52;c;") || !strings.Contains(s, base64.StdEncoding.EncodeToString([]byte("hi"))) {
		t.Fatalf("%q", s)
	}
}

func TestEditor(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "myedit")
	if Editor("") != "myedit" || Editor("code --wait") != "code --wait" {
		t.Fatal("editor order")
	}
}

func TestTerminalDevice(t *testing.T) {
	if TerminalDevice("windows") != "CONOUT$" || TerminalDevice("linux") != "/dev/tty" || TerminalDevice("darwin") != "/dev/tty" {
		t.Fatal("terminal device")
	}
}

func TestPrepareConsoleIsSafe(t *testing.T) {
	ok, restore := PrepareConsole(nil)
	restore()
	if ok {
		t.Fatal("nil file has no console")
	}
	f, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	_, restore = PrepareConsole(f)
	restore()
}
