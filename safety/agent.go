package safety

import (
	"fmt"
	"regexp"
)

var agentValuePattern = regexp.MustCompile(`^[A-Za-z0-9 _.,:/@=+%-]*$`)

const maxAgentValue = 500

func CheckAgentValue(name, value string) error {
	if len(value) > maxAgentValue {
		return fmt.Errorf("value for %s is too long", name)
	}
	if !agentValuePattern.MatchString(value) {
		return fmt.Errorf("value for %s may only use letters, numbers, spaces and . , : / @ = + %% - _ (no shell characters)", name)
	}
	return nil
}
