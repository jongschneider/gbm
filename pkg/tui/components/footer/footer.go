// Package footer provides a footer component for TUI applications.
package footer

import (
	"gbm/pkg/tui"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// MessageStyle represents the style of a message.
type MessageStyle int

const (
	MessageInfo MessageStyle = iota
	MessageSuccess
	MessageError
)

// Model represents a footer with help text and optional message.
type Model struct {
	helpText string
	message  string
	msgStyle MessageStyle
	theme    *tui.Theme
	width    int
}

// New creates a new footer Model.
func New(helpText string, theme *tui.Theme) *Model {
	if theme == nil {
		theme = tui.DefaultTheme()
	}
	return &Model{
		helpText: helpText,
		message:  "",
		msgStyle: MessageInfo,
		theme:    theme,
		width:    0,
	}
}

// SetMessage sets a transient message with the given style.
func (m *Model) SetMessage(msg string, style MessageStyle) {
	m.message = msg
	m.msgStyle = style
}

// ClearMessage clears the current message.
func (m *Model) ClearMessage() {
	m.message = ""
}

// SetWidth sets the width of the footer.
func (m *Model) SetWidth(width int) {
	m.width = width
}

// Init implements the Bubble Tea Model interface.
func (m *Model) Init() tea.Cmd {
	return nil
}

// Update implements the Bubble Tea Model interface.
func (m *Model) Update(msg tea.Msg) (*Model, tea.Cmd) {
	return m, nil
}

// View implements the Bubble Tea Model interface.
func (m *Model) View() string {
	// Determine message style
	var msgStyle lipgloss.Style
	switch m.msgStyle {
	case MessageSuccess:
		msgStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("46")) // Green
	case MessageError:
		msgStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196")) // Red
	default: // MessageInfo
		msgStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("243")) // Gray
	}

	// Help text style
	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("243"))

	// If message is present, show it
	if m.message != "" {
		content := msgStyle.Render(m.message)
		if m.width > 0 {
			content = lipgloss.NewStyle().Width(m.width).Render(content)
		}
		return content
	}

	// Otherwise show help text
	if m.width > 0 {
		return lipgloss.NewStyle().Width(m.width).Render(helpStyle.Render(m.helpText))
	}
	return helpStyle.Render(m.helpText)
}
