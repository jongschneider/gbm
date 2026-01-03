package pr

import (
	"fmt"
	"sync"

	"gbm/internal/tui/components/section"
	tuicontext "gbm/internal/tui/context"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// PullRequest represents a single PR row with its display data.
// This struct contains cached display values to avoid recalculating
// during rendering.
type PullRequest struct {
	// Core PR data
	Number     int    // PR number
	Title      string // PR title
	Author     string // PR author
	State      string // "open", "draft", "merged", "closed"
	HeadBranch string // Source branch
	BaseBranch string // Target branch

	// Display state
	IsDraft      bool   // True if draft PR
	Labels       string // Comma-separated labels
	ChecksStatus string // "passing", "failing", "pending", "skipped"
}

// Model is the pull requests section component.
// It displays a table of PRs and handles interactions like open, review, merge, etc.
//
// Embeds section.BaseModel to get common functionality:
// - Table navigation (↑/↓)
// - Search (/)
// - Common update/view patterns
type Model struct {
	section.BaseModel

	// State
	PullRequests []PullRequest        // All PRs (unfiltered)
	FilteredRows [][]string           // Currently displayed rows (filtered)
	SelectedPR   *PullRequest         // Currently selected PR
	PRByNumber   map[int]*PullRequest // Cache for quick lookup

	// UI state
	Message string // Status message to display

	// Cache refresh tracking
	isRefreshing bool       // True while loading PRs
	refreshMutex sync.Mutex // Protects concurrent refresh operations
}

// New creates a new pull requests section component.
// It initializes the table with columns for PR display.
func New(id int, ctx *tuicontext.ProgramContext) Model {
	baseModel := section.NewBaseModel(id, "pull-requests", *ctx)

	// Set up table columns
	baseModel.Table.SetColumns([]table.Column{
		{Title: "#", Width: 6},
		{Title: "Title", Width: 45},
		{Title: "Author", Width: 15},
		{Title: "Status", Width: 10},
	})

	return Model{
		BaseModel:    baseModel,
		PullRequests: []PullRequest{},
		FilteredRows: [][]string{},
		PRByNumber:   make(map[int]*PullRequest),
		SelectedPR:   nil,
		Message:      "",
		isRefreshing: false,
	}
}

// Title returns the section title.
func (m *Model) Title() string {
	return m.GetType()
}

// RefreshPRsMsg is sent when the PR list should be refreshed.
// This is typically sent by async tasks or on user request.
type RefreshPRsMsg struct{}

// PRSelectedMsg is sent when a user selects a PR.
type PRSelectedMsg struct {
	PRNumber int
}

// Update handles messages for the PR section.
// It processes both section-specific messages and delegates common ones to the base model.
func (m *Model) Update(msg tea.Msg) tea.Cmd {
	// Handle section-specific messages
	switch msg := msg.(type) {
	case RefreshPRsMsg:
		return m.handleRefresh()

	case PRSelectedMsg:
		return m.handleSelectPR(msg.PRNumber)

	case tea.KeyMsg:
		return m.handleKeyPress(msg)
	}

	// Delegate common handling to base model (search, etc.)
	handled, cmd := m.BaseUpdate(msg)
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

// handleKeyPress handles key bindings specific to the PR section.
func (m *Model) handleKeyPress(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "o":
		// Open selected PR in browser (TODO: implement)
		if m.SelectedPR != nil {
			m.Message = fmt.Sprintf("Would open PR #%d", m.SelectedPR.Number)
			return nil
		}

	case "c":
		// Checkout PR branch (TODO: implement with git)
		if m.SelectedPR != nil {
			m.Message = fmt.Sprintf("Would checkout branch '%s' from PR #%d", m.SelectedPR.HeadBranch, m.SelectedPR.Number)
			return nil
		}

	case "r":
		// Request review (TODO: implement)
		if m.SelectedPR != nil {
			m.Message = fmt.Sprintf("Would request review for PR #%d", m.SelectedPR.Number)
			return nil
		}

	case "m":
		// Merge PR (TODO: implement)
		if m.SelectedPR != nil {
			m.Message = fmt.Sprintf("Would merge PR #%d", m.SelectedPR.Number)
			return nil
		}

	case "enter", " ":
		// View PR details
		if m.SelectedPR != nil {
			m.Message = fmt.Sprintf("Viewing PR #%d: %s", m.SelectedPR.Number, m.SelectedPR.Title)
			return nil
		}
	}

	return nil
}

// handleRefresh reloads the PR list.
// This is called when user requests refresh.
func (m *Model) handleRefresh() tea.Cmd {
	// Return an async task to load PRs
	return func() tea.Msg {
		m.refreshMutex.Lock()
		defer m.refreshMutex.Unlock()

		// Only refresh if not already refreshing
		if m.isRefreshing {
			return RefreshPRsMsg{}
		}
		m.isRefreshing = true

		// Mock data for now - in real implementation, would call GitHub API
		mockPRs := []PullRequest{
			{
				Number:       1,
				Title:        "Add TUI refactor documentation",
				Author:       "alice",
				State:        "open",
				HeadBranch:   "docs/tui-refactor",
				BaseBranch:   "main",
				IsDraft:      false,
				Labels:       "docs, enhancement",
				ChecksStatus: "passing",
			},
			{
				Number:       2,
				Title:        "Fix table scrolling edge case",
				Author:       "bob",
				State:        "open",
				HeadBranch:   "fix/table-scroll",
				BaseBranch:   "main",
				IsDraft:      true,
				Labels:       "bug",
				ChecksStatus: "pending",
			},
			{
				Number:       3,
				Title:        "Add footer component",
				Author:       "charlie",
				State:        "merged",
				HeadBranch:   "feat/footer",
				BaseBranch:   "main",
				IsDraft:      false,
				Labels:       "feature",
				ChecksStatus: "passing",
			},
		}

		m.updatePRs(mockPRs)
		m.isRefreshing = false

		return nil
	}
}

// handleSelectPR is called when a PR is selected.
func (m *Model) handleSelectPR(prNumber int) tea.Cmd {
	if pr, exists := m.PRByNumber[prNumber]; exists {
		m.SelectedPR = pr
		m.Message = fmt.Sprintf("Selected PR #%d", prNumber)
	}
	return nil
}

// updatePRs updates the internal PR list and rebuilds the table display.
// This handles PR categorization and display formatting.
func (m *Model) updatePRs(prs []PullRequest) {
	// Categorize: open drafts first, then open, then merged, then closed
	var openDraftPRs []PullRequest
	var openPRs []PullRequest
	var mergedPRs []PullRequest
	var closedPRs []PullRequest

	for _, pr := range prs {
		switch {
		case pr.State == "open" && pr.IsDraft:
			openDraftPRs = append(openDraftPRs, pr)
		case pr.State == "open":
			openPRs = append(openPRs, pr)
		case pr.State == "merged":
			mergedPRs = append(mergedPRs, pr)
		case pr.State == "closed":
			closedPRs = append(closedPRs, pr)
		}
	}

	// Combine in priority order
	m.PullRequests = []PullRequest{}
	m.PullRequests = append(m.PullRequests, openDraftPRs...)
	m.PullRequests = append(m.PullRequests, openPRs...)
	m.PullRequests = append(m.PullRequests, mergedPRs...)
	m.PullRequests = append(m.PullRequests, closedPRs...)

	// Rebuild lookup map
	m.PRByNumber = make(map[int]*PullRequest)
	for i := range m.PullRequests {
		m.PRByNumber[m.PullRequests[i].Number] = &m.PullRequests[i]
	}

	// Update table with new rows
	m.updateTable()

	if m.Message == "" || m.isRefreshing {
		m.Message = ""
	}
}

// updateTable rebuilds the table rows from the current PR list.
func (m *Model) updateTable() {
	m.FilteredRows = [][]string{}
	var rows []table.Row

	for _, pr := range m.PullRequests {
		// Format title with draft indicator
		title := pr.Title
		if pr.IsDraft {
			title = "[DRAFT] " + title
		}

		// Truncate title if too long
		if len(title) > 45 {
			title = title[:42] + "..."
		}

		row := []string{
			fmt.Sprintf("#%d", pr.Number),
			title,
			pr.Author,
			formatPRStatus(pr),
		}
		m.FilteredRows = append(m.FilteredRows, row)
		rows = append(rows, table.Row(row))
	}

	m.Table.SetRows(rows)

	// Reset cursor if out of bounds
	if m.CurrRow() >= len(rows) && len(rows) > 0 {
		m.SelectRow(len(rows) - 1)
	} else if len(rows) == 0 {
		m.SelectRow(0)
	}
}

// View renders the PR section.
// It displays the table, any status messages, and help text.
func (m *Model) View() string {
	// Header
	header := m.RenderHeader()

	// Table body
	tableView := m.Table.View()

	// Status/message area
	var statusView string
	if m.Message != "" {
		msgStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("120"))
		statusView = msgStyle.Render("\n" + m.Message)
	}

	// Help text
	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	help := "\n↑/↓: navigate • space/enter: view • o: open • c: checkout • r: review • m: merge • /: search • R: refresh • q: quit\n"
	statusView += helpStyle.Render(help)

	// Combine all parts
	return fmt.Sprintf("%s\n%s%s", header, tableView, statusView)
}

// formatPRStatus converts a PR state and check status into a display string.
func formatPRStatus(pr PullRequest) string {
	state := pr.State
	if pr.IsDraft {
		state = "draft"
	}

	// Add check status indicator
	checks := ""
	switch pr.ChecksStatus {
	case "passing":
		checks = "✓"
	case "failing":
		checks = "✗"
	case "pending":
		checks = "⟳"
	case "skipped":
		checks = "∅"
	}

	if checks != "" {
		return fmt.Sprintf("%s %s", state, checks)
	}
	return state
}
