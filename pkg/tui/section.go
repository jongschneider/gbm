// Package tui provides reusable terminal UI components for wizard-style forms.
package tui

import tea "github.com/charmbracelet/bubbletea"

// Section defines the interface for list-based interactive views distinct from wizard Fields.
// Sections are full-screen views (like a worktree list) that can emit completion or cancellation messages.
type Section interface {
	// Bubble Tea Model methods
	Init() tea.Cmd
	Update(tea.Msg) (Section, tea.Cmd)
	View() string

	// Lifecycle methods
	Focus() tea.Cmd
	Blur() tea.Cmd

	// Configuration methods
	WithTheme(*Theme) Section
	WithWidth(int) Section
	WithHeight(int) Section
}

// SectionCompleteMsg signals that the section has completed and should emit a result.
// The Result can be any type (e.g., a selected path, a worktree name, or structured data).
type SectionCompleteMsg struct {
	Result any
}

// SectionCancelMsg signals that the user wants to cancel/quit the section without a result.
type SectionCancelMsg struct{}
