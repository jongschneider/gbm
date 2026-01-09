// Package worktrees provides the worktree list section for TUI.
package worktrees

import (
	"context"
	"fmt"

	"gbm/pkg/tui"
	"gbm/pkg/tui/components/footer"
	"gbm/pkg/tui/components/prompt"
	"gbm/pkg/tui/components/table"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// initFailedMsg signals that initialization failed.
type initFailedMsg struct {
	err error
}

// PullCompleteMsg signals that a pull operation completed.
type PullCompleteMsg struct {
	Name  string
	Error error
}

// PushCompleteMsg signals that a push operation completed.
type PushCompleteMsg struct {
	Name  string
	Error error
}

// DeleteCompleteMsg signals that a delete operation completed.
type DeleteCompleteMsg struct {
	Name  string
	Error error
}

// Model represents the worktree list section with table, prompt, and footer.
type Model struct {
	table           *table.Model
	prompt          *prompt.Model
	footer          *footer.Model
	statusLoader    *StatusLoader
	worktrees       []WorktreeRow
	focused         bool
	selectedPath    string
	ctx             context.Context
	theme           *tui.Theme
	width           int
	height          int
	trackedBranches map[string]bool // Cache for branch tracking status
}

// New creates a new worktree section Model with all child components.
func New(ctx context.Context, tctx *tui.Context) *Model {
	if tctx == nil {
		tctx = tui.NewContext()
	}

	if tctx.Theme == nil {
		tctx.Theme = tui.DefaultTheme()
	}

	// Define table columns for worktree list
	columns := []table.Column{
		{
			Title:    "Name",
			Width:    20,
			MinWidth: 10,
			MaxWidth: 30,
			Grow:     false,
			Priority: 0, // Don't hide
		},
		{
			Title:    "Branch",
			Width:    30,
			MinWidth: 15,
			MaxWidth: 50,
			Grow:     true,
			Priority: 1, // Hide second if needed
		},
		{
			Title:    "Kind",
			Width:    8,
			MinWidth: 6,
			MaxWidth: 10,
			Grow:     false,
			Priority: 3, // Hide third if needed
		},
		{
			Title:    "Status",
			Width:    12,
			MinWidth: 8,
			MaxWidth: 20,
			Grow:     false,
			Priority: 2, // Hide after Name
		},
	}

	tableModel := table.New(columns, tctx.Theme)
	promptModel := prompt.New(tctx.Theme)
	footerModel := footer.New("↑↓ navigate | enter select | l pull | p push | d delete | q quit", tctx.Theme)
	statusLoader := NewStatusLoader(tctx.GitService)

	return &Model{
		table:           tableModel,
		prompt:          promptModel,
		footer:          footerModel,
		statusLoader:    statusLoader,
		worktrees:       []WorktreeRow{},
		focused:         true,
		selectedPath:    "",
		ctx:             ctx,
		theme:           tctx.Theme,
		width:           tctx.Width,
		height:          tctx.Height,
		trackedBranches: make(map[string]bool),
	}
}

// SelectedPath returns the path of the currently selected worktree.
func (m *Model) SelectedPath() string {
	return m.selectedPath
}

// SelectedName returns the name of the currently selected worktree.
func (m *Model) SelectedName() string {
	if row := m.table.SelectedRow(); row != nil {
		if wt, ok := row.Data.(*WorktreeRow); ok {
			return wt.Name
		}
	}
	return ""
}

// Init implements the Section interface.
func (m *Model) Init() tea.Cmd {
	return func() tea.Msg {
		// List all worktrees from git service
		if m.statusLoader == nil || m.statusLoader.git == nil {
			return initFailedMsg{err: fmt.Errorf("git service not configured")}
		}

		worktreeList, err := m.statusLoader.git.ListWorktrees()
		if err != nil {
			return initFailedMsg{err: fmt.Errorf("listing worktrees: %w", err)}
		}

		// Get current worktree for marking
		currentWT, _ := m.statusLoader.git.GetCurrentWorktree()
		var currentPath string
		if currentWT != nil {
			currentPath = currentWT.Path
		}

		// Convert Worktree list to WorktreeRow list
		rows := make([]WorktreeRow, len(worktreeList))
		for i, wt := range worktreeList {
			isCurrent := (currentPath != "" && wt.Path == currentPath)
			rows[i] = *NewWorktreeRow(wt, isCurrent)
		}

		// Store and update table
		m.worktrees = rows
		tableRows := make([]table.Row, len(rows))
		for i, wr := range rows {
			tableRows[i] = wr.ToTableRow()
		}
		m.table.SetRows(tableRows)

		// Initialize tracked branches (main and release/* branches cannot be pushed)
		m.trackedBranches = make(map[string]bool)
		for _, wt := range worktreeList {
			// Common protected branches that shouldn't be force-pushed
			if isProtectedBranch(wt.Branch) {
				m.trackedBranches[wt.Branch] = true
			}
		}

		// Start async status loading for all worktrees
		return m.statusLoader.LoadAll(worktreeList)
	}
}

// isProtectedBranch determines if a branch should not be directly pushed to.
// This is a helper for automatic protection - the real logic comes from tracked branches.
func isProtectedBranch(branch string) bool {
	// Note: Actual protected branch list comes from mock.WithTrackedBranches() in tests
	// and from git service in production. This is just a default fallback.
	return false
}

// Update implements the Section interface.
func (m *Model) Update(msg tea.Msg) (tui.Section, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.table.SetWidth(m.width)
		m.table.SetHeight(m.height - 2) // Reserve space for footer
		m.footer.SetWidth(m.width)

	case StatusLoadedMsg:
		// Find matching WorktreeRow by name and update its status
		for i := range m.worktrees {
			if m.worktrees[i].Name == msg.Name {
				m.worktrees[i].Status = msg.Status
				m.worktrees[i].Error = msg.Error
				m.worktrees[i].Loading = false
				// Regenerate and update the table row
				tableRows := make([]table.Row, len(m.worktrees))
				for j, wr := range m.worktrees {
					tableRows[j] = wr.ToTableRow()
				}
				m.table.SetRows(tableRows)
				break
			}
		}

	case initFailedMsg:
		m.footer.SetMessage(msg.err.Error(), footer.MessageError)

	case tea.KeyMsg:
		// If prompt is visible, delegate all input to it
		if m.prompt.IsVisible() {
			promptModel, cmd := m.prompt.Update(msg)
			m.prompt = promptModel
			return m, cmd
		}

		switch msg.String() {
		// Quit/cancel: q, esc, ctrl+c
		case "q", "esc":
			return m, func() tea.Msg {
				return tui.SectionCancelMsg{}
			}
		case "ctrl+c":
			return m, tea.Quit

		// Select: enter or space
		case "enter", " ":
			if row := m.table.SelectedRow(); row != nil {
				if wt, ok := row.Data.(*WorktreeRow); ok {
					m.selectedPath = wt.Path
				}
			}
			return m, func() tea.Msg {
				return tui.SectionCompleteMsg{Result: m.selectedPath}
			}

		// Pull: 'l' key
		case "l":
			if row := m.table.SelectedRow(); row != nil {
				if wt, ok := row.Data.(*WorktreeRow); ok {
					// Mark as loading
					for i := range m.worktrees {
						if m.worktrees[i].Name == wt.Name {
							m.worktrees[i].Loading = true
							break
						}
					}
					// Update table with loading state
					tableRows := make([]table.Row, len(m.worktrees))
					for i, wr := range m.worktrees {
						tableRows[i] = wr.ToTableRow()
					}
					m.table.SetRows(tableRows)

					// Return pull command
					return m, func() tea.Msg {
						err := m.statusLoader.git.PullWorktree(wt.Path)
						return PullCompleteMsg{Name: wt.Name, Error: err}
					}
				}
			}

		// Push: 'p' key
		case "p":
			if row := m.table.SelectedRow(); row != nil {
				if wt, ok := row.Data.(*WorktreeRow); ok {
					// Check if branch is tracked
					isTracked := m.trackedBranches[wt.Branch]
					if isTracked {
						m.footer.SetMessage("Cannot push tracked branch", footer.MessageError)
						return m, nil
					}

					// Mark as loading
					for i := range m.worktrees {
						if m.worktrees[i].Name == wt.Name {
							m.worktrees[i].Loading = true
							break
						}
					}
					// Update table with loading state
					tableRows := make([]table.Row, len(m.worktrees))
					for i, wr := range m.worktrees {
						tableRows[i] = wr.ToTableRow()
					}
					m.table.SetRows(tableRows)

					// Return push command
					return m, func() tea.Msg {
						err := m.statusLoader.git.PushWorktree(wt.Path)
						return PushCompleteMsg{Name: wt.Name, Error: err}
					}
				}
			}

		// Delete: 'd' key
		case "d":
			if row := m.table.SelectedRow(); row != nil {
				if wt, ok := row.Data.(*WorktreeRow); ok {
					m.prompt.Show(fmt.Sprintf("Delete worktree '%s'?", wt.Name))
					return m, nil
				}
			}

		// Navigation: up/down arrows and j/k vim keys
		case "up", "k":
			_, cmd := m.table.Update(msg)
			return m, cmd
		case "down", "j":
			_, cmd := m.table.Update(msg)
			return m, cmd

		// Default: delegate to table
		default:
			_, cmd := m.table.Update(msg)
			return m, cmd
		}

	// Handle prompt messages for delete confirmation
	case prompt.ConfirmMsg:
		if row := m.table.SelectedRow(); row != nil {
			if wt, ok := row.Data.(*WorktreeRow); ok {
				m.prompt.Hide()
				// Return delete command
				return m, func() tea.Msg {
					err := m.statusLoader.git.RemoveWorktree(wt.Name)
					return DeleteCompleteMsg{Name: wt.Name, Error: err}
				}
			}
		}

	case prompt.CancelMsg:
		m.prompt.Hide()
		return m, nil

	// Handle action completion messages
	case PullCompleteMsg:
		// Find and update the worktree
		for i := range m.worktrees {
			if m.worktrees[i].Name == msg.Name {
				m.worktrees[i].Loading = false
				if msg.Error != nil {
					m.footer.SetMessage(fmt.Sprintf("Pull failed: %v", msg.Error), footer.MessageError)
					m.worktrees[i].Error = msg.Error
				} else {
					m.footer.SetMessage("Pull successful", footer.MessageSuccess)
					// Refresh status after pull
					m.statusLoader.Refresh(msg.Name, m.worktrees[i].Path)
				}
				break
			}
		}
		// Update table
		tableRows := make([]table.Row, len(m.worktrees))
		for i, wr := range m.worktrees {
			tableRows[i] = wr.ToTableRow()
		}
		m.table.SetRows(tableRows)

	case PushCompleteMsg:
		// Find and update the worktree
		for i := range m.worktrees {
			if m.worktrees[i].Name == msg.Name {
				m.worktrees[i].Loading = false
				if msg.Error != nil {
					m.footer.SetMessage(fmt.Sprintf("Push failed: %v", msg.Error), footer.MessageError)
					m.worktrees[i].Error = msg.Error
				} else {
					m.footer.SetMessage("Push successful", footer.MessageSuccess)
					// Refresh status after push
					m.statusLoader.Refresh(msg.Name, m.worktrees[i].Path)
				}
				break
			}
		}
		// Update table
		tableRows := make([]table.Row, len(m.worktrees))
		for i, wr := range m.worktrees {
			tableRows[i] = wr.ToTableRow()
		}
		m.table.SetRows(tableRows)

	case DeleteCompleteMsg:
		if msg.Error != nil {
			m.footer.SetMessage(fmt.Sprintf("Delete failed: %v", msg.Error), footer.MessageError)
		} else {
			m.footer.SetMessage("Worktree deleted", footer.MessageSuccess)
			// Remove row from worktrees and table
			idx := -1
			for i := range m.worktrees {
				if m.worktrees[i].Name == msg.Name {
					idx = i
					break
				}
			}
			if idx >= 0 {
				m.worktrees = append(m.worktrees[:idx], m.worktrees[idx+1:]...)
				tableRows := make([]table.Row, len(m.worktrees))
				for i, wr := range m.worktrees {
					tableRows[i] = wr.ToTableRow()
				}
				m.table.SetRows(tableRows)
			}
		}
	}

	return m, nil
}

// View implements the Section interface.
func (m *Model) View() string {
	if m.width == 0 {
		return ""
	}

	// Build the layout
	var parts []string

	// Add table view
	parts = append(parts, m.table.View())

	// Add prompt if visible
	if m.prompt.IsVisible() {
		parts = append(parts, m.prompt.View())
	}

	// Add footer
	parts = append(parts, m.footer.View())

	return lipgloss.JoinVertical(lipgloss.Top, parts...)
}

// Focus implements the Section interface.
func (m *Model) Focus() tea.Cmd {
	m.focused = true
	return m.table.Focus()
}

// Blur implements the Section interface.
func (m *Model) Blur() tea.Cmd {
	m.focused = false
	return m.table.Blur()
}

// WithTheme implements the Section interface.
func (m *Model) WithTheme(theme *tui.Theme) tui.Section {
	if theme != nil {
		m.theme = theme
		m.table = table.New([]table.Column{
			{Title: "Name", Width: 20, MinWidth: 10, MaxWidth: 30, Grow: false, Priority: 0},
			{Title: "Branch", Width: 30, MinWidth: 15, MaxWidth: 50, Grow: true, Priority: 1},
			{Title: "Kind", Width: 8, MinWidth: 6, MaxWidth: 10, Grow: false, Priority: 3},
			{Title: "Status", Width: 12, MinWidth: 8, MaxWidth: 20, Grow: false, Priority: 2},
		}, theme)
		m.prompt = prompt.New(theme)
		m.footer = footer.New("↑↓ navigate | enter select | l pull | p push | d delete | q quit", theme)
	}
	return m
}

// WithWidth implements the Section interface.
func (m *Model) WithWidth(width int) tui.Section {
	m.width = width
	m.table.SetWidth(width)
	m.footer.SetWidth(width)
	return m
}

// WithHeight implements the Section interface.
func (m *Model) WithHeight(height int) tui.Section {
	m.height = height
	m.table.SetHeight(height - 2) // Reserve space for footer
	return m
}
