package worktrees

import (
	"fmt"
	"sync"

	"gbm/internal/git"
	"gbm/internal/tui/components/section"
	tuicontext "gbm/internal/tui/context"
	"gbm/internal/tui/tasks"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Worktree represents a single worktree row with its display data.
// This struct contains cached display values to avoid recalculating
// during rendering.
type Worktree struct {
	// Core git data
	Name       string // Worktree name
	Path       string // Absolute path
	Branch     string // Branch name
	Commit     string // Short commit hash
	IsBare     bool   // Is bare repository
	BaseBranch string // Base branch used to create

	// Display state
	IsCurrent bool              // True if this is the current worktree
	Kind      string            // "tracked" or "ad hoc"
	GitStatus string            // Git status symbol (✓, ↑, ↓, etc.)
	BranchSt  *git.BranchStatus // Cached branch status
}

// Model is the worktrees section component.
// It displays a table of worktrees and handles interactions like add, remove, switch, etc.
//
// Embeds section.BaseModel to get common functionality:
// - Table navigation (↑/↓)
// - Search (/)
// - Common update/view patterns
type Model struct {
	section.BaseModel

	// State
	Worktrees       []Worktree                    // All worktrees (unfiltered)
	FilteredRows    []table.Row                   // Currently displayed rows (filtered)
	TrackedBranches map[string]bool               // Cache of tracked branch names
	CurrentWorktree *git.Worktree                 // Current worktree (marked with *)
	BranchStatuses  map[string]*git.BranchStatus // Cached branch statuses

	// UI state
	ConfirmingDelete bool   // True if in delete confirmation mode
	DeleteTarget     string // Name of worktree to delete
	Message          string // Status message to display

	// Cache refresh tracking
	isRefreshing bool       // True while loading worktrees
	refreshMutex sync.Mutex // Protects concurrent refresh operations
}

// New creates a new worktrees section component.
// It initializes the table with columns for worktree display.
func New(id int, ctx *tuicontext.ProgramContext, gitSvc *git.Service) Model {
	baseModel := section.NewBaseModel(id, "worktrees", *ctx)

	// Set up table columns
	baseModel.Table.SetColumns([]table.Column{
		{Title: "Name", Width: 30},
		{Title: "Branch", Width: 50},
		{Title: "Kind", Width: 10},
		{Title: "Git Status", Width: 15},
	})

	return Model{
		BaseModel:       baseModel,
		Worktrees:       []Worktree{},
		FilteredRows:    []table.Row{},
		TrackedBranches: make(map[string]bool),
		BranchStatuses:  make(map[string]*git.BranchStatus),
		ConfirmingDelete: false,
		DeleteTarget:    "",
		Message:         "",
		isRefreshing:    false,
	}
}

// RefreshWorktreesMsg is sent when the worktrees list should be refreshed.
// This is typically sent by async tasks after operations like add/remove/rename.
type RefreshWorktreesMsg struct{}

// DeleteConfirmedMsg is sent when the user confirms deletion of a worktree.
type DeleteConfirmedMsg struct {
	WorktreeName string
}

// Update handles messages for the worktrees section.
// It processes both section-specific messages and delegates common ones to the base model.
func (m Model) Update(msg tea.Msg) tea.Cmd {
	// Handle section-specific messages
	switch msg := msg.(type) {
	case RefreshWorktreesMsg:
		return m.handleRefresh()

	case DeleteConfirmedMsg:
		return m.handleDelete(msg.WorktreeName)

	case tea.KeyMsg:
		return m.handleKeyPress(msg)
	}

	// Delegate common handling to base model (search, etc.)
	handled, cmd := m.BaseModel.BaseUpdate(msg)
	if handled {
		return cmd
	}

	// Handle table navigation
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "w":
			m.PrevRow()
			return nil
		case "down", "s":
			m.NextRow()
			return nil
		}
	}

	return nil
}

// handleKeyPress handles key bindings specific to the worktrees section.
func (m Model) handleKeyPress(msg tea.KeyMsg) tea.Cmd {
	// If in delete confirmation mode, handle y/n responses
	if m.ConfirmingDelete {
		switch msg.String() {
		case "y", "Y":
			// Return command to delete
			return func() tea.Msg {
				return DeleteConfirmedMsg{WorktreeName: m.DeleteTarget}
			}
		case "n", "N", "esc":
			// Cancel deletion
			m.ConfirmingDelete = false
			m.Message = ""
			return nil
		}
		return nil
	}

	// Normal mode key handling
	switch msg.String() {
	case "a":
		// Open add worktree dialog (TODO: implement in Task 9+)
		m.Message = "Add worktree (not yet implemented)"
		return nil

	case "d":
		// Initiate delete of selected worktree
		if m.CurrRow() >= 0 && m.CurrRow() < len(m.Worktrees) {
			wt := m.Worktrees[m.CurrRow()]
			m.DeleteTarget = wt.Name
			m.ConfirmingDelete = true
		}
		return nil

	case "l":
		// Pull selected worktree
		if m.CurrRow() >= 0 && m.CurrRow() < len(m.Worktrees) {
			wt := m.Worktrees[m.CurrRow()]
			m.Message = fmt.Sprintf("Pulling '%s'...", wt.Name)

			// Delegate to tasks system for async execution
			return tasks.PullWorktree(&m.BaseModel.Ctx, wt.Path, nil)
		}
		return nil

	case "p":
		// Push selected worktree
		if m.CurrRow() >= 0 && m.CurrRow() < len(m.Worktrees) {
			wt := m.Worktrees[m.CurrRow()]

			// Check if tracked
			if m.TrackedBranches[wt.Branch] {
				m.Message = fmt.Sprintf("Cannot push tracked worktree '%s'", wt.Name)
				return nil
			}

			m.Message = fmt.Sprintf("Pushing '%s'...", wt.Name)

			// Delegate to tasks system for async execution
			return tasks.PushWorktree(&m.BaseModel.Ctx, wt.Path, nil)
		}
		return nil

	case "enter", " ":
		// Switch to selected worktree
		if m.CurrRow() >= 0 && m.CurrRow() < len(m.Worktrees) {
			wt := m.Worktrees[m.CurrRow()]
			// In future, this would be a special message that the root model handles
			// For now, just show a message
			m.Message = fmt.Sprintf("Would switch to '%s' at %s", wt.Name, wt.Path)
		}
		return nil
	}

	return nil
}

// handleRefresh reloads the worktrees list from git and updates the table.
// This is called when worktrees are added, removed, or renamed.
func (m Model) handleRefresh() tea.Cmd {
	// Return an async task to load worktrees
	return func() tea.Msg {
		m.refreshMutex.Lock()
		defer m.refreshMutex.Unlock()

		// Only refresh if not already refreshing
		if m.isRefreshing {
			return RefreshWorktreesMsg{}
		}
		m.isRefreshing = true

		// Load worktrees from git service
		gitSvc := m.BaseModel.Ctx.GitService
		if gitSvc == nil {
			m.Message = "Error: git service not available"
			m.isRefreshing = false
			return RefreshWorktreesMsg{}
		}

		worktrees, err := gitSvc.ListWorktrees(false)
		if err != nil {
			m.Message = fmt.Sprintf("Error loading worktrees: %v", err)
			m.isRefreshing = false
			return RefreshWorktreesMsg{}
		}

		// Load current worktree
		current, _ := gitSvc.GetCurrentWorktree()

		// Convert to display format and rebuild table
		m.updateWorktrees(worktrees, current)
		m.isRefreshing = false

		return nil
	}
}

// handleDelete removes a worktree after confirmation.
func (m Model) handleDelete(name string) tea.Cmd {
	// Delegate to tasks system for async execution
	return tasks.RemoveWorktree(&m.BaseModel.Ctx, name, nil)
}

// updateWorktrees updates the internal worktree list and rebuilds the table display.
// This handles worktree categorization (current, tracked, ad hoc) and status fetching.
func (m *Model) updateWorktrees(worktrees []git.Worktree, current *git.Worktree) {
	m.CurrentWorktree = current

	// Rebuild display worktrees
	displayWorktrees := []Worktree{}

	// Categorize: current first, then tracked, then ad hoc
	var currentWorktrees []Worktree
	var trackedWorktrees []Worktree
	var adHocWorktrees []Worktree

	for _, wt := range worktrees {
		// Skip bare repository
		if wt.IsBare {
			continue
		}

		// Convert to display format
		displayWt := Worktree{
			Name:       wt.Name,
			Path:       wt.Path,
			Branch:     wt.Branch,
			Commit:     wt.Commit,
			IsBare:     wt.IsBare,
			BaseBranch: wt.BaseBranch,
			IsCurrent:  current != nil && wt.Name == current.Name,
		}

		// Determine kind
		if m.TrackedBranches[wt.Branch] {
			displayWt.Kind = "tracked"
		} else {
			displayWt.Kind = "ad hoc"
		}

		// Determine git status symbol (default to "—")
		displayWt.GitStatus = "—"

		// Categorize
		if displayWt.IsCurrent {
			currentWorktrees = append(currentWorktrees, displayWt)
		} else if m.TrackedBranches[wt.Branch] {
			trackedWorktrees = append(trackedWorktrees, displayWt)
		} else {
			adHocWorktrees = append(adHocWorktrees, displayWt)
		}
	}

	// Combine in priority order
	displayWorktrees = append(displayWorktrees, currentWorktrees...)
	displayWorktrees = append(displayWorktrees, trackedWorktrees...)
	displayWorktrees = append(displayWorktrees, adHocWorktrees...)

	m.Worktrees = displayWorktrees

	// Fetch branch statuses concurrently
	var wg sync.WaitGroup
	var mu sync.Mutex

	for i, wt := range m.Worktrees {
		if !wt.IsBare {
			wg.Add(1)
			go func(idx int, wtPath string, wtName string) {
				defer wg.Done()

				gitSvc := m.BaseModel.Ctx.GitService
				if gitSvc == nil {
					return
				}

				status, err := gitSvc.GetBranchStatus(wtPath)
				if err == nil && status != nil {
					mu.Lock()
					m.BranchStatuses[wtName] = status
					// Update git status symbol
					m.Worktrees[idx].BranchSt = status
					m.Worktrees[idx].GitStatus = formatGitStatus(status)
					mu.Unlock()
				}
			}(i, wt.Path, wt.Name)
		}
	}

	wg.Wait()

	// Update table with new rows
	m.updateTable()

	m.ConfirmingDelete = false
	m.DeleteTarget = ""
	if m.Message == "" || m.isRefreshing {
		m.Message = ""
	}
}

// updateTable rebuilds the table rows from the current worktrees list.
func (m *Model) updateTable() {
	rows := []table.Row{}

	for _, wt := range m.Worktrees {
		name := wt.Name
		if wt.IsCurrent {
			name = "* " + name
		}

		rows = append(rows, table.Row{
			name,
			wt.Branch,
			wt.Kind,
			wt.GitStatus,
		})
	}

	m.FilteredRows = rows
	m.BaseModel.ApplyTableRows(rows)

	// Reset cursor if out of bounds
	if m.CurrRow() >= len(rows) && len(rows) > 0 {
		m.SelectRow(len(rows) - 1)
	} else if len(rows) == 0 {
		m.SelectRow(0)
	}
}

// View renders the worktrees section.
// It displays the table, any status messages, and help text.
func (m Model) View() string {
	// Header
	header := m.RenderHeader()

	// Table body
	tableView := m.BaseModel.Table.View()

	// Status/message area
	var statusView string
	if m.ConfirmingDelete {
		confirmStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("208")).Bold(true)
		statusView = confirmStyle.Render(fmt.Sprintf("\nDelete worktree '%s'? (y/n): ", m.DeleteTarget))
	} else {
		if m.Message != "" {
			msgStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("120"))
			statusView = msgStyle.Render("\n" + m.Message)
		}

		// Help text
		helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
		help := "\n↑/↓: navigate • space/enter: switch • a: add • l: pull"

		// Only show push if selected worktree is not tracked
		if m.CurrRow() >= 0 && m.CurrRow() < len(m.Worktrees) {
			if !m.TrackedBranches[m.Worktrees[m.CurrRow()].Branch] {
				help += " • p: push"
			}
		}

		help += " • d: delete • /: search • q: quit\n"
		statusView += helpStyle.Render(help)
	}

	// Combine all parts
	return fmt.Sprintf("%s\n%s%s", header, tableView, statusView)
}

// formatGitStatus converts a BranchStatus into a display string.
// Returns symbols like ✓, ↑, ↓, ↕, or ?.
func formatGitStatus(status *git.BranchStatus) string {
	if status == nil {
		return "—"
	}

	if status.NoRemote {
		return "?"
	}

	if status.UpToDate {
		return "✓"
	}

	if status.Ahead > 0 && status.Behind > 0 {
		return fmt.Sprintf("↕ %d↑%d↓", status.Ahead, status.Behind)
	}

	if status.Ahead > 0 {
		return fmt.Sprintf("↑ %d", status.Ahead)
	}

	if status.Behind > 0 {
		return fmt.Sprintf("↓ %d", status.Behind)
	}

	return "—"
}
