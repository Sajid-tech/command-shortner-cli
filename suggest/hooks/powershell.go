package hooks

import (
	"fmt"
	"strings"
)

func powershell(logFile string) string {
	return fmt.Sprintf(`if (Get-Module -ListAvailable PSReadLine) {
  Set-PSReadLineOption -AddToHistoryHandler {
    param($line)
    try { Add-Content -LiteralPath '%s' -Value ("{0}`+"`t"+`{1}" -f [DateTimeOffset]::UtcNow.ToUnixTimeSeconds(), $line) } catch {}
    return $true
  }
}
`, strings.ReplaceAll(logFile, "'", "''"))
}
