package hooks

import "fmt"

func fish(quotedLog string) string {
	return fmt.Sprintf(`function __boost_record --on-event fish_preexec
    printf '%%s\t%%s\n' (date +%%s) "$argv" >> %s 2>/dev/null
end
`, quotedLog)
}
