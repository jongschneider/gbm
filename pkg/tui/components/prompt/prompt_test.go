package prompt

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Run("creates hidden prompt with nil theme", func(t *testing.T) {
		m := New(nil)

		require.NotNil(t, m, "model should not be nil")
		assert.False(t, m.IsVisible(), "prompt should be hidden by default")
		assert.False(t, m.selected, "selection should default to No")
	})
}

func TestShowHide(t *testing.T) {
	t.Run("show makes prompt visible", func(t *testing.T) {
		m := New(nil)

		m.Show("Delete worktree?")

		assert.True(t, m.IsVisible(), "prompt should be visible after Show()")
		assert.Equal(t, "Delete worktree?", m.question, "question should be set")
		assert.False(t, m.selected, "selection should be No for safety")
	})

	t.Run("hide makes prompt invisible", func(t *testing.T) {
		m := New(nil)
		m.Show("Delete worktree?")

		m.Hide()

		assert.False(t, m.IsVisible(), "prompt should be hidden after Hide()")
		assert.Empty(t, m.question, "question should be cleared")
	})

	t.Run("show resets selection to No", func(t *testing.T) {
		m := New(nil)
		m.Show("First question?")
		m.selected = true // Select Yes

		m.Show("Second question?")

		assert.False(t, m.selected, "selection should reset to No on new Show()")
	})
}

func TestImmediateConfirm(t *testing.T) {
	testCases := []struct {
		name string
		key  string
	}{
		{"lowercase y", "y"},
		{"uppercase Y", "Y"},
	}

	for _, tc := range testCases {
		t.Run(tc.name+" confirms immediately", func(t *testing.T) {
			m := New(nil)
			m.Show("Delete?")

			newM, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tc.key)})

			assert.False(t, newM.IsVisible(), "prompt should hide after confirm")
			require.NotNil(t, cmd, "should return a command")

			msg := cmd()
			_, ok := msg.(ConfirmMsg)
			assert.True(t, ok, "should return ConfirmMsg")
		})
	}
}

func TestImmediateCancel(t *testing.T) {
	testCases := []struct {
		name string
		key  tea.KeyMsg
	}{
		{"lowercase n", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")}},
		{"uppercase N", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("N")}},
		{"escape key", tea.KeyMsg{Type: tea.KeyEscape}},
	}

	for _, tc := range testCases {
		t.Run(tc.name+" cancels immediately", func(t *testing.T) {
			m := New(nil)
			m.Show("Delete?")

			newM, cmd := m.Update(tc.key)

			assert.False(t, newM.IsVisible(), "prompt should hide after cancel")
			require.NotNil(t, cmd, "should return a command")

			msg := cmd()
			_, ok := msg.(CancelMsg)
			assert.True(t, ok, "should return CancelMsg")
		})
	}
}

func TestToggleSelection(t *testing.T) {
	t.Run("left selects Yes", func(t *testing.T) {
		m := New(nil)
		m.Show("Delete?")
		assert.False(t, m.selected, "should start with No selected")

		newM, cmd := m.Update(tea.KeyMsg{Type: tea.KeyLeft})

		assert.True(t, newM.selected, "left should select Yes")
		assert.True(t, newM.IsVisible(), "prompt should remain visible")
		assert.Nil(t, cmd, "no command should be returned")
	})

	t.Run("h selects Yes (vim)", func(t *testing.T) {
		m := New(nil)
		m.Show("Delete?")

		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("h")})

		assert.True(t, newM.selected, "h should select Yes")
	})

	t.Run("right selects No", func(t *testing.T) {
		m := New(nil)
		m.Show("Delete?")
		m.selected = true // Start with Yes selected

		newM, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRight})

		assert.False(t, newM.selected, "right should select No")
		assert.True(t, newM.IsVisible(), "prompt should remain visible")
		assert.Nil(t, cmd, "no command should be returned")
	})

	t.Run("l selects No (vim)", func(t *testing.T) {
		m := New(nil)
		m.Show("Delete?")
		m.selected = true

		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")})

		assert.False(t, newM.selected, "l should select No")
	})

	t.Run("tab toggles selection", func(t *testing.T) {
		m := New(nil)
		m.Show("Delete?")
		assert.False(t, m.selected, "should start with No selected")

		// First tab: No -> Yes
		newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
		assert.True(t, newM.selected, "first tab should select Yes")

		// Second tab: Yes -> No
		newM, _ = newM.Update(tea.KeyMsg{Type: tea.KeyTab})
		assert.False(t, newM.selected, "second tab should select No")
	})
}

func TestEnterConfirmsSelection(t *testing.T) {
	t.Run("enter with Yes selected confirms", func(t *testing.T) {
		m := New(nil)
		m.Show("Delete?")
		m.selected = true // Select Yes

		newM, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})

		assert.False(t, newM.IsVisible(), "prompt should hide")
		require.NotNil(t, cmd, "should return a command")

		msg := cmd()
		_, ok := msg.(ConfirmMsg)
		assert.True(t, ok, "should return ConfirmMsg when Yes is selected")
	})

	t.Run("enter with No selected cancels", func(t *testing.T) {
		m := New(nil)
		m.Show("Delete?")
		m.selected = false // Keep No selected (default)

		newM, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})

		assert.False(t, newM.IsVisible(), "prompt should hide")
		require.NotNil(t, cmd, "should return a command")

		msg := cmd()
		_, ok := msg.(CancelMsg)
		assert.True(t, ok, "should return CancelMsg when No is selected")
	})
}

func TestUpdateWhenHidden(t *testing.T) {
	t.Run("ignores input when hidden", func(t *testing.T) {
		m := New(nil)
		// Don't show the prompt

		newM, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})

		assert.False(t, newM.IsVisible(), "should remain hidden")
		assert.Nil(t, cmd, "no command should be returned")
	})
}

func TestView(t *testing.T) {
	t.Run("returns empty string when hidden", func(t *testing.T) {
		m := New(nil)

		view := m.View()

		assert.Empty(t, view, "view should be empty when hidden")
	})

	t.Run("renders question and options when visible", func(t *testing.T) {
		m := New(nil)
		m.Show("Delete worktree?")

		view := m.View()

		assert.Contains(t, view, "Delete worktree?", "should contain question")
		assert.Contains(t, view, "Yes", "should contain Yes option")
		assert.Contains(t, view, "No", "should contain No option")
	})

	t.Run("renders with Yes selected", func(t *testing.T) {
		m := New(nil)
		m.Show("Delete?")
		m.selected = true

		view := m.View()

		// The view should render - we just verify it contains both options
		assert.Contains(t, view, "Yes", "should contain Yes option")
		assert.Contains(t, view, "No", "should contain No option")
	})

	t.Run("renders with No selected (default)", func(t *testing.T) {
		m := New(nil)
		m.Show("Delete?")

		view := m.View()

		// The view should render - we just verify it contains both options
		assert.Contains(t, view, "Yes", "should contain Yes option")
		assert.Contains(t, view, "No", "should contain No option")
	})
}

func TestInit(t *testing.T) {
	t.Run("returns nil command", func(t *testing.T) {
		m := New(nil)

		cmd := m.Init()

		assert.Nil(t, cmd, "Init should return nil")
	})
}
