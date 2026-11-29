package hooks

import "fmt"

func zsh(quotedLog string) string {
	return fmt.Sprintf(`zmodload zsh/datetime 2>/dev/null
__boost_record() { print -r -- "${EPOCHSECONDS:-0}	$1" >> %s 2>/dev/null }
autoload -Uz add-zsh-hook && add-zsh-hook preexec __boost_record
`, quotedLog)
}
