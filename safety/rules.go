package safety

import "regexp"

type Rule struct {
	Pattern *regexp.Regexp
	Reason  string
}

var Rules = []Rule{
	{regexp.MustCompile(`\brm\s+(-[a-zA-Z]*r[a-zA-Z]*f|-[a-zA-Z]*f[a-zA-Z]*r|--recursive\s+--force|--force\s+--recursive)\b`), "deletes files and folders without asking"},
	{regexp.MustCompile(`\bgit\s+push\b.*(\s-f\b|--force\b)`), "force-pushes and can overwrite other people's work"},
	{regexp.MustCompile(`\bgit\s+reset\s+--hard\b`), "throws away uncommitted changes"},
	{regexp.MustCompile(`\bgit\s+clean\s+-[a-zA-Z]*f`), "deletes untracked files"},
	{regexp.MustCompile(`(?i)\bdrop\s+(table|database|schema)\b`), "drops database objects"},
	{regexp.MustCompile(`(?i)\btruncate\s+table\b`), "deletes all rows in a table"},
	{regexp.MustCompile(`(?i)\bdelete\s+from\s+\w+\s*;?\s*$`), "deletes all rows in a table"},
	{regexp.MustCompile(`\bmkfs(\.\w+)?\b`), "formats a disk"},
	{regexp.MustCompile(`\bdd\s+.*\bof=/dev/`), "writes directly to a disk"},
	{regexp.MustCompile(`>\s*/dev/(sd|nvme|hd|disk)`), "writes directly to a disk"},
	{regexp.MustCompile(`\bchmod\s+(-R\s+)?777\s+/`), "opens permissions on system folders"},
	{regexp.MustCompile(`\bkubectl\s+delete\b`), "deletes Kubernetes resources"},
	{regexp.MustCompile(`\bdocker\s+(system|volume|image)\s+prune\b.*(-a|--all|-f|--force)`), "removes Docker data"},
	{regexp.MustCompile(`\bterraform\s+destroy\b`), "destroys infrastructure"},
	{regexp.MustCompile(`(?i)\bRemove-Item\b.*-Recurse\b.*-Force\b|(?i)\bRemove-Item\b.*-Force\b.*-Recurse\b`), "deletes files and folders without asking"},
	{regexp.MustCompile(`(?i)\b(rmdir|rd)\s+/s\s+/q\b`), "deletes folders without asking"},
	{regexp.MustCompile(`(?i)\bformat\s+[a-z]:`), "formats a disk"},
	{regexp.MustCompile(`:\(\)\s*\{\s*:\|:&\s*\};:`), "starts a fork bomb"},
	{regexp.MustCompile(`\b(shutdown|reboot|halt|poweroff)\b`), "shuts down or restarts the machine"},
	{regexp.MustCompile(`--force\b|--no-verify\b`), "skips safety checks"},
}
