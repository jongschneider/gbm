package table

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	cols := []Column{
		{Title: "Name", Width: 20},
		{Title: "Status", Width: 15},
	}

	m := New(cols)

	assert.Equal(t, cols, m.Columns, "columns should match")
	assert.Equal(t, 0, m.SelectedRow, "selected row should be 0")
	assert.Equal(t, 0, m.Offset, "offset should be 0")
	assert.Equal(t, 25, m.Height, "default height should be 25")
	assert.Equal(t, 80, m.Width, "default width should be 80")
	assert.Empty(t, m.Rows, "rows should be empty")
}

func TestSetRows(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 20}})

	rows := []Row{
		{"Row1"},
		{"Row2"},
		{"Row3"},
	}

	m.SetRows(rows)

	assert.Equal(t, rows, m.Rows, "rows should be set")
	assert.Equal(t, 0, m.SelectedRow, "selected row should reset to 0")
	assert.Equal(t, 0, m.Offset, "offset should reset to 0")
}

func TestNumRows(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 20}})
	m.SetRows([]Row{{"Row1"}, {"Row2"}, {"Row3"}})

	assert.Equal(t, 3, m.NumRows(), "should return correct row count")
}

func TestCurrRow(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 20}})
	m.SetRows([]Row{{"Row1"}, {"Row2"}, {"Row3"}})

	assert.Equal(t, 0, m.CurrRow(), "should return selected row")

	m.SelectedRow = 2
	assert.Equal(t, 2, m.CurrRow(), "should return updated row")
}

func TestSelectedRowData(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 20}})
	m.SetRows([]Row{
		{"Row1", "Data1"},
		{"Row2", "Data2"},
		{"Row3", "Data3"},
	})

	data := m.SelectedRowData()
	assert.Equal(t, Row{"Row1", "Data1"}, data, "should return selected row data")

	m.SelectedRow = 1
	data = m.SelectedRowData()
	assert.Equal(t, Row{"Row2", "Data2"}, data, "should return row data at index 1")

	// Out of bounds
	m.SelectedRow = 5
	data = m.SelectedRowData()
	assert.Nil(t, data, "should return nil for out-of-bounds selection")
}

func TestNextRow(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 20}})
	m.SetRows([]Row{{"Row1"}, {"Row2"}, {"Row3"}})

	m.NextRow()
	assert.Equal(t, 1, m.SelectedRow, "should move to next row")

	m.NextRow()
	assert.Equal(t, 2, m.SelectedRow, "should move to row 2")

	// Can't go past end
	m.NextRow()
	assert.Equal(t, 2, m.SelectedRow, "should not go past last row")
}

func TestPrevRow(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 20}})
	m.SetRows([]Row{{"Row1"}, {"Row2"}, {"Row3"}})

	m.SelectedRow = 2
	m.PrevRow()
	assert.Equal(t, 1, m.SelectedRow, "should move to previous row")

	m.PrevRow()
	assert.Equal(t, 0, m.SelectedRow, "should move to row 0")

	// Can't go before start
	m.PrevRow()
	assert.Equal(t, 0, m.SelectedRow, "should not go before first row")
}

func TestPageDown(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 20}})
	m.Height = 5 // Set a small page size for testing

	rows := make([]Row, 20)
	for i := 0; i < 20; i++ {
		rows[i] = Row{string(rune('A' + i))}
	}
	m.SetRows(rows)

	m.PageDown()
	assert.Equal(t, 5, m.SelectedRow, "should move down by page height")

	m.PageDown()
	assert.Equal(t, 10, m.SelectedRow, "should move down another page")

	// Move to end
	m.SelectedRow = 18
	m.PageDown()
	assert.Equal(t, 19, m.SelectedRow, "should stop at last row")
}

func TestPageUp(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 20}})
	m.Height = 5

	rows := make([]Row, 20)
	for i := 0; i < 20; i++ {
		rows[i] = Row{string(rune('A' + i))}
	}
	m.SetRows(rows)

	m.SelectedRow = 15
	m.PageUp()
	assert.Equal(t, 10, m.SelectedRow, "should move up by page height")

	m.PageUp()
	assert.Equal(t, 5, m.SelectedRow, "should move up another page")

	m.PageUp()
	assert.Equal(t, 0, m.SelectedRow, "should stop at first row")
}

func TestHome(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 20}})
	m.SetRows([]Row{{"Row1"}, {"Row2"}, {"Row3"}})

	m.SelectedRow = 2
	m.Offset = 5
	m.Home()

	assert.Equal(t, 0, m.SelectedRow, "should move to first row")
	assert.Equal(t, 0, m.Offset, "should reset offset to 0")
}

func TestEnd(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 20}})
	m.SetRows([]Row{{"Row1"}, {"Row2"}, {"Row3"}})

	m.End()

	assert.Equal(t, 2, m.SelectedRow, "should move to last row")
}

func TestEndEmptyTable(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 20}})

	// Should not panic on empty table
	m.End()
	assert.Equal(t, 0, m.SelectedRow, "should handle empty table")
}

func TestSetDimensions(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 20}})

	m.SetDimensions(100, 30)

	assert.Equal(t, 100, m.Width, "width should be updated")
	assert.Equal(t, 30, m.Height, "height should be updated")
}

func TestView(t *testing.T) {
	cols := []Column{
		{Title: "Name", Width: 10},
		{Title: "Status", Width: 10},
	}
	m := New(cols)
	m.SetRows([]Row{
		{"Item1", "Active"},
		{"Item2", "Inactive"},
	})

	view := m.View()

	// Check that view contains the header
	assert.Contains(t, view, "Name", "view should contain header")
	assert.Contains(t, view, "Status", "view should contain header")

	// Check that view contains data
	assert.Contains(t, view, "Item1", "view should contain row data")
	assert.Contains(t, view, "Item2", "view should contain row data")
}

func TestViewEmpty(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 20}})

	view := m.View()

	// Should show header only
	assert.Contains(t, view, "Name", "empty table should show header")
	assert.NotContains(t, view, "NotExist", "empty table should not show data")
}

func TestViewNoColumns(t *testing.T) {
	m := New([]Column{})

	view := m.View()

	assert.Contains(t, view, "No columns", "should warn about missing columns")
}

func TestFormatCell(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 10}})

	tests := []struct {
		name     string
		content  string
		width    int
		expected string
	}{
		{"exact fit", "hello", 5, "hello"},
		{"truncate", "hello world", 5, "he..."},
		{"pad short", "hi", 5, "hi   "},
		{"zero width", "hello", 0, "hello"},
		{"single char width", "hello", 1, "h"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := m.formatCell(tt.content, tt.width, false)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEnsureRowVisible(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 20}})
	m.Height = 5

	// Create 20 rows
	rows := make([]Row, 20)
	for i := 0; i < 20; i++ {
		rows[i] = Row{string(rune('A' + i))}
	}
	m.SetRows(rows)

	// Test: selected row above visible area
	m.SelectedRow = 0
	m.Offset = 5
	m.ensureRowVisible()
	assert.Equal(t, 0, m.Offset, "offset should adjust when row above visible area")

	// Test: selected row below visible area
	m.Offset = 0
	m.SelectedRow = 10
	m.ensureRowVisible()
	assert.True(t, m.SelectedRow >= m.Offset, "selected row should be in visible area (at or below offset)")
	assert.True(t, m.SelectedRow < m.Offset+m.Height, "selected row should be in visible area (above offset+height)")

	// Test: offset doesn't go negative
	m.SelectedRow = 0
	m.Offset = -5
	m.ensureRowVisible()
	assert.Equal(t, 0, m.Offset, "offset should not go negative")

	// Test: offset doesn't exceed bounds
	m.SelectedRow = 19
	m.Offset = 100
	m.ensureRowVisible()
	assert.True(t, m.Offset <= 15, "offset should not exceed max")
}

func TestViewScrolling(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 10}})
	m.Height = 3 // Only show 3 rows at a time

	// Create 10 rows
	rows := make([]Row, 10)
	for i := 0; i < 10; i++ {
		rows[i] = Row{string(rune('A' + i))}
	}
	m.SetRows(rows)

	// Test: viewing first 3 rows
	view := m.View()
	assert.Contains(t, view, "A", "should show row A")
	assert.Contains(t, view, "B", "should show row B")
	assert.Contains(t, view, "C", "should show row C")

	// Navigate down
	m.SelectedRow = 5
	m.ensureRowVisible()

	view = m.View()
	// Rows 4, 5, 6 should be visible (5 is selected, offset should be 4)
	assert.True(t, strings.Count(view, "E") > 0 || strings.Count(view, "F") > 0, "view should contain rows near position 5")
}

func TestNavigationWithSmallTable(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 10}})
	m.SetRows([]Row{{"Only"}})

	// Multiple next calls shouldn't crash
	m.NextRow()
	m.NextRow()
	m.NextRow()

	assert.Equal(t, 0, m.SelectedRow, "should stay at only row")

	// Multiple prev calls shouldn't crash
	m.PrevRow()
	m.PrevRow()
	m.PrevRow()

	assert.Equal(t, 0, m.SelectedRow, "should stay at only row")
}

func TestMultipleColumns(t *testing.T) {
	cols := []Column{
		{Title: "Name", Width: 10},
		{Title: "Email", Width: 20},
		{Title: "Status", Width: 10},
	}
	m := New(cols)

	m.SetRows([]Row{
		{"Alice", "alice@example.com", "Active"},
		{"Bob", "bob@example.com", "Inactive"},
	})

	view := m.View()

	require.Contains(t, view, "Name", "should have name column")
	require.Contains(t, view, "Email", "should have email column")
	require.Contains(t, view, "Status", "should have status column")

	require.Contains(t, view, "Alice", "should have Alice's name")
	require.Contains(t, view, "alice@example.com", "should have Alice's email")

	require.Contains(t, view, "Bob", "should have Bob's name")
	require.Contains(t, view, "bob@example.com", "should have Bob's email")
}

func TestSetColumns(t *testing.T) {
	m := New([]Column{{Title: "Name", Width: 20}})
	assert.Len(t, m.Columns, 1, "should have 1 column initially")

	newCols := []Column{
		{Title: "Name", Width: 20},
		{Title: "Status", Width: 15},
	}
	m.SetColumns(newCols)

	assert.Equal(t, newCols, m.Columns, "columns should be updated")
	assert.Len(t, m.Columns, 2, "should have 2 columns now")
}
