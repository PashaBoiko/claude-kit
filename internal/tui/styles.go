package tui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	ColorPrimary   = lipgloss.Color("#7C3AED") // purple
	ColorSuccess   = lipgloss.Color("#10B981") // green
	ColorWarning   = lipgloss.Color("#F59E0B") // amber
	ColorError     = lipgloss.Color("#EF4444") // red
	ColorMuted     = lipgloss.Color("#6B7280") // gray
	ColorHighlight = lipgloss.Color("#3B82F6") // blue

	// Styles
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPrimary).
			MarginBottom(1)

	SectionStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorHighlight).
			MarginTop(1)

	SelectedStyle = lipgloss.NewStyle().
			Foreground(ColorSuccess).
			Bold(true)

	UnselectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF"))

	CursorStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true)

	DescriptionStyle = lipgloss.NewStyle().
				Foreground(ColorMuted).
				PaddingLeft(4)

	StatusInstalled = lipgloss.NewStyle().
			Foreground(ColorSuccess).
			Bold(true)

	StatusAvailable = lipgloss.NewStyle().
			Foreground(ColorMuted)

	StatusOutdated = lipgloss.NewStyle().
			Foreground(ColorWarning).
			Bold(true)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(ColorError).
			Bold(true)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(ColorSuccess).
			Bold(true)

	CheckMark = SelectedStyle.Render("[x]")
	EmptyMark = UnselectedStyle.Render("[ ]")
	Cursor    = CursorStyle.Render(">")
)
