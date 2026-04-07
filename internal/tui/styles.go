package tui

import "github.com/charmbracelet/lipgloss"

// Colors
var (
	purple   = lipgloss.Color("#7D56F4")
	pink     = lipgloss.Color("#F25D94")
	green    = lipgloss.Color("#04B575")
	red      = lipgloss.Color("#FF4672")
	yellow   = lipgloss.Color("#FDFF90")
	white    = lipgloss.Color("#FAFAFA")
	subtle   = lipgloss.Color("#626262")
	darkGray = lipgloss.Color("#383838")
)

// Header
var headerStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(white).
	Background(purple).
	Padding(0, 1).
	MarginBottom(1)

// Panels
var panelStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(purple).
	Padding(0, 1)

var activePanelStyle = panelStyle.
	BorderForeground(pink)

func panelTitleStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Bold(true).
		Foreground(purple).
		MarginBottom(0)
}

// Status indicators
var statusRunning = lipgloss.NewStyle().Bold(true).Foreground(green)
var statusStopped = lipgloss.NewStyle().Bold(true).Foreground(red)

// File status colors
var (
	fileModified = lipgloss.NewStyle().Foreground(yellow)
	fileAdded    = lipgloss.NewStyle().Foreground(green)
	fileDeleted  = lipgloss.NewStyle().Foreground(red)
)

// Help bar
var helpStyle = lipgloss.NewStyle().
	Foreground(subtle).
	MarginTop(1)

var helpKeyStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#999999")).
	Bold(true)

var helpDescStyle = lipgloss.NewStyle().
	Foreground(subtle)

// Log entry
var logHashStyle = lipgloss.NewStyle().
	Foreground(purple)

var logMsgStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#CCCCCC"))

// Confirmation dialog
var confirmStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(yellow).
	Padding(1, 2).
	Bold(true)

// Dim label
var labelStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#999999"))

var valueStyle = lipgloss.NewStyle().
	Foreground(white)

// Conflict
var conflictStyle = lipgloss.NewStyle().
	Foreground(red).
	Bold(true)
