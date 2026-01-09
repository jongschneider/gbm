// Package table provides a reusable table component for TUI applications.
package table

import (
	"gbm/pkg/tui"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Column defines the configuration for a table column.
type Column struct {
	Title    string // Column header text
	Width    int    // Base width in characters
	MinWidth int    // Minimum width (won't shrink below this)
	MaxWidth int    // Maximum width (won't grow beyond this, 0 = unlimited)
	Grow     bool   // Whether this column should grow to fill extra space
	Priority int    // Priority for hiding (lower = hide first when space is limited)
}

// Row represents a single row in the table.
type Row struct {
	Cells []string // Cell values for each column
	Data  any      // Arbitrary data associated with this row
}

// Model wraps the bubbles/table with theme support and additional features.
type Model struct {
	table   table.Model
	columns []Column
	rows    []Row
	theme   *tui.Theme
	focused bool
	width   int
	height  int
}

// New creates a new table Model with the given columns and theme.
func New(columns []Column, theme *tui.Theme) *Model {
	if theme == nil {
		theme = tui.DefaultTheme()
	}

	m := &Model{
		columns: columns,
		rows:    []Row{},
		theme:   theme,
		focused: true,
		width:   0,
		height:  10,
	}

	m.rebuildTable()
	return m
}

// rebuildTable reconstructs the underlying bubbles/table from current state.
func (m *Model) rebuildTable() {
	// Convert our columns to bubbles/table columns
	tableCols := make([]table.Column, len(m.columns))
	for i, col := range m.columns {
		width := col.Width
		if width == 0 {
			width = 10 // Default width
		}
		tableCols[i] = table.Column{
			Title: col.Title,
			Width: width,
		}
	}

	// Convert our rows to bubbles/table rows
	tableRows := make([]table.Row, len(m.rows))
	for i, row := range m.rows {
		tableRows[i] = row.Cells
	}

	// Calculate height
	height := m.height
	if height == 0 {
		height = min(len(m.rows)+1, 26) // +1 for header, max 26
	}

	// Create new table
	t := table.New(
		table.WithColumns(tableCols),
		table.WithRows(tableRows),
		table.WithFocused(m.focused),
		table.WithHeight(height),
	)

	// Apply styles
	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)

	if m.focused {
		s.Selected = s.Selected.
			Foreground(lipgloss.Color("229")).
			Background(lipgloss.Color("57")).
			Bold(false)
	} else {
		s.Selected = s.Selected.
			Foreground(lipgloss.Color("244")).
			Background(lipgloss.Color("238")).
			Bold(false)
	}

	t.SetStyles(s)
	m.table = t
}

// SetRows updates the table rows.
func (m *Model) SetRows(rows []Row) {
	m.rows = rows

	// Convert to bubbles/table rows
	tableRows := make([]table.Row, len(rows))
	for i, row := range rows {
		tableRows[i] = row.Cells
	}
	m.table.SetRows(tableRows)
}

// SelectedRow returns the currently selected row, or nil if no selection.
func (m *Model) SelectedRow() *Row {
	cursor := m.table.Cursor()
	if cursor < 0 || cursor >= len(m.rows) {
		return nil
	}
	return &m.rows[cursor]
}

// Cursor returns the current cursor position (0-indexed row index).
func (m *Model) Cursor() int {
	return m.table.Cursor()
}

// Init implements the Bubble Tea Model interface.
func (m *Model) Init() tea.Cmd {
	return nil
}

// Update implements the Bubble Tea Model interface.
func (m *Model) Update(msg tea.Msg) (*Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.SetWidth(msg.Width)
		m.SetHeight(msg.Height)
		return m, nil

	case tea.KeyMsg:
		// Handle vim-style navigation
		switch msg.String() {
		case "j":
			m.table.MoveDown(1)
			return m, nil
		case "k":
			m.table.MoveUp(1)
			return m, nil
		}
	}

	// Delegate to underlying table
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

// View implements the Bubble Tea Model interface.
func (m *Model) View() string {
	baseStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240"))

	return baseStyle.Render(m.table.View())
}

// Focus sets the table to focused state.
func (m *Model) Focus() tea.Cmd {
	m.focused = true
	m.table.Focus()
	m.rebuildTable() // Rebuild to apply focused styles
	return nil
}

// Blur sets the table to blurred state.
func (m *Model) Blur() tea.Cmd {
	m.focused = false
	m.table.Blur()
	m.rebuildTable() // Rebuild to apply blurred styles
	return nil
}

// SetWidth sets the table width for responsive layout.
func (m *Model) SetWidth(width int) {
	m.width = width
	m.computeColumnWidths()
}

// SetHeight sets the visible row count.
func (m *Model) SetHeight(height int) {
	m.height = height
	m.table.SetHeight(height)
}

// computeColumnWidths recalculates column widths based on available space.
func (m *Model) computeColumnWidths() {
	if m.width <= 0 || len(m.columns) == 0 {
		return
	}

	// Account for borders and separators (2 chars per side + 3 chars between columns)
	availableWidth := m.width - 4 - (len(m.columns)-1)*3

	// Start with base widths
	widths := make([]int, len(m.columns))
	totalBaseWidth := 0
	for i, col := range m.columns {
		width := col.Width
		if width == 0 {
			width = 10
		}
		widths[i] = width
		totalBaseWidth += width
	}

	// If we have extra space, distribute to Grow columns
	if availableWidth > totalBaseWidth {
		extraSpace := availableWidth - totalBaseWidth
		growCols := 0
		for _, col := range m.columns {
			if col.Grow {
				growCols++
			}
		}
		if growCols > 0 {
			perCol := extraSpace / growCols
			for i, col := range m.columns {
				if col.Grow {
					widths[i] += perCol
					// Respect MaxWidth
					if col.MaxWidth > 0 && widths[i] > col.MaxWidth {
						widths[i] = col.MaxWidth
					}
				}
			}
		}
	} else if availableWidth < totalBaseWidth {
		// Need to shrink - hide low priority columns first
		// Sort columns by priority (lower priority = hide first)
		for priority := 0; availableWidth < totalBaseWidth && priority <= 10; priority++ {
			for i, col := range m.columns {
				if col.Priority == priority && widths[i] > 0 {
					totalBaseWidth -= widths[i]
					widths[i] = 0
					if availableWidth >= totalBaseWidth {
						break
					}
				}
			}
		}
	}

	// Apply MinWidth constraints
	for i, col := range m.columns {
		if widths[i] > 0 && widths[i] < col.MinWidth {
			widths[i] = col.MinWidth
		}
	}

	// Update the underlying table columns
	tableCols := make([]table.Column, len(m.columns))
	for i, col := range m.columns {
		tableCols[i] = table.Column{
			Title: col.Title,
			Width: widths[i],
		}
	}
	m.table.SetColumns(tableCols)
}

// IsFocused returns whether the table is currently focused.
func (m *Model) IsFocused() bool {
	return m.focused
}

// RowCount returns the number of rows in the table.
func (m *Model) RowCount() int {
	return len(m.rows)
}
