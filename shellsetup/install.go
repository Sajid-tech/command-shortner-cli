package shellsetup

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	markerStart = "# >>> boost shell setup (command-shortner) >>>"
	markerEnd   = "# <<< boost shell setup <<<"
)

func Block(shell string) string {
	var line string
	switch shell {
	case "fish":
		line = "if command -q boost; boost shell fish | source; end"
	case "powershell":
		line = "if (Get-Command boost -ErrorAction SilentlyContinue) { boost shell powershell | Out-String | Invoke-Expression }"
	default:
		line = fmt.Sprintf(`command -v boost >/dev/null 2>&1 && eval "$(boost shell %s)"`, shell)
	}
	return markerStart + "\n" + line + "\n" + markerEnd + "\n"
}

func IsInstalled(file string) bool {
	data, err := os.ReadFile(file)
	if err != nil {
		return false
	}
	text := string(data)
	return strings.Contains(text, markerStart) || strings.Contains(text, "boost shell ")
}

func Install(t Target) (bool, error) {
	if IsInstalled(t.File) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(t.File), 0o755); err != nil {
		return false, err
	}
	existing, err := os.ReadFile(t.File)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	mode := os.FileMode(0o644)
	if info, statErr := os.Stat(t.File); statErr == nil {
		mode = info.Mode().Perm()
	}
	var b strings.Builder
	if len(existing) == 0 && t.Prelude != "" {
		b.WriteString(t.Prelude + "\n")
	}
	b.Write(existing)
	if len(existing) > 0 && !strings.HasSuffix(string(existing), "\n") {
		b.WriteString("\n")
	}
	if len(existing) > 0 {
		b.WriteString("\n")
	}
	b.WriteString(Block(t.Shell))
	if err := os.WriteFile(t.File, []byte(b.String()), mode); err != nil {
		return false, err
	}
	return true, nil
}

func Uninstall(file string) (bool, error) {
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	text := string(data)
	start := strings.Index(text, markerStart)
	if start < 0 {
		return false, nil
	}
	end := strings.Index(text[start:], markerEnd)
	if end < 0 {
		return false, nil
	}
	end = start + end + len(markerEnd)
	if end < len(text) && text[end] == '\n' {
		end++
	}
	before := strings.TrimRight(text[:start], "\n")
	rest := text[end:]
	result := before
	if before != "" {
		result += "\n"
	}
	if rest != "" {
		result += rest
	}
	info, _ := os.Stat(file)
	return true, os.WriteFile(file, []byte(result), info.Mode().Perm())
}
