// Package table provides a reusable, generic table component for the TUI.
// It handles rendering, selection, scrolling, and column configuration.
package table

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Column defines a table column with title and width configuration.
type Column struct {
	Title string // Column header text
	Width int    // Column width in characters
	Grow  bool   // Whether column should grow to fill available space
}

// Row represents a single table row as a slice of cell values.
type Row []string

// Model is a generic table component that displays rows and columns.
// It handles selection, scrolling, and rendering.
type Model struct {
	// Configuration
	Columns []Column
	Rows    []Row

	// Display state
	SelectedRow int // Currently selected row index
	Offset      int // Number of rows scrolled off the top
	Height      int // Number of visible rows (not including header)
	Width       int // Total available width

	// Styles
	headerStyle   lipgloss.Style
	selectedStyle lipgloss.Style
	normalStyle   lipgloss.Style
}

// New creates a new table model with the given columns.
func New(columns []Column) Model {
	return Model{
		Columns:     columns,
		Rows:        []Row{},
		SelectedRow: 0,
		Offset:      0,
		Height:      25,
		Width:       80,
		headerStyle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("255")),
		selectedStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("229")).
			Background(lipgloss.Color("57")),
		normalStyle: lipgloss.NewStyle(),
	}
}

// SetColumns updates the table columns.
func (m *Model) SetColumns(columns []Column) {
	m.Columns = columns
	// Reset if there are more columns than before
	if m.SelectedRow >= len(columns) {
		m.SelectedRow = 0
	}
}

// SetRows updates the table rows.
// Resets selection and offset to the top.
func (m *Model) SetRows(rows []Row) {
	m.Rows = rows
	m.SelectedRow = 0
	m.Offset = 0
	m.ensureRowVisible()
}

// SetDimensions updates the available display area.
func (m *Model) SetDimensions(width, height int) {
	m.Width = width
	m.Height = height
	m.ensureRowVisible()
}

// NumRows returns the total number of rows in the table.
func (m Model) NumRows() int {
	return len(m.Rows)
}

// CurrRow returns the index of the currently selected row.
func (m Model) CurrRow() int {
	return m.SelectedRow
}

// SelectedRowData returns the data of the currently selected row, or nil if empty.
func (m Model) SelectedRowData() Row {
	if m.SelectedRow >= 0 && m.SelectedRow < len(m.Rows) {
		return m.Rows[m.SelectedRow]
	}
	return nil
}

// NextRow moves selection down and adjusts scrolling if needed.
func (m *Model) NextRow() {
	if m.SelectedRow < len(m.Rows)-1 {
		m.SelectedRow++
		m.ensureRowVisible()
	}
}

// PrevRow moves selection up and adjusts scrolling if needed.
func (m *Model) PrevRow() {
	if m.SelectedRow > 0 {
		m.SelectedRow--
		m.ensureRowVisible()
	}
}

// PageDown moves selection down by Height rows.
func (m *Model) PageDown() {
	target := m.SelectedRow + m.Height
	if target >= len(m.Rows) {
		target = len(m.Rows) - 1
	}
	m.SelectedRow = target
	m.ensureRowVisible()
}

// PageUp moves selection up by Height rows.
func (m *Model) PageUp() {
	target := m.SelectedRow - m.Height
	if target < 0 {
		target = 0
	}
	m.SelectedRow = target
	m.ensureRowVisible()
}

// Home moves selection to the first row.
func (m *Model) Home() {
	m.SelectedRow = 0
	m.Offset = 0
}

// End moves selection to the last row.
func (m *Model) End() {
	if len(m.Rows) > 0 {
		m.SelectedRow = len(m.Rows) - 1
		m.ensureRowVisible()
	}
}

// SetStyles customizes the table appearance.
func (m *Model) SetStyles(headerStyle, selectedStyle, normalStyle lipgloss.Style) {
	m.headerStyle = headerStyle
	m.selectedStyle = selectedStyle
	m.normalStyle = normalStyle
}

// Update handles key messages for navigation.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			m.PrevRow()
		case "down", "j":
			m.NextRow()
		case "home":
			m.Home()
		case "end":
			m.End()
		case "pgup":
			m.PageUp()
		case "pgdn":
			m.PageDown()
		}
	}
	return m, nil
}

// View renders the table as a string.
func (m Model) View() string {
	if len(m.Columns) == 0 {
		return "No columns configured"
	}

	if len(m.Rows) == 0 {
		return m.renderHeader()
	}

	// Render header
	header := m.renderHeader()

	// Calculate which rows are visible
	visibleStart := m.Offset
	visibleEnd := m.Offset + m.Height
	if visibleEnd > len(m.Rows) {
		visibleEnd = len(m.Rows)
	}

	// Render visible rows
	rowLines := make([]string, 0, visibleEnd-visibleStart)
	for i := visibleStart; i < visibleEnd; i++ {
		row := m.Rows[i]
		isSelected := i == m.SelectedRow

		// Format row cells
		cells := make([]string, len(m.Columns))
		for j, col := range m.Columns {
			cell := ""
			if j < len(row) {
				cell = row[j]
			}
			cells[j] = m.formatCell(cell, col.Width, isSelected)
		}

		// Join cells with spacing and apply style
		rowStr := strings.Join(cells, " ")
		if isSelected {
			rowStr = m.selectedStyle.Render(rowStr)
		} else {
			rowStr = m.normalStyle.Render(rowStr)
		}

		rowLines = append(rowLines, rowStr)
	}

	// Combine header and rows
	lines := []string{header}
	lines = append(lines, rowLines...)

	return strings.Join(lines, "\n")
}

// renderHeader renders the table header row.
func (m Model) renderHeader() string {
	cells := make([]string, len(m.Columns))
	for i, col := range m.Columns {
		cells[i] = m.formatCell(col.Title, col.Width, false)
	}
	headerStr := strings.Join(cells, " ")
	return m.headerStyle.Render(headerStr)
}

// formatCell formats a cell to fit the column width.
func (m Model) formatCell(content string, width int, isSelected bool) string {
	if width <= 0 {
		return content
	}

	// Truncate if too long
	if len(content) > width {
		if width > 3 {
			content = content[:width-3] + "..."
		} else {
			content = content[:width]
		}
	}

	// Pad to width
	return fmt.Sprintf("%-*s", width, content)
}

// ensureRowVisible adjusts the offset so the selected row is always visible.
func (m *Model) ensureRowVisible() {
	// If selected row is above the visible area, scroll up
	if m.SelectedRow < m.Offset {
		m.Offset = m.SelectedRow
	}

	// If selected row is below the visible area, scroll down
	visibleEnd := m.Offset + m.Height
	if m.SelectedRow >= visibleEnd {
		m.Offset = m.SelectedRow - m.Height + 1
	}

	// Ensure offset doesn't go negative or too far
	if m.Offset < 0 {
		m.Offset = 0
	}

	maxOffset := len(m.Rows) - m.Height
	if maxOffset < 0 {
		maxOffset = 0
	}
	if m.Offset > maxOffset {
		m.Offset = maxOffset
	}
}
