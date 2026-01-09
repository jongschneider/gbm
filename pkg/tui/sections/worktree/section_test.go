package worktrees

import (
	"context"
	"testing"

	testingmocks "gbm/internal/testing"
	"gbm/pkg/tui"
	"gbm/pkg/tui/components/table"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	ctx := context.Background()
	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: testingmocks.NewMockGitService(),
	}

	m := New(ctx, tctx)

	assert.NotNil(t, m)
	assert.NotNil(t, m.table)
	assert.NotNil(t, m.prompt)
	assert.NotNil(t, m.footer)
	assert.NotNil(t, m.statusLoader)
	assert.Equal(t, 100, m.width)
	assert.Equal(t, 30, m.height)
	assert.True(t, m.focused)
}

func TestNewWithNilContext(t *testing.T) {
	ctx := context.Background()

	m := New(ctx, nil)

	assert.NotNil(t, m)
	assert.NotNil(t, m.theme)
	assert.Equal(t, 0, m.width)
	assert.Equal(t, 0, m.height)
}

func TestSelectedPath(t *testing.T) {
	ctx := context.Background()
	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: testingmocks.NewMockGitService(),
	}

	m := New(ctx, tctx)
	m.selectedPath = "/path/to/worktree"

	assert.Equal(t, "/path/to/worktree", m.SelectedPath())
}

func TestFocus(t *testing.T) {
	ctx := context.Background()
	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: testingmocks.NewMockGitService(),
	}

	m := New(ctx, tctx)
	m.focused = false

	_ = m.Focus()
	// Focus command is returned from table, may be nil
	assert.True(t, m.focused)
}

func TestBlur(t *testing.T) {
	ctx := context.Background()
	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: testingmocks.NewMockGitService(),
	}

	m := New(ctx, tctx)
	m.focused = true

	_ = m.Blur()
	// Blur command is returned from table, may be nil
	assert.False(t, m.focused)
}

func TestWithTheme(t *testing.T) {
	ctx := context.Background()
	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: testingmocks.NewMockGitService(),
	}

	m := New(ctx, tctx)
	customTheme := tui.DefaultTheme()

	result := m.WithTheme(customTheme)

	assert.NotNil(t, result)
	assert.Equal(t, customTheme, m.theme)
}

func TestWithWidth(t *testing.T) {
	ctx := context.Background()
	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: testingmocks.NewMockGitService(),
	}

	m := New(ctx, tctx)

	result := m.WithWidth(120)

	assert.NotNil(t, result)
	assert.Equal(t, 120, m.width)
}

func TestWithHeight(t *testing.T) {
	ctx := context.Background()
	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: testingmocks.NewMockGitService(),
	}

	m := New(ctx, tctx)

	result := m.WithHeight(40)

	assert.NotNil(t, result)
	assert.Equal(t, 40, m.height)
}

func TestInit(t *testing.T) {
	ctx := context.Background()
	mockGit := testingmocks.NewMockGitService().
		WithWorktrees([]tui.Worktree{
			{Name: "wt1", Branch: "main", Path: "/path/to/wt1", IsBare: false},
			{Name: "wt2", Branch: "feature", Path: "/path/to/wt2", IsBare: false},
		}).
		WithCurrentWorktree(&tui.Worktree{Name: "wt1", Branch: "main", Path: "/path/to/wt1", IsBare: false})

	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: mockGit,
	}

	m := New(ctx, tctx)

	cmd := m.Init()

	// Init should return a Cmd, not nil
	assert.NotNil(t, cmd)

	// Execute the command to get the initial message
	msg := cmd()

	// Should receive LoadAll message (or similar async message), not an error
	// The message will trigger status loading
	assert.NotNil(t, msg)

	// Verify worktrees were loaded
	assert.Len(t, m.worktrees, 2)
	assert.Equal(t, "wt1", m.worktrees[0].Name)
	assert.Equal(t, "wt2", m.worktrees[1].Name)

	// Verify current worktree is marked
	assert.True(t, m.worktrees[0].IsCurrent)
	assert.False(t, m.worktrees[1].IsCurrent)

	// Verify table has rows
	assert.Equal(t, 2, m.table.RowCount())
}

func TestUpdate_WindowSizeMsg(t *testing.T) {
	ctx := context.Background()
	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: testingmocks.NewMockGitService(),
	}

	m := New(ctx, tctx)
	m.width = 0
	m.height = 0

	windowMsg := tea.WindowSizeMsg{Width: 120, Height: 40}

	result, cmd := m.Update(windowMsg)

	require.NotNil(t, result)
	assert.Nil(t, cmd)
	assert.Equal(t, 120, m.width)
	assert.Equal(t, 40, m.height)
}

func TestView(t *testing.T) {
	ctx := context.Background()
	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: testingmocks.NewMockGitService(),
	}

	m := New(ctx, tctx)
	m.width = 100

	view := m.View()

	assert.NotEmpty(t, view)
}

func TestViewWithZeroWidth(t *testing.T) {
	ctx := context.Background()
	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: testingmocks.NewMockGitService(),
	}

	m := New(ctx, tctx)
	m.width = 0

	view := m.View()

	assert.Empty(t, view)
}

func TestNavigationArrowUp(t *testing.T) {
	ctx := context.Background()
	mockGit := testingmocks.NewMockGitService().
		WithWorktrees([]tui.Worktree{
			{Name: "wt1", Branch: "main", Path: "/path/to/wt1", IsBare: false},
			{Name: "wt2", Branch: "feature", Path: "/path/to/wt2", IsBare: false},
		})

	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: mockGit,
	}

	m := New(ctx, tctx)
	m.table.SetRows([]table.Row{
		{Cells: []string{"wt1", "main", "worktree", "✓"}, Data: &WorktreeRow{Name: "wt1", Path: "/path/to/wt1"}},
		{Cells: []string{"wt2", "feature", "worktree", "✓"}, Data: &WorktreeRow{Name: "wt2", Path: "/path/to/wt2"}},
	})

	// Navigate down to second row
	keyMsg := tea.KeyMsg{Type: tea.KeyDown}
	_, _ = m.Update(keyMsg)
	assert.Equal(t, 1, m.table.Cursor())

	// Navigate up to first row
	keyMsg = tea.KeyMsg{Type: tea.KeyUp}
	_, _ = m.Update(keyMsg)
	assert.Equal(t, 0, m.table.Cursor())
}

func TestNavigationVimKeys(t *testing.T) {
	ctx := context.Background()
	mockGit := testingmocks.NewMockGitService().
		WithWorktrees([]tui.Worktree{
			{Name: "wt1", Branch: "main", Path: "/path/to/wt1", IsBare: false},
			{Name: "wt2", Branch: "feature", Path: "/path/to/wt2", IsBare: false},
		})

	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: mockGit,
	}

	m := New(ctx, tctx)
	m.table.SetRows([]table.Row{
		{Cells: []string{"wt1", "main", "worktree", "✓"}, Data: &WorktreeRow{Name: "wt1", Path: "/path/to/wt1"}},
		{Cells: []string{"wt2", "feature", "worktree", "✓"}, Data: &WorktreeRow{Name: "wt2", Path: "/path/to/wt2"}},
	})

	// Navigate down with 'j'
	keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}}
	_, _ = m.Update(keyMsg)
	assert.Equal(t, 1, m.table.Cursor())

	// Navigate up with 'k'
	keyMsg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}}
	_, _ = m.Update(keyMsg)
	assert.Equal(t, 0, m.table.Cursor())
}

func TestSelectionEnter(t *testing.T) {
	ctx := context.Background()
	mockGit := testingmocks.NewMockGitService().
		WithWorktrees([]tui.Worktree{
			{Name: "wt1", Branch: "main", Path: "/path/to/wt1", IsBare: false},
			{Name: "wt2", Branch: "feature", Path: "/path/to/wt2", IsBare: false},
		})

	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: mockGit,
	}

	m := New(ctx, tctx)
	m.table.SetRows([]table.Row{
		{Cells: []string{"wt1", "main", "worktree", "✓"}, Data: &WorktreeRow{Name: "wt1", Path: "/path/to/wt1"}},
		{Cells: []string{"wt2", "feature", "worktree", "✓"}, Data: &WorktreeRow{Name: "wt2", Path: "/path/to/wt2"}},
	})

	// Select first row with enter
	keyMsg := tea.KeyMsg{Type: tea.KeyEnter}
	_, cmd := m.Update(keyMsg)

	// Command should return SectionCompleteMsg with path
	require.NotNil(t, cmd)
	msg := cmd()
	assert.IsType(t, tui.SectionCompleteMsg{}, msg)
	assert.Equal(t, "/path/to/wt1", m.selectedPath)
}

func TestSelectionSpace(t *testing.T) {
	ctx := context.Background()
	mockGit := testingmocks.NewMockGitService().
		WithWorktrees([]tui.Worktree{
			{Name: "wt1", Branch: "main", Path: "/path/to/wt1", IsBare: false},
		})

	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: mockGit,
	}

	m := New(ctx, tctx)
	m.table.SetRows([]table.Row{
		{Cells: []string{"wt1", "main", "worktree", "✓"}, Data: &WorktreeRow{Name: "wt1", Path: "/path/to/wt1"}},
	})

	// Select with space
	keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}}
	_, cmd := m.Update(keyMsg)

	// Command should return SectionCompleteMsg
	require.NotNil(t, cmd)
	msg := cmd()
	assert.IsType(t, tui.SectionCompleteMsg{}, msg)
}

func TestQuitWithQ(t *testing.T) {
	ctx := context.Background()
	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: testingmocks.NewMockGitService(),
	}

	m := New(ctx, tctx)

	// Quit with 'q'
	keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}
	_, cmd := m.Update(keyMsg)

	// Command should return SectionCancelMsg
	require.NotNil(t, cmd)
	msg := cmd()
	assert.IsType(t, tui.SectionCancelMsg{}, msg)
}

func TestQuitWithEsc(t *testing.T) {
	ctx := context.Background()
	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: testingmocks.NewMockGitService(),
	}

	m := New(ctx, tctx)

	// Quit with esc
	keyMsg := tea.KeyMsg{Type: tea.KeyEsc}
	_, cmd := m.Update(keyMsg)

	// Command should return SectionCancelMsg
	require.NotNil(t, cmd)
	msg := cmd()
	assert.IsType(t, tui.SectionCancelMsg{}, msg)
}

func TestPull(t *testing.T) {
	ctx := context.Background()
	mockGit := testingmocks.NewMockGitService().
		WithWorktrees([]tui.Worktree{
			{Name: "wt1", Branch: "main", Path: "/path/to/wt1", IsBare: false},
		})

	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: mockGit,
	}

	m := New(ctx, tctx)
	m.table.SetRows([]table.Row{
		{Cells: []string{"wt1", "main", "worktree", "✓"}, Data: &WorktreeRow{Name: "wt1", Path: "/path/to/wt1", Branch: "main"}},
	})

	// Pull with 'l'
	keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}}
	_, cmd := m.Update(keyMsg)

	// Command should return PullCompleteMsg
	require.NotNil(t, cmd)
	msg := cmd()
	assert.IsType(t, PullCompleteMsg{}, msg)
}

func TestPush(t *testing.T) {
	ctx := context.Background()
	mockGit := testingmocks.NewMockGitService().
		WithWorktrees([]tui.Worktree{
			{Name: "wt1", Branch: "feature", Path: "/path/to/wt1", IsBare: false},
		})

	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: mockGit,
	}

	m := New(ctx, tctx)
	m.table.SetRows([]table.Row{
		{Cells: []string{"wt1", "feature", "worktree", "✓"}, Data: &WorktreeRow{Name: "wt1", Path: "/path/to/wt1", Branch: "feature"}},
	})

	// Push with 'p' on untracked branch
	keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}}
	_, cmd := m.Update(keyMsg)

	// Command should return PushCompleteMsg
	require.NotNil(t, cmd)
	msg := cmd()
	assert.IsType(t, PushCompleteMsg{}, msg)
}

func TestPushTrackedBranch(t *testing.T) {
	ctx := context.Background()
	mockGit := testingmocks.NewMockGitService().
		WithWorktrees([]tui.Worktree{
			{Name: "wt1", Branch: "main", Path: "/path/to/wt1", IsBare: false},
		})

	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: mockGit,
	}

	m := New(ctx, tctx)
	m.table.SetRows([]table.Row{
		{Cells: []string{"wt1", "main", "worktree", "✓"}, Data: &WorktreeRow{Name: "wt1", Path: "/path/to/wt1", Branch: "main"}},
	})
	// Mark main as tracked
	m.trackedBranches["main"] = true

	// Push with 'p' on tracked branch
	keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}}
	_, cmd := m.Update(keyMsg)

	// Command should be nil (error displayed in footer instead)
	assert.Nil(t, cmd)
}

func TestDelete(t *testing.T) {
	ctx := context.Background()
	mockGit := testingmocks.NewMockGitService().
		WithWorktrees([]tui.Worktree{
			{Name: "wt1", Branch: "main", Path: "/path/to/wt1", IsBare: false},
		})

	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: mockGit,
	}

	m := New(ctx, tctx)
	m.table.SetRows([]table.Row{
		{Cells: []string{"wt1", "main", "worktree", "✓"}, Data: &WorktreeRow{Name: "wt1", Path: "/path/to/wt1", Branch: "main"}},
	})

	// Delete with 'd'
	keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}}
	_, cmd := m.Update(keyMsg)

	// Prompt should be shown, no command returned
	assert.Nil(t, cmd)
	assert.True(t, m.prompt.IsVisible())
}

func TestPullCompleteMsg(t *testing.T) {
	ctx := context.Background()
	mockGit := testingmocks.NewMockGitService().
		WithWorktrees([]tui.Worktree{
			{Name: "wt1", Branch: "main", Path: "/path/to/wt1", IsBare: false},
		})

	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: mockGit,
	}

	m := New(ctx, tctx)
	m.worktrees = []WorktreeRow{
		{Name: "wt1", Branch: "main", Path: "/path/to/wt1", Loading: true},
	}
	m.table.SetRows([]table.Row{
		{Cells: []string{"wt1", "main", "worktree", "⋯"}, Data: &m.worktrees[0]},
	})

	// Handle pull complete
	msg := PullCompleteMsg{Name: "wt1", Error: nil}
	_, _ = m.Update(msg)

	// Worktree should no longer be loading
	assert.False(t, m.worktrees[0].Loading)
}

func TestDeleteCompleteMsg(t *testing.T) {
	ctx := context.Background()
	mockGit := testingmocks.NewMockGitService().
		WithWorktrees([]tui.Worktree{
			{Name: "wt1", Branch: "main", Path: "/path/to/wt1", IsBare: false},
			{Name: "wt2", Branch: "feature", Path: "/path/to/wt2", IsBare: false},
		})

	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: mockGit,
	}

	m := New(ctx, tctx)
	m.worktrees = []WorktreeRow{
		{Name: "wt1", Branch: "main", Path: "/path/to/wt1"},
		{Name: "wt2", Branch: "feature", Path: "/path/to/wt2"},
	}
	m.table.SetRows([]table.Row{
		{Cells: []string{"wt1", "main", "worktree", "✓"}, Data: &m.worktrees[0]},
		{Cells: []string{"wt2", "feature", "worktree", "✓"}, Data: &m.worktrees[1]},
	})

	// Handle delete complete
	msg := DeleteCompleteMsg{Name: "wt1", Error: nil}
	_, _ = m.Update(msg)

	// wt1 should be removed
	assert.Len(t, m.worktrees, 1)
	assert.Equal(t, "wt2", m.worktrees[0].Name)
}
