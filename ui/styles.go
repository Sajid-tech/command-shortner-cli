package ui

import "github.com/charmbracelet/lipgloss"

var (
	Green   = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	Red     = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	Yellow  = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	Cyan    = lipgloss.NewStyle().Foreground(lipgloss.Color("14"))
	Magenta = lipgloss.NewStyle().Foreground(lipgloss.Color("13"))
	Dim     = lipgloss.NewStyle().Faint(true)
	Bold    = lipgloss.NewStyle().Bold(true)
	Accent  = lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Bold(true)
)
