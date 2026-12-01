package main

import "github.com/charmbracelet/lipgloss"

var baseStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("6"))

var statusStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("6")).
	Padding(0, 1, 0, 1).
	Foreground(lipgloss.Color("8"))

var helpStyle = lipgloss.NewStyle().
	Padding(0, 1, 0, 1).
	Width(78).
	Align(lipgloss.Left)
