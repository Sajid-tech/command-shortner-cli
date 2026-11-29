package shared

import (
	"fmt"
	"strings"

	"github.com/Sajid-tech/command-shortner-cli/domain"
	"github.com/Sajid-tech/command-shortner-cli/shell"
	"github.com/Sajid-tech/command-shortner-cli/ui"
)

const (
	choosePick = "pick"
	chooseKeep = "keep"
)

var (
	askChoice = ui.Select
	askName   = ui.Input
	canAsk    = ui.IsInteractive
)

func ChooseName(name string, taken func(string) bool) (string, error) {
	for {
		clash, found := shell.FindClash(name)
		if !found {
			return name, nil
		}
		ui.Warn("%s", clash.Message())
		if !canAsk() {
			return name, nil
		}
		choice, err := askChoice("Choose a different alias name?", []ui.Option{
			{Label: "Yes, pick a different name", Value: choosePick},
			{Label: fmt.Sprintf("No, keep %q (run it with: boost %s)", name, name), Value: chooseKeep},
		}, false)
		if err != nil {
			return "", DescribeRunError(err)
		}
		if choice == chooseKeep {
			return name, nil
		}
		next, err := askNewName(taken)
		if err != nil {
			return "", err
		}
		name = next
	}
}

func askNewName(taken func(string) bool) (string, error) {
	for {
		next, err := askName("New alias name", "e.g. today", "")
		if err != nil {
			return "", DescribeRunError(err)
		}
		next = strings.TrimSpace(next)
		if err := domain.ValidateName(next); err != nil {
			ui.Error("%v", err)
			continue
		}
		if taken != nil && taken(next) {
			ui.Error("alias %q already exists", next)
			continue
		}
		return next, nil
	}
}

func ClashingNames(names []string) []string {
	var out []string
	for _, n := range names {
		if _, found := shell.FindClash(n); found {
			out = append(out, n)
		}
	}
	return out
}

func WarnClashes(names []string) {
	clashing := ClashingNames(names)
	if len(clashing) == 0 {
		return
	}
	ui.Warn("These names are already commands on your computer, so use them with \"boost <name>\": %s", strings.Join(clashing, ", "))
}
