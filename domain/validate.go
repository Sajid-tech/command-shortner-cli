package domain

import (
	"fmt"
	"regexp"
)

var aliasNamePattern = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]*$`)

func ValidateName(name string) error {
	if name == "" {
		return fmt.Errorf("alias name cannot be empty")
	}
	if !aliasNamePattern.MatchString(name) {
		return fmt.Errorf("alias %q can only use letters, numbers, dots, underscores and dashes", name)
	}
	return nil
}
