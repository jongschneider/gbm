package table

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	columns := []Column{
		{Title: "Name", Width: 20},
		{Title: "Value", Width: 10},
	}

	m := New(columns, nil)

	require.NotNil(t, m)
	assert.Equal(t, 2, len(m.columns))
	assert.True(t, m.focused)
	assert.Equal(t, 0, m.Cursor())
}

func TestSetRows(t *testing.T) {
	columns := []Column{
		{Title: "Name", Width: 20},
		{Title: "Value", Width: 10},
	}
	m := New(columns, nil)

	rows := []Row{
		{Cells: []string{"Row 1", "Val 1"}, Data: "data1"},
		{Cells: []string{"Row 2", "Val 2"}, Data: "data2"},
		{Cells: []string{"Row 3", "Val 3"}, Data: "data3"},
	}
	m.SetRows(rows)

	assert.Equal(t, 3, m.RowCount())
}

func TestSelectedRow(t *testing.T) {
	columns := []Column{
		{Title: "Name", Width: 20},
	}
	m := New(columns, nil)

	// No rows - should return nil
	assert.Nil(t, m.SelectedRow())

	// Add rows
	rows := []Row{
		{Cells: []string{"Row 1"}, Data: "data1"},
		{Cells: []string{"Row 2"}, Data: "data2"},
	}
	m.SetRows(rows)

	// Should return first row
	selected := m.SelectedRow()
	require.NotNil(t, selected)
	assert.Equal(t, "data1", selected.Data)
}

func TestNavigationWithArrowKeys(t *testing.T) {
	columns := []Column{
		{Title: "Name", Width: 20},
	}
	m := New(columns, nil)

	rows := []Row{
		{Cells: []string{"Row 1"}, Data: "data1"},
		{Cells: []string{"Row 2"}, Data: "data2"},
		{Cells: []string{"Row 3"}, Data: "data3"},
	}
	m.SetRows(rows)

	// Initial position is 0
	assert.Equal(t, 0, m.Cursor())

	// Navigate down with arrow key
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	assert.Equal(t, 1, m.Cursor())

	// Navigate down again
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	assert.Equal(t, 2, m.Cursor())

	// Navigate up
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	assert.Equal(t, 1, m.Cursor())
}

func TestNavigationWithVimKeys(t *testing.T) {
	columns := []Column{
		{Title: "Name", Width: 20},
	}
	m := New(columns, nil)

	rows := []Row{
		{Cells: []string{"Row 1"}, Data: "data1"},
		{Cells: []string{"Row 2"}, Data: "data2"},
		{Cells: []string{"Row 3"}, Data: "data3"},
	}
	m.SetRows(rows)

	// Initial position is 0
	assert.Equal(t, 0, m.Cursor())

	// Navigate down with j
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	assert.Equal(t, 1, m.Cursor())

	// Navigate down with j again
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	assert.Equal(t, 2, m.Cursor())

	// Navigate up with k
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	assert.Equal(t, 1, m.Cursor())
}

func TestFocusBlur(t *testing.T) {
	columns := []Column{
		{Title: "Name", Width: 20},
	}
	m := New(columns, nil)

	// Initially focused
	assert.True(t, m.IsFocused())

	// Blur
	m.Blur()
	assert.False(t, m.IsFocused())

	// Focus
	m.Focus()
	assert.True(t, m.IsFocused())
}

func TestView(t *testing.T) {
	columns := []Column{
		{Title: "Name", Width: 20},
		{Title: "Value", Width: 10},
	}
	m := New(columns, nil)

	rows := []Row{
		{Cells: []string{"Row 1", "Val 1"}, Data: "data1"},
	}
	m.SetRows(rows)

	view := m.View()

	// View should contain column titles and row data
	assert.Contains(t, view, "Name")
	assert.Contains(t, view, "Value")
	assert.Contains(t, view, "Row 1")
	assert.Contains(t, view, "Val 1")
}

func TestSetWidth(t *testing.T) {
	columns := []Column{
		{Title: "Name", Width: 20, Grow: true},
		{Title: "Value", Width: 10},
	}
	m := New(columns, nil)

	// Should not panic
	m.SetWidth(100)
	m.SetWidth(50)
	m.SetWidth(0)
}

func TestSetHeight(t *testing.T) {
	columns := []Column{
		{Title: "Name", Width: 20},
	}
	m := New(columns, nil)

	m.SetHeight(5)
	assert.Equal(t, 5, m.height)

	m.SetHeight(20)
	assert.Equal(t, 20, m.height)
}

func TestInit(t *testing.T) {
	columns := []Column{
		{Title: "Name", Width: 20},
	}
	m := New(columns, nil)

	// Init should return nil command
	cmd := m.Init()
	assert.Nil(t, cmd)
}

func TestColumnPriority(t *testing.T) {
	columns := []Column{
		{Title: "High", Width: 30, Priority: 10},  // High priority - hide last
		{Title: "Medium", Width: 20, Priority: 5}, // Medium priority
		{Title: "Low", Width: 20, Priority: 1},    // Low priority - hide first
	}
	m := New(columns, nil)

	rows := []Row{
		{Cells: []string{"A", "B", "C"}},
	}
	m.SetRows(rows)

	// With very narrow width, low priority columns should be hidden
	m.SetWidth(50) // Very narrow

	// The table should still render without panicking
	view := m.View()
	assert.NotEmpty(t, view)
}

func TestWindowSizeMsg(t *testing.T) {
	columns := []Column{
		{Title: "Name", Width: 20, Grow: true},
		{Title: "Status", Width: 10},
	}
	m := New(columns, nil)

	rows := []Row{
		{Cells: []string{"Row 1", "OK"}, Data: "data1"},
	}
	m.SetRows(rows)

	// Send WindowSizeMsg
	m, cmd := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})

	// Should return nil command (no side effects)
	assert.Nil(t, cmd)

	// Width and height should be updated
	assert.Equal(t, 120, m.width)
	assert.Equal(t, 30, m.height)

	// Table should still render correctly
	view := m.View()
	assert.Contains(t, view, "Name")
	assert.Contains(t, view, "Status")
	assert.Contains(t, view, "Row 1")
}
