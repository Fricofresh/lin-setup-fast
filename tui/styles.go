package main

import "github.com/charmbracelet/lipgloss"

var (
	accent = lipgloss.Color("39") // blue accent, readable on dark and light

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("15")).
			Background(accent).
			Padding(0, 1)

	tabActiveStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(accent)

	tabStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("245"))

	rowStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("250"))

	selectedRowStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("15")).
				Background(lipgloss.Color("236"))

	dimStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))

	filterStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("15")).
			Background(lipgloss.Color("236")).
			Padding(0, 1)

	okStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)
	failStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
	warnStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	statusStyle = lipgloss.NewStyle()

	hintStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Background(lipgloss.Color("236"))

	borderColor = accent
)
