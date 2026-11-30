package hooks

import (
	"fmt"

	"github.com/Sajid-tech/command-shortner-cli/shell"
)

var Supported = []string{"bash", "zsh", "fish", "powershell"}

func Script(shellName, logFile string) (string, error) {
	switch shellName {
	case "bash":
		return bash(shell.QuotePosix(logFile)) + bashDirect, nil
	case "zsh":
		return zsh(shell.QuotePosix(logFile)) + zshDirect, nil
	case "fish":
		return fish(shell.QuotePosix(logFile)) + fishDirect, nil
	case "powershell", "pwsh":
		return powershell(logFile) + powershellDirect(BoostExecutable()), nil
	}
	return "", fmt.Errorf("unsupported shell %q (use bash, zsh, fish or powershell)", shellName)
}
