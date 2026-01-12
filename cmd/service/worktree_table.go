package service

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"gbm/internal/git"
	"gbm/pkg/tui/async"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

var baseStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("240"))

type worktreeTableModel struct {
	table            table.Model
	worktrees        []git.Worktree
	trackedBranches  map[string]bool
	svc              *Service
	currentWorktree  *git.Worktree // Track current worktree for state updates
	confirmingDelete bool
	deleteTarget     int
	message          string
	switchOutput     string // Worktree path to output after TUI exit
	branchStatuses   map[string]*git.BranchStatus

	// Async infrastructure fields
	asyncStatuses   map[int]*async.Cell[string] //nolint:unused // Used in future stories for branch status loading
	asyncOperations map[int]*async.Cell[string] //nolint:unused // Used in future stories for pull/push/delete operations
	operationStates map[int]operationState      //nolint:unused // Used in future stories for operation results with auto-clear timing
}

func newWorktreeTable(worktrees []git.Worktree, trackedBranches map[string]bool, currentWorktree *git.Worktree, svc *Service) worktreeTableModel {
	columns := []table.Column{
		{Title: "Name", Width: 30},
		{Title: "Branch", Width: 50},
		{Title: "Kind", Width: 10},
		{Title: "Git Status", Width: 15},
	}

	// Fetch all worktrees once at repo level for efficiency
	repoRoot, _ := svc.Git.FindGitRoot(".")
	if repoRoot != "" {
		cmd := exec.Command("git", "-C", repoRoot, "fetch", "--all", "--quiet")
		_ = cmd.Run() // Ignore errors, continue with stale info if fetch fails
	}

	// Fetch branch statuses for all worktrees concurrently
	branchStatuses := make(map[string]*git.BranchStatus)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, wt := range worktrees {
		if wt.IsBare {
			continue
		}

		wg.Add(1)
		go func(worktree git.Worktree) {
			defer wg.Done()
			status, err := svc.Git.GetBranchStatus(worktree.Path)
			if err == nil && status != nil {
				mu.Lock()
				branchStatuses[worktree.Name] = status
				mu.Unlock()
			}
		}(wt)

	}
	wg.Wait()

	rows := []table.Row{}
	for _, wt := range worktrees {
		kind := "ad hoc"
		if trackedBranches[wt.Branch] {
			kind = "tracked"
		}

		// Get git status symbol
		gitStatus := "—"
		if status, ok := branchStatuses[wt.Name]; ok && status != nil {
			if status.NoRemote {
				gitStatus = "?"
			} else if status.UpToDate {
				gitStatus = "✓"
			} else if status.Ahead > 0 && status.Behind > 0 {
				gitStatus = fmt.Sprintf("↕ %d↑%d↓", status.Ahead, status.Behind)
			} else if status.Ahead > 0 {
				gitStatus = fmt.Sprintf("↑ %d", status.Ahead)
			} else if status.Behind > 0 {
				gitStatus = fmt.Sprintf("↓ %d", status.Behind)
			}
		}

		// Add * indicator if this is the current worktree
		name := wt.Name
		if currentWorktree != nil && wt.Name == currentWorktree.Name {
			name = "* " + name
		}

		rows = append(rows, table.Row{
			name,
			wt.Branch,
			kind,
			gitStatus,
		})
	}

	// Calculate appropriate height (show all rows, or 25 max)
	// Add 1 to account for header row
	height := min(len(rows)+1, 26)

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(height),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(s)

	return worktreeTableModel{
		table:            t,
		worktrees:        worktrees,
		trackedBranches:  trackedBranches,
		currentWorktree:  currentWorktree,
		svc:              svc,
		branchStatuses:   branchStatuses,
		confirmingDelete: false,
		deleteTarget:     -1,
		asyncStatuses:    make(map[int]*async.Cell[string]),
		asyncOperations:  make(map[int]*async.Cell[string]),
		operationStates:  make(map[int]operationState),
	}
}

func (m worktreeTableModel) Init() tea.Cmd {
	cmds := []tea.Cmd{m.tickCmd()}

	// Create async cells for each worktree status and start loading
	for i, wt := range m.worktrees {
		if wt.IsBare {
			continue
		}

		// Create a fetch function for this worktree
		worktreeIndex := i
		worktreePath := wt.Path
		worktreeName := wt.Name

		fetchFn := func() (string, error) {
			// Run git fetch for this worktree
			cmd := exec.Command("git", "-C", worktreePath, "fetch", "origin", "--quiet")
			_ = cmd.Run() // Ignore fetch errors, continue with stale info if needed

			// Get branch status
			status, err := m.svc.Git.GetBranchStatus(worktreePath)
			if err != nil {
				return "", fmt.Errorf("failed to get branch status for %s: %w", worktreeName, err)
			}

			// Format status string
			if status == nil {
				return "?", nil
			}

			if status.NoRemote {
				return "?", nil
			} else if status.UpToDate {
				return "✓", nil
			} else if status.Ahead > 0 && status.Behind > 0 {
				return fmt.Sprintf("↕ %d↑%d↓", status.Ahead, status.Behind), nil
			} else if status.Ahead > 0 {
				return fmt.Sprintf("↑ %d", status.Ahead), nil
			} else if status.Behind > 0 {
				return fmt.Sprintf("↓ %d", status.Behind), nil
			}

			return "—", nil
		}

		// Create Eval and Cell
		eval := async.New(fetchFn)
		cell := async.NewCell(eval)

		// Store the cell
		m.asyncStatuses[worktreeIndex] = cell

		// Start loading and collect the command
		if loadCmd := cell.StartLoading(); loadCmd != nil {
			cmds = append(cmds, loadCmd)
		}
	}

	return tea.Batch(cmds...)
}

// tickCmd returns a command that sends tick messages for spinner animation.
func (m worktreeTableModel) tickCmd() tea.Cmd {
	return tea.Every(100*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg{}
	})
}



// refreshTable re-fetches worktrees and rebuilds the table with fresh data
func (m worktreeTableModel) refreshTable() worktreeTableModel {
	// Refresh worktrees list
	worktrees, err := m.svc.Git.ListWorktrees(false)
	if err != nil {
		m.message = fmt.Sprintf("Error refreshing: %v", err)
		return m
	}

	// Categorize worktrees: current first (if found), then tracked, then ad hoc (exclude bare)
	var sortedWorktrees []git.Worktree
	var trackedWorktrees []git.Worktree
	var adHocWorktrees []git.Worktree

	for _, wt := range worktrees {
		if wt.IsBare {
			// Skip bare repository
			continue
		}
		if m.currentWorktree != nil && wt.Name == m.currentWorktree.Name {
			// Add current worktree first and skip categorization
			sortedWorktrees = append(sortedWorktrees, wt)
			continue
		}

		if m.trackedBranches[wt.Branch] {
			trackedWorktrees = append(trackedWorktrees, wt)
			continue
		}
		adHocWorktrees = append(adHocWorktrees, wt)
	}

	// Append categorized worktrees in priority order: tracked, ad hoc
	sortedWorktrees = append(sortedWorktrees, trackedWorktrees...)
	sortedWorktrees = append(sortedWorktrees, adHocWorktrees...)

	// Rebuild the table with updated worktrees (will fetch branch statuses again)
	return newWorktreeTable(sortedWorktrees, m.trackedBranches, m.currentWorktree, m.svc)
}

// updateTableFromAsyncCells refreshes all table rows with current async cell values
// This reads from asyncStatuses cells to show spinners or loaded status values
func (m *worktreeTableModel) updateTableFromAsyncCells() {
	rows := []table.Row{}
	for i, wt := range m.worktrees {
		kind := "ad hoc"
		if m.trackedBranches[wt.Branch] {
			kind = "tracked"
		}

		// Add * indicator if this is the current worktree
		name := wt.Name
		if m.currentWorktree != nil && wt.Name == m.currentWorktree.Name {
			name = "* " + name
		}

		// Get git status: spinner or loaded value
		gitStatus := "—"
		if asyncCell, ok := m.asyncStatuses[i]; ok {
			gitStatus = asyncCell.View()
		}

		// Append operation result if present
		if opState, ok := m.operationStates[i]; ok && opState.result != "" {
			gitStatus = gitStatus + " [" + opState.result + "]"
		}

		rows = append(rows, table.Row{
			name,
			wt.Branch,
			kind,
			gitStatus,
		})
	}
	m.table.SetRows(rows)
}

// refreshWorktreeStatus updates the git status for a specific worktree (by index)
// This is more performant than refreshTable() when only one worktree changed
func (m worktreeTableModel) refreshWorktreeStatus(index int) worktreeTableModel {
	if index < 0 || index >= len(m.worktrees) {
		return m
	}

	wt := m.worktrees[index]

	// Fetch only this worktree's remote tracking branch
	cmd := exec.Command("git", "-C", wt.Path, "fetch", "origin", wt.Branch, "--quiet")
	_ = cmd.Run() // Ignore errors, continue with stale info if fetch fails

	// Get updated branch status for just this worktree
	status, err := m.svc.Git.GetBranchStatus(wt.Path)
	if err == nil && status != nil {
		m.branchStatuses[wt.Name] = status
	}

	// Regenerate the git status string
	gitStatus := "—"
	if status != nil {
		if status.NoRemote {
			gitStatus = "?"
		} else if status.UpToDate {
			gitStatus = "✓"
		} else if status.Ahead > 0 && status.Behind > 0 {
			gitStatus = fmt.Sprintf("↕ %d↑%d↓", status.Ahead, status.Behind)
		} else if status.Ahead > 0 {
			gitStatus = fmt.Sprintf("↑ %d", status.Ahead)
		} else if status.Behind > 0 {
			gitStatus = fmt.Sprintf("↓ %d", status.Behind)
		}
	}

	// Update just this row in the table
	rows := m.table.Rows()
	if index < len(rows) {
		// Keep name, branch, kind columns the same, update only git status
		rows[index][3] = gitStatus
		m.table.SetRows(rows)
	}

	return m
}

func (m worktreeTableModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case async.CellLoadedMsg:
		// Check which operation cell loaded and store result
		for rowIdx, cell := range m.asyncOperations {
			if cell.IsLoaded() && m.operationStates[rowIdx].result == "" {
				// This operation cell just finished - store result
				value := cell.View()
				opState := m.operationStates[rowIdx]
				opState.result = value
				opState.clearAt = time.Now().Add(2 * time.Second)
				m.operationStates[rowIdx] = opState
				
				// Handle delete: remove worktree and reindex all maps
				if opState.operation == "delete" && rowIdx < len(m.worktrees) {
					// Remove deleted worktree from slice
					m.worktrees = append(m.worktrees[:rowIdx], m.worktrees[rowIdx+1:]...)
					
					// Clear operation state and cell for deleted row (no 2-second display)
					delete(m.operationStates, rowIdx)
					delete(m.asyncOperations, rowIdx)
					
					// Reindex all maps for rows > rowIdx
					for i := rowIdx + 1; i < len(m.worktrees)+1; i++ {
						if state, ok := m.operationStates[i]; ok {
							m.operationStates[i-1] = state
							delete(m.operationStates, i)
						}
						if cell, ok := m.asyncOperations[i]; ok {
							m.asyncOperations[i-1] = cell
							delete(m.asyncOperations, i)
						}
						if status, ok := m.asyncStatuses[i]; ok {
							m.asyncStatuses[i-1] = status
							delete(m.asyncStatuses, i)
						}
					}
					
					// Adjust cursor: move up by 1 if we deleted the last row, stay otherwise
					newCursor := rowIdx
					if rowIdx >= len(m.worktrees) && len(m.worktrees) > 0 {
						newCursor = len(m.worktrees) - 1
					}
					m.table.SetCursor(newCursor)
					
					// Update table display
					m.updateTableFromAsyncCells()
					return m, nil
				}
				
				// Schedule clear operation after 2 seconds for non-delete operations
				return m, clearOperationCmd(rowIdx, 2*time.Second)
			}
		}
		// Update table display
		m.updateTableFromAsyncCells()
		return m, nil

	case clearOperationMsg:
		// Clear the operation result for this row
		if opState, ok := m.operationStates[msg.rowIdx]; ok {
			opState.result = ""
			opState.clearAt = time.Time{}
			m.operationStates[msg.rowIdx] = opState
			m.updateTableFromAsyncCells()
		}
		return m, nil

	case tickMsg:
		// Tick all async cells to advance spinner animation
		for _, cell := range m.asyncStatuses {
			cell.Tick()
		}
		for _, cell := range m.asyncOperations {
			cell.Tick()
		}
		// Refresh display to show new spinner frame
		m.updateTableFromAsyncCells()
		// Continue tick loop
		return m, m.tickCmd()

	case tea.KeyMsg:
		// Handle confirmation state
		if m.confirmingDelete {
			switch msg.String() {
			case "y", "Y":
				// Start async delete operation
				if m.deleteTarget < 0 || m.deleteTarget >= len(m.worktrees) {
					m.message = "Error: invalid delete target"
					m.confirmingDelete = false
					return m, nil
				}
				
				targetWorktree := m.worktrees[m.deleteTarget]
				targetName := targetWorktree.Name
				deleteIdx := m.deleteTarget

				// Create fetch function for delete operation
				fetchFn := func() (string, error) {
					_, err := m.svc.Git.RemoveWorktree(targetName, false, false)
					if err != nil {
						return fmt.Sprintf("✗ %v", err), err
					}
					return "✓ deleted", nil
				}

				// Create async cell for delete operation
				eval := async.New(fetchFn)
				cell := async.NewCell(eval)
				m.asyncOperations[deleteIdx] = cell
				
				// Record operation type
				opState := m.operationStates[deleteIdx]
				opState.operation = "delete"
				m.operationStates[deleteIdx] = opState

				// Exit modal and start operation
				m.confirmingDelete = false
				
				// Start loading and collect the command
				if loadCmd := cell.StartLoading(); loadCmd != nil {
					return m, loadCmd
				}
				return m, nil

			case "n", "N", "esc":
				// Cancel deletion
				m.confirmingDelete = false
				m.deleteTarget = -1
				m.message = ""
				return m, nil
			}
			return m, nil
		}

		// Normal mode key handling
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		case "d":
			// Delete is blocked on tracked branches
			cursor := m.table.Cursor()
			if cursor >= 0 && cursor < len(m.worktrees) {
				targetWorktree := m.worktrees[cursor]
				// Check if this is a tracked branch (blocked)
				if m.trackedBranches[targetWorktree.Branch] {
					// Delete blocked on tracked branches
					return m, nil
				}
				// Enter delete confirmation modal
				m.deleteTarget = cursor
				m.confirmingDelete = true
			}
			return m, nil
		case "l":
			// Pull selected worktree using async operation
			cursor := m.table.Cursor()
			if cursor >= 0 && cursor < len(m.worktrees) {
				targetWorktree := m.worktrees[cursor]
				targetPath := targetWorktree.Path

				// Create fetch function for the pull operation
				fetchFn := func() (string, error) {
					err := m.svc.Git.PullWorktree(targetPath, false)
					if err != nil {
						return fmt.Sprintf("✗ %v", err), err
					}
					return "✓ pulled", nil
				}

				// Create async cell for pull operation
				eval := async.New(fetchFn)
				cell := async.NewCell(eval)
				m.asyncOperations[cursor] = cell
				
				// Record operation type
				opState := m.operationStates[cursor]
				opState.operation = "pull"
				m.operationStates[cursor] = opState

				// Start loading and collect the command
				if loadCmd := cell.StartLoading(); loadCmd != nil {
					return m, loadCmd
				}
			}
			return m, nil
		case "p":
			// Push selected worktree using async operation
			cursor := m.table.Cursor()
			if cursor >= 0 && cursor < len(m.worktrees) {
				targetWorktree := m.worktrees[cursor]

				// Check if this is a tracked worktree (blocked)
				if m.trackedBranches[targetWorktree.Branch] {
					// Push blocked on tracked branches
					return m, nil
				}

				targetPath := targetWorktree.Path

				// Create fetch function for the push operation
				fetchFn := func() (string, error) {
					err := m.svc.Git.PushWorktree(targetPath, false)
					if err != nil {
						return fmt.Sprintf("✗ %v", err), err
					}
					return "✓ pushed", nil
				}

				// Create async cell for push operation
				eval := async.New(fetchFn)
				cell := async.NewCell(eval)
				m.asyncOperations[cursor] = cell
				
				// Record operation type
				opState := m.operationStates[cursor]
				opState.operation = "push"
				m.operationStates[cursor] = opState

				// Start loading and collect the command
				if loadCmd := cell.StartLoading(); loadCmd != nil {
					return m, loadCmd
				}
			}
			return m, nil
		case " ", "enter":
			// Store selected worktree path for output after TUI exits
			cursor := m.table.Cursor()
			if cursor >= 0 && cursor < len(m.worktrees) {
				targetWorktree := m.worktrees[cursor]
				// Store just the path (not "cd <path>")
				m.switchOutput = targetWorktree.Path
				return m, tea.Quit
			}
			return m, nil
		}
	}

	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m worktreeTableModel) View() string {
	var output string

	// Show table
	output = baseStyle.Render(m.table.View())

	// Show confirmation prompt if in delete mode
	if m.confirmingDelete && m.deleteTarget >= 0 && m.deleteTarget < len(m.worktrees) {
		confirmStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("208")).
			Bold(true)
		targetName := m.worktrees[m.deleteTarget].Name
		confirmMsg := fmt.Sprintf("\n\nDelete worktree '%s'? (y/n): ", targetName)
		output += confirmStyle.Render(confirmMsg)
	} else if !m.confirmingDelete {
		// Show help text (conditionally show push and delete options)
		helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))

		// Check if currently selected worktree is tracked
		cursor := m.table.Cursor()
		showPush := true
		showDelete := true
		if cursor >= 0 && cursor < len(m.worktrees) {
			selectedWorktree := m.worktrees[cursor]
			if m.trackedBranches[selectedWorktree.Branch] {
				showPush = false
				showDelete = false
			}
		}

		help := "\n↑/↓: navigate • space/enter: switch • l: pull"
		if showPush {
			help += " • p: push"
		}
		if showDelete {
			help += " • d: delete"
		}
		help += " • q/esc: quit\n"

		// Show message if any
		if m.message != "" {
			messageStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("120"))
			output += messageStyle.Render("\n" + m.message)
		}

		output += helpStyle.Render(help)
	}

	return output
}

func runWorktreeTable(worktrees []git.Worktree, trackedBranches map[string]bool, currentWorktree *git.Worktree, svc *Service) error {
	// Open /dev/tty for TUI rendering
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return fmt.Errorf("failed to open /dev/tty: %w (TUI requires an interactive terminal)", err)
	}
	defer func() {
		_ = tty.Close()
	}()

	// Explicitly detect and set color profile for the tty output
	// This ensures lipgloss renders with colors even though we're using a custom file handle
	// IMPORTANT: Must be set BEFORE creating the table model so styles are applied correctly
	renderer := lipgloss.NewRenderer(tty,
		termenv.WithColorCache(true),
		termenv.WithTTY(true),
		termenv.WithProfile(termenv.TrueColor),
	)
	lipgloss.SetDefaultRenderer(renderer)

	// Create table model AFTER setting the renderer
	m := newWorktreeTable(worktrees, trackedBranches, currentWorktree, svc)

	// TUI renders to /dev/tty, leaving stdout clean
	// Use WithInput/WithOutput to explicitly direct I/O to /dev/tty
	p := tea.NewProgram(m,
		tea.WithInput(tty),
		tea.WithOutput(tty),
		tea.WithAltScreen(),
	)
	finalModel, err := p.Run()
	if err != nil {
		return fmt.Errorf("error running table: %w", err)
	}

	// Output path to stdout if user selected a worktree (universal pattern)
	if model, ok := finalModel.(worktreeTableModel); ok {
		if model.switchOutput != "" {
			// Always output path to stdout (machine-readable)
			fmt.Println(model.switchOutput)

			// Always output message to stderr (human-readable)
			fmt.Fprintf(os.Stderr, "✓ Selected worktree: %s\n", filepath.Base(model.switchOutput))
		}
	}

	return nil
}
