package ui

import (
	"errors"

	"github.com/charmbracelet/huh"
)

type Option struct {
	Label string
	Value string
}

func listHeight(n int) int {
	if n+2 > 15 {
		return 15
	}
	return n + 2
}

func Select(title string, options []Option, filter bool) (string, error) {
	if len(options) == 0 {
		return "", errors.New("nothing to choose from")
	}
	opts := make([]huh.Option[string], len(options))
	for i, o := range options {
		opts[i] = huh.NewOption(o.Label, o.Value)
	}
	var v string
	sel := huh.NewSelect[string]().Title(title).Options(opts...).Value(&v).Height(listHeight(len(options)))
	if filter {
		sel = sel.Filtering(true)
	}
	err := huh.NewForm(huh.NewGroup(sel)).WithTheme(theme()).Run()
	return v, wrap(err)
}

func MultiSelect(title string, options []Option, preselectAll bool) ([]string, error) {
	opts := make([]huh.Option[string], len(options))
	for i, o := range options {
		opts[i] = huh.NewOption(o.Label, o.Value).Selected(preselectAll)
	}
	var v []string
	err := huh.NewForm(huh.NewGroup(
		huh.NewMultiSelect[string]().Title(title).Options(opts...).Value(&v).Height(listHeight(len(options))),
	)).WithTheme(theme()).Run()
	return v, wrap(err)
}
