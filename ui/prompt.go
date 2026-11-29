package ui

import (
	"errors"

	"github.com/charmbracelet/huh"
)

var ErrAborted = errors.New("cancelled")

func wrap(err error) error {
	if errors.Is(err, huh.ErrUserAborted) {
		return ErrAborted
	}
	return err
}

func theme() *huh.Theme { return huh.ThemeCharm() }

func Confirm(title string, defaultYes bool) (bool, error) {
	v := defaultYes
	err := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().Title(title).Affirmative("Yes").Negative("No").Value(&v),
	)).WithTheme(theme()).Run()
	return v, wrap(err)
}

func Input(title, placeholder, value string) (string, error) {
	v := value
	err := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title(title).Placeholder(placeholder).Value(&v),
	)).WithTheme(theme()).Run()
	return v, wrap(err)
}

func Password(title string) (string, error) {
	var v string
	err := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title(title).EchoMode(huh.EchoModePassword).Value(&v),
	)).WithTheme(theme()).Run()
	return v, wrap(err)
}
