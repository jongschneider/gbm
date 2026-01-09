package worktrees

import (
	"context"
	"testing"

	testingmocks "gbm/internal/testing"
	"gbm/pkg/tui"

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
	tctx := &tui.Context{
		Width:      100,
		Height:     30,
		Theme:      tui.DefaultTheme(),
		GitService: testingmocks.NewMockGitService(),
	}

	m := New(ctx, tctx)

	cmd := m.Init()

	assert.Nil(t, cmd)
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
