package ui

import "github.com/charmbracelet/lipgloss"

var (
	activeStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))  // green
	inactiveStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))  // gray
	failedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))  // red
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("5"))
	helpStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	successStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	formLabelStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true)
)

func statusIndicator(state string) string {
	switch state {
	case "active":
		return activeStyle.Render("●")
	case "failed":
		return failedStyle.Render("●")
	default:
		return inactiveStyle.Render("○")
	}
}
