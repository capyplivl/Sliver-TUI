package tui

import "github.com/charmbracelet/lipgloss"

var (
	colBg      = lipgloss.Color("#0b0e14")
	colFg      = lipgloss.Color("#c5c8c6")
	colDim     = lipgloss.Color("#5c6370")
	colAccent  = lipgloss.Color("#ff5f5f")
	colAccent2 = lipgloss.Color("#5fafff")
	colGood    = lipgloss.Color("#5fd75f")
	colWarn    = lipgloss.Color("#ffd75f")
	colPanel   = lipgloss.Color("#161b22")
)

var (
	styleApp = lipgloss.NewStyle().Foreground(colFg)

	styleTitle = lipgloss.NewStyle().
			Foreground(colBg).
			Background(colAccent).
			Bold(true).
			Padding(0, 1)

	styleTabActive = lipgloss.NewStyle().
			Foreground(colBg).
			Background(colAccent2).
			Bold(true).
			Padding(0, 2)

	styleTabInactive = lipgloss.NewStyle().
				Foreground(colDim).
				Padding(0, 2)

	styleStatus = lipgloss.NewStyle().
			Foreground(colFg).
			Background(colPanel).
			Padding(0, 1)

	styleStatusKey = lipgloss.NewStyle().
			Foreground(colAccent2).
			Bold(true)

	styleToastInfo = lipgloss.NewStyle().Foreground(colAccent2)
	styleToastGood = lipgloss.NewStyle().Foreground(colGood)
	styleToastWarn = lipgloss.NewStyle().Foreground(colWarn)
	styleToastErr  = lipgloss.NewStyle().Foreground(colAccent).Bold(true)

	styleErr = lipgloss.NewStyle().Foreground(colAccent).Bold(true)

	styleHint = lipgloss.NewStyle().Foreground(colDim).Italic(true)

	styleOverlay = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colAccent2).
			Background(colPanel).
			Padding(1, 2)

	styleFormLabel = lipgloss.NewStyle().Foreground(colAccent2).Bold(true)
	styleFormValue = lipgloss.NewStyle().Foreground(colFg)
	styleFormFocus = lipgloss.NewStyle().Foreground(colGood).Bold(true)

	styleGood = lipgloss.NewStyle().Foreground(colGood)
	styleDim  = lipgloss.NewStyle().Foreground(colDim)
)
