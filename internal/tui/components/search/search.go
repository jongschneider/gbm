package search

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Model represents the search component
type Model struct {
	textInput textinput.Model
	active    bool
	width     int
}

// New creates a new search model
func New() Model {
	ti := textinput.New()
	ti.Placeholder = "Search..."
	ti.PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	ti.TextStyle = lipgloss.NewStyle()

	return Model{
		textInput: ti,
		active:    false,
		width:     80,
	}
}

// Update handles messages for the search component
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "/":
			m.active = true
			return m, m.textInput.Focus()
		case "esc":
			m.active = false
			m.textInput.Blur()
			m.textInput.SetValue("")
			return m, nil
		}
	}

	if m.active {
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		return m, cmd
	}

	return m, nil
}

// View renders the search component
func (m Model) View() string {
	if !m.active {
		return ""
	}

	return m.textInput.View()
}

// Value returns the current search value
func (m Model) Value() string {
	return m.textInput.Value()
}

// IsActive returns whether search is currently active
func (m Model) IsActive() bool {
	return m.active
}

// SetActive sets whether search is active
func (m Model) SetActive(active bool) Model {
	m.active = active
	if active {
		m.textInput.Focus()
	} else {
		m.textInput.Blur()
		m.textInput.SetValue("")
	}
	return m
}

// SetWidth sets the width of the search component
func (m Model) SetWidth(width int) Model {
	m.width = width
	m.textInput.Width = width
	return m
}

// Clear clears the search value
func (m Model) Clear() Model {
	m.textInput.SetValue("")
	return m
}

// Reset resets the search component to initial state
func (m Model) Reset() Model {
	m.active = false
	m.textInput.Blur()
	m.textInput.SetValue("")
	return m
}
