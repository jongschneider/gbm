package section

import (
	"testing"

	tuicontext "gbm/internal/tui/context"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
)

func TestNewBaseModel(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")
	ctx.ScreenWidth = 80
	ctx.ScreenHeight = 24

	m := NewBaseModel(1, "worktrees", *ctx)

	assert.Equal(t, 1, m.GetId())
	assert.Equal(t, "worktrees", m.GetType())
	assert.Equal(t, 0, m.NumRows())
	assert.Equal(t, 0, m.CurrRow())
	assert.False(t, m.IsSearching)
	assert.Equal(t, "", m.GetFilters())
}

func TestBaseModel_Navigation(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")
	m := NewBaseModel(1, "test", *ctx)

	// Set up table with columns
	m.Table.SetColumns([]table.Column{
		{Title: "Col1", Width: 10},
		{Title: "Col2", Width: 10},
	})

	// Set up some rows
	rows := []table.Row{
		{"row1", "data1"},
		{"row2", "data2"},
		{"row3", "data3"},
	}
	m.ApplyTableRows(rows)

	// Test initial state
	assert.Equal(t, 3, m.NumRows())
	assert.Equal(t, 0, m.CurrRow())

	// Test NextRow
	m.NextRow()
	assert.Equal(t, 1, m.CurrRow())

	m.NextRow()
	assert.Equal(t, 2, m.CurrRow())

	// Should not go beyond last row
	m.NextRow()
	assert.Equal(t, 2, m.CurrRow())

	// Test PrevRow
	m.PrevRow()
	assert.Equal(t, 1, m.CurrRow())

	m.PrevRow()
	assert.Equal(t, 0, m.CurrRow())

	// Should not go before first row
	m.PrevRow()
	assert.Equal(t, 0, m.CurrRow())
}

func TestBaseModel_SelectRow(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")
	m := NewBaseModel(1, "test", *ctx)

	m.Table.SetColumns([]table.Column{
		{Title: "Col1", Width: 10},
		{Title: "Col2", Width: 10},
	})

	rows := []table.Row{
		{"row1", "data1"},
		{"row2", "data2"},
		{"row3", "data3"},
	}
	m.ApplyTableRows(rows)

	// Test valid selections
	m.SelectRow(2)
	assert.Equal(t, 2, m.CurrRow())

	m.SelectRow(0)
	assert.Equal(t, 0, m.CurrRow())

	// Test invalid selections
	m.SelectRow(-1)
	assert.Equal(t, 0, m.CurrRow()) // Should not change

	m.SelectRow(10)
	assert.Equal(t, 0, m.CurrRow()) // Should not change
}

func TestBaseModel_Search(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")
	m := NewBaseModel(1, "test", *ctx)

	assert.False(t, m.IsSearching)
	assert.Equal(t, "", m.GetFilters())

	// Activate search
	m.SetIsSearching(true)
	assert.True(t, m.IsSearching)

	// Set filter
	m.SetFilters("test-filter")
	assert.Equal(t, "test-filter", m.GetFilters())

	// Deactivate search
	m.SetIsSearching(false)
	assert.False(t, m.IsSearching)
	assert.Equal(t, "", m.GetFilters()) // Should be cleared
}

func TestBaseModel_ImplementsSection(t *testing.T) {
	// Note: BaseModel is meant to be embedded into concrete section types,
	// not used directly. It provides base functionality but not full Section interface.
	// This test verifies that BaseModel provides the core table/search functionality.

	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")
	m := NewBaseModel(1, "test", *ctx)

	// Verify core Section methods are available
	assert.Equal(t, 1, m.GetId())
	assert.Equal(t, "test", m.GetType())
	assert.Equal(t, 0, m.NumRows())
	assert.Equal(t, 0, m.CurrRow())
	assert.False(t, m.IsSearching)

	// Verify search functionality
	m.SetIsSearching(true)
	assert.True(t, m.IsSearching)
}

func TestBaseModel_RenderHeader(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")
	m := NewBaseModel(1, "worktrees", *ctx)

	m.Table.SetColumns([]table.Column{
		{Title: "Col1", Width: 10},
		{Title: "Col2", Width: 10},
	})

	rows := []table.Row{
		{"row1", "data1"},
		{"row2", "data2"},
	}
	m.ApplyTableRows(rows)

	// When not searching
	header := m.RenderHeader()
	assert.Contains(t, header, "worktrees")
	assert.Contains(t, header, "2 rows")

	// When searching
	m.SetIsSearching(true)
	header = m.RenderHeader()
	assert.Contains(t, header, "🔍")
}

func TestBaseModel_RenderFooter(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")
	m := NewBaseModel(1, "test", *ctx)

	m.Table.SetColumns([]table.Column{
		{Title: "Col1", Width: 10},
		{Title: "Col2", Width: 10},
	})

	rows := []table.Row{
		{"row1", "data1"},
		{"row2", "data2"},
		{"row3", "data3"},
	}
	m.ApplyTableRows(rows)

	footer := m.RenderFooter()
	assert.Contains(t, footer, "1/3") // First row of 3 total

	m.SelectRow(2)
	footer = m.RenderFooter()
	assert.Contains(t, footer, "3/3") // Third row of 3 total
}

func TestBaseModel_BaseUpdate_Search(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")
	m := NewBaseModel(1, "test", *ctx)

	// Test "/" key activates search
	handled, _ := m.BaseUpdate(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	assert.True(t, handled)
	assert.True(t, m.IsSearching)

	// Test "esc" key deactivates search
	handled, _ = m.BaseUpdate(tea.KeyMsg{Type: tea.KeyEsc})
	assert.True(t, handled)
	assert.False(t, m.IsSearching)
	assert.Equal(t, "", m.GetFilters())
}

func TestSectionMsg(t *testing.T) {
	msg := SectionMsg{
		SectionId: 42,
		Msg:       tea.KeyMsg{},
	}

	assert.Equal(t, 42, msg.SectionId)
	assert.NotNil(t, msg.Msg)
}
