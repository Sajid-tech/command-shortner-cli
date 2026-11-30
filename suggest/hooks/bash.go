package hooks

import "fmt"

func bash(quotedLog string) string {
	return fmt.Sprintf(`__boost_last=""
__boost_record() {
  local c ts
  c=$(HISTTIMEFORMAT= builtin history 1 | sed -e 's/^ *[0-9]* *//')
  if [ -n "$c" ] && [ "$c" != "$__boost_last" ]; then
    __boost_last="$c"
    ts="${EPOCHSECONDS:-}"
    [ -n "$ts" ] || ts=$(date +%%s)
    printf '%%s\t%%s\n' "$ts" "$c" >> %s 2>/dev/null
  fi
}
case ";$PROMPT_COMMAND;" in *";__boost_record;"*) ;; *) PROMPT_COMMAND="__boost_record${PROMPT_COMMAND:+;$PROMPT_COMMAND}" ;; esac
`, quotedLog)
}
