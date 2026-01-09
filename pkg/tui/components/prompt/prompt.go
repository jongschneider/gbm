// Package prompt provides a confirmation prompt component for TUI applications.
package prompt

import (
	"gbm/pkg/tui"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ConfirmMsg is sent when the user confirms the prompt.
type ConfirmMsg struct{}

// CancelMsg is sent when the user cancels the prompt.
type CancelMsg struct{}

// Model represents an inline confirmation prompt.
type Model struct {
	visible  bool
	question string
	selected bool // true = Yes, false = No
	theme    *tui.Theme
}

// New creates a new prompt Model (hidden by default).
func New(theme *tui.Theme) *Model {
	if theme == nil {
		theme = tui.DefaultTheme()
	}
	return &Model{
		visible:  false,
		question: "",
		selected: false, // Default to "No" for safety
		theme:    theme,
	}
}

// Show displays the prompt with the given question.
func (m *Model) Show(question string) {
	m.question = question
	m.visible = true
	m.selected = false // Reset to "No" for safety
}

// Hide hides the prompt.
func (m *Model) Hide() {
	m.visible = false
	m.question = ""
}

// IsVisible returns whether the prompt is currently visible.
func (m *Model) IsVisible() bool {
	return m.visible
}

// Init implements the Bubble Tea Model interface.
func (m *Model) Init() tea.Cmd {
	return nil
}

// Update implements the Bubble Tea Model interface.
func (m *Model) Update(msg tea.Msg) (*Model, tea.Cmd) {
	if !m.visible {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		// Immediate confirm with y/Y
		case "y", "Y":
			m.Hide()
			return m, func() tea.Msg { return ConfirmMsg{} }

		// Immediate cancel with n/N/esc
		case "n", "N", "esc":
			m.Hide()
			return m, func() tea.Msg { return CancelMsg{} }

		// Toggle selection with left/right/tab
		case "left", "h":
			m.selected = true // Select "Yes"
			return m, nil

		case "right", "l":
			m.selected = false // Select "No"
			return m, nil

		case "tab":
			m.selected = !m.selected
			return m, nil

		// Confirm current selection with enter
		case "enter":
			m.Hide()
			if m.selected {
				return m, func() tea.Msg { return ConfirmMsg{} }
			}
			return m, func() tea.Msg { return CancelMsg{} }
		}
	}

	return m, nil
}

// View implements the Bubble Tea Model interface.
func (m *Model) View() string {
	if !m.visible {
		return ""
	}

	// Styles for the prompt
	questionStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("229")).
		Bold(true)

	selectedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Padding(0, 1)

	unselectedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("244")).
		Padding(0, 1)

	// Build the view
	var yesStr, noStr string
	if m.selected {
		yesStr = selectedStyle.Render("Yes")
		noStr = unselectedStyle.Render("No")
	} else {
		yesStr = unselectedStyle.Render("Yes")
		noStr = selectedStyle.Render("No")
	}

	return lipgloss.JoinHorizontal(
		lipgloss.Center,
		questionStyle.Render(m.question+" "),
		yesStr,
		" ",
		noStr,
	)
}
