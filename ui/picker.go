package ui

import (
	"errors"
	"os"

	"github.com/charmbracelet/huh"
	"golang.org/x/term"
)

type Option struct {
	Label string
	Value string
}

const pickerChrome = 6

var terminalRows = func() int {
	_, h, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || h <= 0 {
		return 24
	}
	return h
}

func listHeight(options, rows int) (int, bool) {
	visible := rows - pickerChrome
	if visible < 5 {
		visible = 5
	}
	if options <= visible {
		return 0, false
	}
	return visible + 2, true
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
	sel := huh.NewSelect[string]().Title(title).Options(opts...).Value(&v)
	if h, needed := listHeight(len(options), terminalRows()); needed {
		sel = sel.Height(h)
	}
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
	sel := huh.NewMultiSelect[string]().Title(title).Options(opts...).Value(&v)
	if h, needed := listHeight(len(options), terminalRows()); needed {
		sel = sel.Height(h)
	}
	err := huh.NewForm(huh.NewGroup(sel)).WithTheme(theme()).Run()
	return v, wrap(err)
}
