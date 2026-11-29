package platform

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

type clipboardTool struct {
	name string
	args []string
}

func clipboardTools(goos string, wayland bool) []clipboardTool {
	switch goos {
	case "darwin":
		return []clipboardTool{{"pbcopy", nil}}
	case "windows":
		return []clipboardTool{{"powershell", []string{"-NoProfile", "-Command", "$input | Set-Clipboard"}}, {"clip", nil}}
	}
	var tools []clipboardTool
	if wayland {
		tools = append(tools, clipboardTool{"wl-copy", nil})
	}
	return append(tools, clipboardTool{"xclip", []string{"-selection", "clipboard"}}, clipboardTool{"xsel", []string{"--clipboard", "--input"}}, clipboardTool{"wl-copy", nil})
}

func OSC52(text string) string {
	return fmt.Sprintf("\x1b]52;c;%s\a", base64.StdEncoding.EncodeToString([]byte(text)))
}

func CopyToClipboard(text string) error {
	for _, t := range clipboardTools(runtime.GOOS, os.Getenv("WAYLAND_DISPLAY") != "") {
		if _, err := exec.LookPath(t.name); err != nil {
			continue
		}
		cmd := exec.Command(t.name, t.args...)
		cmd.Stdin = strings.NewReader(text)
		if cmd.Run() == nil {
			return nil
		}
	}
	if fi, err := os.Stdout.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		io.WriteString(os.Stdout, OSC52(text))
		return nil
	}
	return errors.New("no clipboard tool found (install xclip, xsel or wl-clipboard)")
}
