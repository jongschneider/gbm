// Package tui provides the terminal user interface for gbm.
// This package contains the root TUI model and coordinates between
// section components, the task system, and user input.
package tui

import (
	"fmt"
	"os"

	"gbm/internal/git"
	"gbm/internal/tui/components/section"
	tuicontext "gbm/internal/tui/context"
	"gbm/internal/tui/keys"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// Styles for the TUI
var (
	baseStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	messageStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("120"))

	confirmStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("208")).
			Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196"))
)

// Model is the root TUI model for the worktree list view.
// It manages the table display, task spinner, and user interactions.
// It also coordinates between section components via message routing.
type Model struct {
	// Context
	ctx *tuicontext.ProgramContext

	// Display
	table           table.Model
	worktrees       []git.Worktree
	trackedBranches map[string]bool
	currentWorktree *git.Worktree
	branchStatuses  map[string]*git.BranchStatus

	// UI state
	confirmingDelete bool
	deleteTarget     string
	message          string
	switchOutput     string // Path to output after exit

	// Task management
	taskSpinner spinner.Model
	tasks       map[string]tuicontext.Task

	// Section management
	sections map[int]section.Section // Map of section ID to Section implementation

	// Keybindings
	universalKeys  keys.UniversalKeyMap
	navigationKeys keys.NavigationKeyMap
	worktreeKeys   keys.WorktreeKeyMap
}

// SwitchWorktreeMsg is sent when the user selects a worktree to switch to.
type SwitchWorktreeMsg struct {
	Path string
}

// New creates a new root TUI model for displaying worktrees.
func New(
	ctx *tuicontext.ProgramContext,
	worktrees []git.Worktree,
	trackedBranches map[string]bool,
	currentWorktree *git.Worktree,
	branchStatuses map[string]*git.BranchStatus,
) Model {
	columns := []table.Column{
		{Title: "Name", Width: 30},
		{Title: "Branch", Width: 50},
		{Title: "Kind", Width: 10},
		{Title: "Git Status", Width: 15},
	}

	rows := buildWorktreeRows(worktrees, trackedBranches, currentWorktree, branchStatuses)

	// Calculate height (show all rows, or 25 max)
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

	// Initialize spinner
	sp := spinner.New()
	sp.Spinner = spinner.Dot

	return Model{
		ctx:             ctx,
		table:           t,
		worktrees:       worktrees,
		trackedBranches: trackedBranches,
		currentWorktree: currentWorktree,
		branchStatuses:  branchStatuses,
		taskSpinner:     sp,
		tasks:           make(map[string]tuicontext.Task),
		sections:        make(map[int]section.Section),
		universalKeys:   keys.DefaultUniversalKeyMap(),
		navigationKeys:  keys.DefaultNavigationKeyMap(),
		worktreeKeys:    keys.DefaultWorktreeKeyMap(),
	}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return m.taskSpinner.Tick
}

// Update handles messages and updates the model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	// Handle section messages (route to registered sections)
	switch msg := msg.(type) {
	case section.SectionMsg:
		resultModel, cmd := (&m).HandleSectionMsg(msg)
		return *resultModel.(*Model), cmd
	}

	// Handle task messages
	switch msg := msg.(type) {
	case tuicontext.TaskStartMsg:
		m.tasks[msg.Task.Id] = msg.Task
		return m, m.taskSpinner.Tick

	case tuicontext.TaskFinishedMsg:
		delete(m.tasks, msg.Task.Id)
		if msg.Task.State == tuicontext.TaskError {
			m.ctx.Error = msg.Task.Error
		}
		return m, nil

	case spinner.TickMsg:
		m.taskSpinner, cmd = m.taskSpinner.Update(msg)
		return m, cmd

	case tea.WindowSizeMsg:
		m.ctx.ScreenWidth = msg.Width
		m.ctx.ScreenHeight = msg.Height
		m.ctx.MainContentWidth = msg.Width
		m.ctx.MainContentHeight = msg.Height - 3
		// Propagate resize to all sections
		for _, sec := range m.sections {
			sec.UpdateProgramContext(m.ctx)
		}
		return m, nil
	}

	// Handle key messages
	switch msg := msg.(type) {
	case tea.KeyMsg:
		keyStr := msg.String()

		// Handle confirmation state
		if m.confirmingDelete {
			return m.handleConfirmation(keyStr)
		}

		// Quit
		if keys.Matches(m.universalKeys.Quit, keyStr) || keys.Matches(m.universalKeys.ForceQuit, keyStr) {
			return m, tea.Quit
		}

		// Delete
		if keys.Matches(m.worktreeKeys.Delete, keyStr) {
			return m.handleDelete()
		}

		// Pull
		if keys.Matches(m.worktreeKeys.Pull, keyStr) {
			return m.handlePull()
		}

		// Push
		if keys.Matches(m.worktreeKeys.Push, keyStr) {
			return m.handlePush()
		}

		// Select/Switch
		if keys.Matches(m.worktreeKeys.Switch, keyStr) {
			return m.handleSwitch()
		}
	}

	// Default: let table handle navigation
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

// RegisterSection registers a section with the root model for message routing.
// Sections call this during initialization to enable routing of their messages.
// Example: m.RegisterSection(mySection)
func (m *Model) RegisterSection(s section.Section) {
	m.sections[s.GetId()] = s
}

// HandleSectionMsg routes a message from a specific section back to that section.
// This enables sections to update their state in response to their own messages.
// The root model is responsible for calling this when it receives a SectionMsg.
func (m *Model) HandleSectionMsg(msg section.SectionMsg) (tea.Model, tea.Cmd) {
	// Find the section by ID
	sec, ok := m.sections[msg.SectionId]
	if !ok {
		// Section not found, ignore message
		return m, nil
	}

	// Route the message to the section's Update method
	cmd := sec.Update(msg.Msg)

	// Update context for the section to reflect any dimension changes
	sec.UpdateProgramContext(m.ctx)

	return m, cmd
}

// handleConfirmation handles y/n responses in delete confirmation mode.
func (m Model) handleConfirmation(keyStr string) (tea.Model, tea.Cmd) {
	if keys.Matches(m.worktreeKeys.ConfirmYes, keyStr) {
		// Delete the worktree
		_, err := m.ctx.GitService.RemoveWorktree(m.deleteTarget, false, false)
		if err != nil {
			m.message = fmt.Sprintf("Error: %v", err)
			m.confirmingDelete = false
			return m, nil
		}

		deletedTarget := m.deleteTarget
		m = m.refreshTable()
		m.message = fmt.Sprintf("Deleted worktree '%s'", deletedTarget)
		m.confirmingDelete = false
		return m, nil
	}

	if keys.Matches(m.worktreeKeys.ConfirmNo, keyStr) {
		m.confirmingDelete = false
		m.message = ""
		return m, nil
	}

	return m, nil
}

// handleDelete initiates deletion of the selected worktree.
func (m Model) handleDelete() (tea.Model, tea.Cmd) {
	cursor := m.table.Cursor()
	if cursor >= 0 && cursor < len(m.worktrees) {
		m.deleteTarget = m.worktrees[cursor].Name
		m.confirmingDelete = true
	}
	return m, nil
}

// handlePull pulls the selected worktree.
func (m Model) handlePull() (tea.Model, tea.Cmd) {
	cursor := m.table.Cursor()
	if cursor < 0 || cursor >= len(m.worktrees) {
		return m, nil
	}

	targetWorktree := m.worktrees[cursor]
	m.message = fmt.Sprintf("Pulling worktree '%s'...", targetWorktree.Name)

	err := m.ctx.GitService.PullWorktree(targetWorktree.Path, false)
	if err != nil {
		m.message = fmt.Sprintf("Error pulling '%s': %v", targetWorktree.Name, err)
	} else {
		m = m.refreshWorktreeStatus(cursor)
		m.message = fmt.Sprintf("Successfully pulled '%s'", targetWorktree.Name)
	}

	return m, nil
}

// handlePush pushes the selected worktree.
func (m Model) handlePush() (tea.Model, tea.Cmd) {
	cursor := m.table.Cursor()
	if cursor < 0 || cursor >= len(m.worktrees) {
		return m, nil
	}

	targetWorktree := m.worktrees[cursor]

	// Check if this is a tracked worktree
	if m.trackedBranches[targetWorktree.Branch] {
		m.message = fmt.Sprintf("Cannot push tracked worktree '%s' - tracked worktrees should not be pushed", targetWorktree.Name)
		return m, nil
	}

	m.message = fmt.Sprintf("Pushing worktree '%s'...", targetWorktree.Name)

	err := m.ctx.GitService.PushWorktree(targetWorktree.Path, false)
	if err != nil {
		m.message = fmt.Sprintf("Error pushing '%s': %v", targetWorktree.Name, err)
	} else {
		m = m.refreshWorktreeStatus(cursor)
		m.message = fmt.Sprintf("Successfully pushed '%s'", targetWorktree.Name)
	}

	return m, nil
}

// handleSwitch switches to the selected worktree.
func (m Model) handleSwitch() (tea.Model, tea.Cmd) {
	cursor := m.table.Cursor()
	if cursor >= 0 && cursor < len(m.worktrees) {
		m.switchOutput = m.worktrees[cursor].Path
		return m, tea.Quit
	}
	return m, nil
}

// refreshTable re-fetches worktrees and rebuilds the table.
func (m Model) refreshTable() Model {
	worktrees, err := m.ctx.GitService.ListWorktrees(false)
	if err != nil {
		m.message = fmt.Sprintf("Error refreshing: %v", err)
		return m
	}

	// Filter and sort worktrees
	sortedWorktrees := sortWorktrees(worktrees, m.trackedBranches, m.currentWorktree)

	// Rebuild the table
	rows := buildWorktreeRows(sortedWorktrees, m.trackedBranches, m.currentWorktree, m.branchStatuses)
	m.table.SetRows(rows)
	m.worktrees = sortedWorktrees

	return m
}

// refreshWorktreeStatus updates the git status for a specific worktree.
func (m Model) refreshWorktreeStatus(index int) Model {
	if index < 0 || index >= len(m.worktrees) {
		return m
	}

	wt := m.worktrees[index]

	status, err := m.ctx.GitService.GetBranchStatus(wt.Path)
	if err == nil && status != nil {
		m.branchStatuses[wt.Name] = status
	}

	// Update just this row
	rows := m.table.Rows()
	if index < len(rows) {
		rows[index][3] = formatGitStatus(status)
		m.table.SetRows(rows)
	}

	return m
}

// View renders the TUI.
func (m Model) View() string {
	output := baseStyle.Render(m.table.View())

	// Show confirmation prompt if deleting
	if m.confirmingDelete {
		confirmMsg := fmt.Sprintf("\n\nDelete worktree '%s'? (y/n): ", m.deleteTarget)
		output += confirmStyle.Render(confirmMsg)
	} else {
		// Show help text
		cursor := m.table.Cursor()
		showPush := true
		if cursor >= 0 && cursor < len(m.worktrees) {
			if m.trackedBranches[m.worktrees[cursor].Branch] {
				showPush = false
			}
		}

		help := "\n↑/↓: navigate • space/enter: switch • l: pull"
		if showPush {
			help += " • p: push"
		}
		help += " • d: delete • q/esc: quit\n"

		if m.message != "" {
			output += messageStyle.Render("\n" + m.message)
		}

		output += helpStyle.Render(help)
	}

	// Show task spinner if active
	if len(m.tasks) > 0 {
		var task tuicontext.Task
		for _, t := range m.tasks {
			task = t
			break
		}
		output += fmt.Sprintf("\n%s %s", m.taskSpinner.View(), task.StartText)
	}

	// Show error if any
	if m.ctx.Error != nil {
		output += errorStyle.Render(fmt.Sprintf("\n\n❌ Error: %s", m.ctx.Error.Error()))
	}

	return output
}

// GetSwitchOutput returns the selected worktree path (if any).
func (m Model) GetSwitchOutput() string {
	return m.switchOutput
}

// Run runs the TUI and returns the selected worktree path (or empty string).
func Run(
	ctx *tuicontext.ProgramContext,
	worktrees []git.Worktree,
	trackedBranches map[string]bool,
	currentWorktree *git.Worktree,
	branchStatuses map[string]*git.BranchStatus,
) (string, error) {
	// Open /dev/tty for TUI rendering
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return "", fmt.Errorf("failed to open /dev/tty: %w (TUI requires an interactive terminal)", err)
	}
	defer func() {
		if closeErr := tty.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to close /dev/tty: %v\n", closeErr)
		}
	}()

	// Set up color rendering for the tty
	renderer := lipgloss.NewRenderer(tty,
		termenv.WithColorCache(true),
		termenv.WithTTY(true),
		termenv.WithProfile(termenv.TrueColor),
	)
	lipgloss.SetDefaultRenderer(renderer)

	// Create model AFTER setting the renderer
	m := New(ctx, worktrees, trackedBranches, currentWorktree, branchStatuses)

	// Run the TUI
	p := tea.NewProgram(m,
		tea.WithInput(tty),
		tea.WithOutput(tty),
		tea.WithAltScreen(),
	)

	finalModel, err := p.Run()
	if err != nil {
		return "", fmt.Errorf("error running TUI: %w", err)
	}

	if model, ok := finalModel.(Model); ok {
		return model.GetSwitchOutput(), nil
	}

	return "", nil
}

// Helper functions

func buildWorktreeRows(
	worktrees []git.Worktree,
	trackedBranches map[string]bool,
	currentWorktree *git.Worktree,
	branchStatuses map[string]*git.BranchStatus,
) []table.Row {
	rows := []table.Row{}

	for _, wt := range worktrees {
		kind := "ad hoc"
		if trackedBranches[wt.Branch] {
			kind = "tracked"
		}

		gitStatus := "—"
		if status, ok := branchStatuses[wt.Name]; ok && status != nil {
			gitStatus = formatGitStatus(status)
		}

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

	return rows
}

func sortWorktrees(
	worktrees []git.Worktree,
	trackedBranches map[string]bool,
	currentWorktree *git.Worktree,
) []git.Worktree {
	var sorted []git.Worktree
	var tracked []git.Worktree
	var adHoc []git.Worktree

	for _, wt := range worktrees {
		if wt.IsBare {
			continue
		}
		if currentWorktree != nil && wt.Name == currentWorktree.Name {
			sorted = append(sorted, wt)
			continue
		}
		if trackedBranches[wt.Branch] {
			tracked = append(tracked, wt)
		} else {
			adHoc = append(adHoc, wt)
		}
	}

	sorted = append(sorted, tracked...)
	sorted = append(sorted, adHoc...)
	return sorted
}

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
