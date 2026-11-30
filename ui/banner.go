package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	RepoURL   = "https://github.com/Sajid-tech/command-shortner-cli"
	MadeBy    = "made by Sajid Hussain"
	logoStart = "#22d3ee"
	logoEnd   = "#a78bfa"
)

var logoLines = []string{
	"█▄▄ █▀█ █▀█ █▀ ▀█▀",
	"█▄█ █▄█ █▄█ ▄█  █ ",
}

type WelcomeKind string

const (
	WelcomeInstalled WelcomeKind = "installed"
	WelcomeUpdated   WelcomeKind = "updated"
	WelcomeCurrent   WelcomeKind = "current"
)

const UpdateCommand = "npm install -g command-shortner@latest"

type Welcome struct {
	Kind       WelcomeKind
	Version    string
	Previous   string
	Latest     string
	ShellReady bool
	ShellAdded bool
	ShellBlock bool
}

const ExecutionPolicyFix = "Set-ExecutionPolicy -Scope CurrentUser RemoteSigned"

func gradient(r *lipgloss.Renderer, text string) string {
	runes := []rune(text)
	var b strings.Builder
	for i, ch := range runes {
		if ch == ' ' {
			b.WriteRune(ch)
			continue
		}
		color := mix(logoStart, logoEnd, float64(i)/float64(max(len(runes)-1, 1)))
		b.WriteString(r.NewStyle().Foreground(lipgloss.Color(color)).Bold(true).Render(string(ch)))
	}
	return b.String()
}

func mix(from, to string, t float64) string {
	var r1, g1, b1, r2, g2, b2 int
	fmt.Sscanf(from, "#%02x%02x%02x", &r1, &g1, &b1)
	fmt.Sscanf(to, "#%02x%02x%02x", &r2, &g2, &b2)
	lerp := func(a, b int) int { return a + int(float64(b-a)*t+0.5) }
	return fmt.Sprintf("#%02x%02x%02x", lerp(r1, r2), lerp(g1, g2), lerp(b1, b2))
}

func RenderWelcome(r *lipgloss.Renderer, w Welcome) string {
	if r == nil {
		r = lipgloss.DefaultRenderer()
	}
	bold := r.NewStyle().Bold(true)
	dim := r.NewStyle().Faint(true)
	green := r.NewStyle().Foreground(lipgloss.Color("10"))
	cyan := r.NewStyle().Foreground(lipgloss.Color("14"))

	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(" " + gradient(r, logoLines[0]) + "   " + bold.Render("boost "+w.Version) + dim.Render(" · command-shortner") + "\n")
	b.WriteString(" " + gradient(r, logoLines[1]) + "   " + dim.Render(MadeBy) + "\n\n")

	switch w.Kind {
	case WelcomeUpdated:
		from := ""
		if w.Previous != "" {
			from = w.Previous + " → "
		}
		b.WriteString(" " + green.Render("✔ Updated "+from+w.Version) + "\n")
		b.WriteString("   " + dim.Render("What's new → ") + cyan.Render(RepoURL+"/releases/tag/v"+w.Version) + "\n")
	case WelcomeCurrent:
		if w.Latest == "" {
			b.WriteString(" " + green.Render("✔ Already installed · boost "+w.Version+" is the latest version") + "\n")
		} else {
			b.WriteString(" " + green.Render("✔ Already installed · boost "+w.Version) + "\n")
		}
		b.WriteString("   " + dim.Render("Your aliases and settings are kept · run ") + cyan.Render("boost") + dim.Render(" to see them") + "\n")
	default:
		b.WriteString(" " + green.Render("✔ Installed. Try it:") + "\n")
		rows := [][2]string{
			{`boost add gs "git status"`, "save a command"},
			{"boost gs", "run it"},
			{"boost", "search everything"},
		}
		for _, row := range rows {
			b.WriteString("   " + cyan.Render(row[0]) + strings.Repeat(" ", max(2, 28-len(row[0]))) + dim.Render(row[1]) + "\n")
		}
	}
	if w.Latest != "" {
		b.WriteString(" " + r.NewStyle().Foreground(lipgloss.Color("11")).Render("⬆ boost "+w.Latest+" is available") + dim.Render(" · update with: ") + cyan.Render(UpdateCommand) + "\n")
	}
	b.WriteString("\n")
	switch {
	case w.ShellAdded:
		b.WriteString(" " + green.Render("✔ You can now type aliases directly: ") + cyan.Render("deploy") + dim.Render(" instead of ") + cyan.Render("boost deploy") + "\n")
		b.WriteString("   " + dim.Render("Open a new terminal to start · turn off: boost shell --uninstall") + "\n")
	case w.ShellReady:
		b.WriteString(" " + dim.Render("Type aliases directly: ") + cyan.Render("deploy") + dim.Render(" works like ") + cyan.Render("boost deploy") + dim.Render(" (in new terminals)") + "\n")
	default:
		b.WriteString(" " + dim.Render(`Tip: add  eval "$(boost shell)"  to your shell config to type aliases directly`) + "\n")
	}
	if w.ShellBlock {
		b.WriteString(" " + r.NewStyle().Foreground(lipgloss.Color("11")).Render("! PowerShell blocks profile scripts on this PC, so typing aliases directly is off.") + "\n")
		b.WriteString("   " + dim.Render("Turn it on (one time): ") + cyan.Render(ExecutionPolicyFix) + "\n")
	}
	b.WriteString(" " + dim.Render("Docs → ") + cyan.Render(RepoURL) + "\n\n")
	return b.String()
}
