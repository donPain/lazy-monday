package styles

import "github.com/charmbracelet/lipgloss"

var (
	// K9s Palette
	K9sGreen  = lipgloss.Color("#a6e22e")
	K9sCyan   = lipgloss.Color("#66d9ef")
	K9sOrange = lipgloss.Color("#fd971f")
	K9sRed    = lipgloss.Color("#f92672")
	K9sGrey   = lipgloss.Color("#75715e")
	K9sFg     = lipgloss.Color("#f8f8f2")
	K9sBg     = lipgloss.Color("#272822")

	// Header Styles
	LogoStyle = lipgloss.NewStyle().
			Foreground(K9sOrange).
			Bold(true).
			Padding(0, 1)

	InfoKeyStyle = lipgloss.NewStyle().
			Foreground(K9sCyan).
			Bold(true)

	InfoValStyle = lipgloss.NewStyle().
			Foreground(K9sFg)

	// Context/Tab Styles
	ActiveContextStyle = lipgloss.NewStyle().
				Background(K9sGreen).
				Foreground(lipgloss.Color("#000")).
				Padding(0, 1).
				Bold(true)

	InactiveContextStyle = lipgloss.NewStyle().
				Foreground(K9sGrey).
				Padding(0, 1)

	// List Styles
	TitleStyle = lipgloss.NewStyle().
			Foreground(K9sBg).
			Background(K9sCyan).
			Padding(0, 1).
			Bold(true)

	// Command Line Style
	CommandStyle = lipgloss.NewStyle().
			Foreground(K9sFg).
			Background(lipgloss.Color("#3e3d32")).
			Padding(0, 1)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(K9sRed).
			Bold(true)
)
