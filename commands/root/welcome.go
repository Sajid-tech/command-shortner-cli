package root

import (
	"io"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/spf13/cobra"

	"github.com/Sajid-tech/command-shortner-cli/checks"
	"github.com/Sajid-tech/command-shortner-cli/platform"
	"github.com/Sajid-tech/command-shortner-cli/shellsetup"
	"github.com/Sajid-tech/command-shortner-cli/storage"
	"github.com/Sajid-tech/command-shortner-cli/ui"
	"github.com/Sajid-tech/command-shortner-cli/update"
)

var (
	openTerminal  = platform.OpenTerminal
	interactive   = ui.IsInteractive
	latestVersion = func(current string) string {
		return update.Checker{Current: current, Timeout: 2 * time.Second}.Fetch()
	}
)

type welcomeMode int

const (
	welcomeOnce welcomeMode = iota
	welcomeForce
	welcomeInstall
)

func isReleaseVersion(v string) bool {
	return v != "" && v != "dev" && v != "test" && !strings.HasSuffix(v, "-dev")
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func WelcomeFor(st *storage.State, version string) (ui.Welcome, bool) {
	if !isReleaseVersion(version) || st.LastSeenVersion == version {
		return ui.Welcome{}, false
	}
	if st.LastSeenVersion != "" {
		return ui.Welcome{Kind: ui.WelcomeUpdated, Version: version, Previous: st.LastSeenVersion}, true
	}
	for _, legacy := range storage.LegacyConfigFiles() {
		if fileExists(legacy) {
			return ui.Welcome{Kind: ui.WelcomeUpdated, Version: version, Previous: "2.x"}, true
		}
	}
	if fileExists(storage.ConfigFile()) || fileExists(storage.StateFile()) {
		return ui.Welcome{Kind: ui.WelcomeUpdated, Version: version}, true
	}
	return ui.Welcome{Kind: ui.WelcomeInstalled, Version: version}, true
}

func InstallWelcome(st *storage.State, version string) ui.Welcome {
	if w, ok := WelcomeFor(st, version); ok {
		return w
	}
	return ui.Welcome{Kind: ui.WelcomeCurrent, Version: version}
}

func newerRelease(current string) string {
	if !isReleaseVersion(current) || os.Getenv("BOOST_NO_UPDATE_CHECK") != "" {
		return ""
	}
	latest := latestVersion(current)
	if latest != "" && checks.Compare(latest, current) > 0 {
		return latest
	}
	return ""
}

func showWelcome(w io.Writer, r *lipgloss.Renderer, version string, mode welcomeMode) bool {
	st := storage.LoadState()
	welcome, ok := WelcomeFor(st, version)
	switch {
	case mode == welcomeInstall:
		welcome = InstallWelcome(st, version)
		welcome.Latest = newerRelease(version)
	case !ok && mode == welcomeOnce:
		return false
	case !ok:
		welcome = ui.Welcome{Kind: ui.WelcomeInstalled, Version: version}
	}
	setup := shellsetup.Auto(st)
	welcome.ShellReady = setup.Ready()
	welcome.ShellAdded = setup.Status == shellsetup.StatusAdded
	welcome.ShellBlock = setup.Blocked()
	if _, err := io.WriteString(w, ui.RenderWelcome(r, welcome)); err != nil {
		return false
	}
	st.LastSeenVersion = version
	_ = st.Save()
	return true
}

func setupWithoutBanner(version string) {
	st := storage.LoadState()
	if _, due := WelcomeFor(st, version); !due {
		return
	}
	shellsetup.Auto(st)
	st.LastSeenVersion = version
	_ = st.Save()
}

func bannerAllowed() bool {
	return os.Getenv("BOOST_NO_BANNER") == "" && os.Getenv("CI") == ""
}

func skipsFirstRunBanner(args []string) bool {
	if len(args) == 0 {
		return false
	}
	first := args[0]
	return quietCommands[first] || strings.HasPrefix(first, "__") || first == "--version" || first == "-v" || first == "version"
}

func maybeFirstRunWelcome(version string, args []string) {
	if !interactive() || skipsFirstRunBanner(args) {
		return
	}
	if !bannerAllowed() {
		setupWithoutBanner(version)
		return
	}
	showWelcome(ui.Out, lipgloss.DefaultRenderer(), version, welcomeOnce)
}

func terminalRenderer(term *os.File) (*lipgloss.Renderer, func()) {
	colors, restore := platform.PrepareConsole(term)
	r := lipgloss.NewRenderer(term)
	if !colors {
		r.SetColorProfile(termenv.Ascii)
	}
	return r, restore
}

func NewWelcomeCmd(version string) *cobra.Command {
	var toTerminal, force, install bool
	cmd := &cobra.Command{
		Use:    "__welcome",
		Hidden: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !bannerAllowed() {
				setupWithoutBanner(version)
				return nil
			}
			mode := welcomeOnce
			switch {
			case install:
				mode = welcomeInstall
			case force:
				mode = welcomeForce
			}
			if !toTerminal {
				showWelcome(ui.Out, lipgloss.DefaultRenderer(), version, mode)
				return nil
			}
			term, err := openTerminal()
			if err != nil {
				shellsetup.Auto(storage.LoadState())
				return nil
			}
			defer term.Close()
			r, restore := terminalRenderer(term)
			defer restore()
			showWelcome(term, r, version, mode)
			return nil
		},
	}
	cmd.Flags().BoolVar(&toTerminal, "tty", false, "write straight to the terminal")
	cmd.Flags().BoolVar(&force, "force", false, "show even if already shown for this version")
	cmd.Flags().BoolVar(&install, "install", false, "called by the npm installer: always show, including reinstalls")
	return cmd
}
