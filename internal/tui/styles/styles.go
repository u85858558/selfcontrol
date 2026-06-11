// Package styles holds the Lip Gloss styling for the TUI.
package styles

import "github.com/charmbracelet/lipgloss"

var (
	Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4"))

	Active = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FF5F5F"))

	Idle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#04B575"))

	Timer = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFD166"))

	Selected = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7D56F4"))

	Item = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#CCCCCC"))

	Faint = lipgloss.NewStyle().Faint(true)

	ErrText = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5F5F"))

	Help = lipgloss.NewStyle().Faint(true)

	Box = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7D56F4")).
		Padding(1, 2)
)
