package section

import (
	"fmt"

	tuicontext "gbm/internal/tui/context"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// BaseModel is the base implementation for all section types.
// It provides common functionality for table navigation, search, and prompts.
// Specific section types (WorktreesSection, BranchesSection, etc.) embed this
// and add their own data and behavior.
//
// Based on gh-dash's section.BaseModel pattern.
type BaseModel struct {
	// Identity
	Id   int
	Type string

	// Configuration and context
	Ctx tuicontext.ProgramContext

	// UI Components
	Table       table.Model
	SearchBar   textinput.Model
	IsSearching bool

	// Pagination state
	startIdx int // Index of first row visible in viewport
	rowCount int // Total number of rows

	// Data
	AllRows []interface{} // All rows (for filtering)
	RowData []interface{} // Currently displayed rows (filtered)
}

// NewBaseModel creates a new BaseModel with the given configuration.
func NewBaseModel(id int, sectionType string, ctx tuicontext.ProgramContext) BaseModel {
	// Create table
	t := table.New()
	t.SetStyles(table.DefaultStyles())

	// Create search
	s := textinput.New()
	s.Placeholder = "Type to filter..."

	return BaseModel{
		Id:          id,
		Type:        sectionType,
		Ctx:         ctx,
		Table:       t,
		SearchBar:   s,
		IsSearching: false,
		startIdx:    0,
		rowCount:    0,
		AllRows:     []interface{}{},
		RowData:     []interface{}{},
	}
}

// GetId returns the section's unique ID.
func (m *BaseModel) GetId() int {
	return m.Id
}

// GetType returns the section's type string (e.g., "worktrees", "branches").
func (m *BaseModel) GetType() string {
	return m.Type
}

// NumRows returns the number of rows in the current view.
func (m *BaseModel) NumRows() int {
	return len(m.Table.Rows())
}

// CurrRow returns the index of the currently selected row.
func (m *BaseModel) CurrRow() int {
	return m.Table.Cursor()
}

// NextRow moves selection to the next row.
func (m *BaseModel) NextRow() {
	if m.CurrRow() < m.NumRows()-1 {
		m.Table.SetCursor(m.CurrRow() + 1)
	}
}

// PrevRow moves selection to the previous row.
func (m *BaseModel) PrevRow() {
	if m.CurrRow() > 0 {
		m.Table.SetCursor(m.CurrRow() - 1)
	}
}

// SelectRow moves selection to a specific row index.
func (m *BaseModel) SelectRow(index int) {
	if index >= 0 && index < m.NumRows() {
		m.Table.SetCursor(index)
	}
}

// CurrRowData returns the data object for the currently selected row.
// Returns nil if no rows are available.
func (m *BaseModel) CurrRowData() interface{} {
	curr := m.CurrRow()
	if curr < 0 || curr >= len(m.RowData) {
		return nil
	}
	return m.RowData[curr]
}

// SetIsSearching activates or deactivates search mode.
func (m *BaseModel) SetIsSearching(active bool) {
	m.IsSearching = active
	if active {
		m.SearchBar.Focus()
	} else {
		m.SearchBar.Blur()
		m.SearchBar.SetValue("")
	}
}

// GetFilters returns the current search/filter value.
func (m *BaseModel) GetFilters() string {
	return m.SearchBar.Value()
}

// SetFilters sets the search/filter value and updates visible rows.
func (m *BaseModel) SetFilters(filter string) {
	m.SearchBar.SetValue(filter)
}

// UpdateProgramContext updates the context and propagates dimensions to components.
// This is called when the terminal is resized or context changes.
func (m *BaseModel) UpdateProgramContext(ctx *tuicontext.ProgramContext) {
	m.Ctx = *ctx
	// Update table dimensions
	m.Table.SetWidth(ctx.MainContentWidth)
	m.Table.SetHeight(ctx.MainContentHeight - 2) // Reserve space for footer and search
}

// MakeSectionCmd wraps a component command to route it back through the root model.
// This allows section-specific messages to be properly routed to the parent model.
//
// Example usage in a section's Update method:
//
//	return m.MakeSectionCmd(cmd)
func (m *BaseModel) MakeSectionCmd(cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}

	// This wraps a command so its result gets routed through SectionMsg
	// The root model will then route it back to the appropriate section
	return func() tea.Msg {
		innerMsg := cmd()
		return SectionMsg{
			SectionId: m.Id,
			Msg:       innerMsg,
		}
	}
}

// SectionMsg wraps messages from a specific section for routing to the root model.
// The root model uses this to route messages to the correct section.
type SectionMsg struct {
	SectionId int     // ID of the section that produced this message
	Msg       tea.Msg // The actual message from the section
}

// UpdateHandler is a function signature for handling Update calls.
// Implementations update their state and return a command to execute.
type UpdateHandler func(msg tea.Msg) tea.Cmd

// ViewHandler is a function signature for rendering the section.
// Implementations return the rendered string for display.
type ViewHandler func() string

// TableRowConverter is a function that converts a data item to a table row.
// Used when displaying data in the table component.
type TableRowConverter func(data interface{}) table.Row

// ApplyTableRows updates the table with new rows, maintaining selection state.
// This is a helper for section implementations to update their table display.
func (m *BaseModel) ApplyTableRows(rows []table.Row) {
	m.Table.SetRows(rows)
	// Ensure cursor is still valid after row update
	if m.Table.Cursor() >= len(rows) && len(rows) > 0 {
		m.Table.SetCursor(len(rows) - 1)
	}
}

// ScrollUp scrolls the view up while maintaining selection.
func (m *BaseModel) ScrollUp() {
	if m.startIdx > 0 {
		m.startIdx--
		m.Table.SetCursor(m.startIdx)
	}
}

// ScrollDown scrolls the view down while maintaining selection.
func (m *BaseModel) ScrollDown() {
	maxStartIdx := m.rowCount - m.Ctx.MainContentHeight + 2
	if maxStartIdx < 0 {
		maxStartIdx = 0
	}
	if m.startIdx < maxStartIdx {
		m.startIdx++
		m.Table.SetCursor(m.startIdx)
	}
}

// BaseUpdate handles common message types that apply to all sections.
// Section implementations should call this to handle standard messages like search.
// Returns true if the message was handled, false if it needs section-specific handling.
func (m *BaseModel) BaseUpdate(msg tea.Msg) (handled bool, cmd tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "/":
			m.SetIsSearching(true)
			return true, nil
		case "esc":
			if m.IsSearching {
				m.SetIsSearching(false)
				return true, nil
			}
		}

	}

	// Handle search input if in search mode
	if m.IsSearching {
		updatedSearch, cmd := m.SearchBar.Update(msg)
		m.SearchBar = updatedSearch
		return true, cmd
	}

	return false, nil
}

// RenderHeader returns a formatted header string for the section.
// Override this in section implementations for custom headers.
func (m *BaseModel) RenderHeader() string {
	if m.IsSearching {
		return fmt.Sprintf("🔍 %s", m.SearchBar.View())
	}
	return fmt.Sprintf("📋 %s (%d rows)", m.Type, m.NumRows())
}

// RenderFooter returns a formatted footer string with navigation hints.
// Override this in section implementations for custom footers.
func (m *BaseModel) RenderFooter() string {
	hints := []string{
		"↑↓ navigate",
		"/ search",
		"esc quit",
	}

	if m.NumRows() > 0 {
		hints = append([]string{fmt.Sprintf("%d/%d", m.CurrRow()+1, m.NumRows())}, hints...)
	}

	return fmt.Sprintf("  %s", fmt.Sprint(hints))
}
