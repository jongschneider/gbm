package tui

import "github.com/charmbracelet/lipgloss"

// FieldStyles contains lipgloss styles for rendering a field in a particular state.
type FieldStyles struct {
	Title       lipgloss.Style
	Description lipgloss.Style
	Input       lipgloss.Style
	Error       lipgloss.Style
}

// Theme contains visual styles for TUI components.
type Theme struct {
	Focused FieldStyles
	Blurred FieldStyles
}

// DefaultTheme returns a Theme with sensible default styles that work
// on both light and dark terminal backgrounds.
func DefaultTheme() *Theme {
	return &Theme{
		Focused: FieldStyles{
			// Bright, bold styles for focused fields
			Title:       lipgloss.NewStyle().Bold(true).Foreground(ColorFocused).Underline(true),
			Description: lipgloss.NewStyle().Foreground(lipgloss.Color("246")).Italic(true),
			Input:       lipgloss.NewStyle().Foreground(lipgloss.Color("255")).Background(ColorBorder).Bold(true),
			Error:       lipgloss.NewStyle().Foreground(ColorError).Bold(true),
		},
		Blurred: FieldStyles{
			// Muted styles for blurred fields
			Title:       lipgloss.NewStyle().Foreground(ColorMuted),
			Description: lipgloss.NewStyle().Foreground(ColorBackground),
			Input:       lipgloss.NewStyle().Foreground(ColorInfo),
			Error:       lipgloss.NewStyle().Foreground(lipgloss.Color("124")),
		},
	}
}
