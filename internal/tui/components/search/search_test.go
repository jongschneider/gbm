package search

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	m := New()

	assert.NotNil(t, m.textInput)
	assert.False(t, m.active)
	assert.Equal(t, 80, m.width)
	assert.Empty(t, m.Value())
}

func TestValue(t *testing.T) {
	m := New()
	m.textInput.SetValue("test")

	assert.Equal(t, "test", m.Value())
}

func TestIsActive(t *testing.T) {
	m := New()
	assert.False(t, m.IsActive())

	m = m.SetActive(true)
	assert.True(t, m.IsActive())

	m = m.SetActive(false)
	assert.False(t, m.IsActive())
}

func TestSetActive(t *testing.T) {
	m := New()

	// Activate
	m = m.SetActive(true)
	assert.True(t, m.active)

	// Set value while active
	m.textInput.SetValue("search")
	assert.Equal(t, "search", m.Value())

	// Deactivate clears value
	m = m.SetActive(false)
	assert.False(t, m.active)
	assert.Empty(t, m.Value())
}

func TestSetWidth(t *testing.T) {
	m := New()
	assert.Equal(t, 80, m.width)

	m = m.SetWidth(120)
	assert.Equal(t, 120, m.width)
	assert.Equal(t, 120, m.textInput.Width)
}

func TestClear(t *testing.T) {
	m := New()
	m = m.SetActive(true)
	m.textInput.SetValue("search")
	assert.Equal(t, "search", m.Value())

	m = m.Clear()
	assert.Empty(t, m.Value())
	assert.True(t, m.active) // Clear doesn't deactivate
}

func TestReset(t *testing.T) {
	m := New()
	m = m.SetActive(true)
	m.textInput.SetValue("search")

	m = m.Reset()
	assert.False(t, m.active)
	assert.Empty(t, m.Value())
}

func TestUpdateSlashActivatesSearch(t *testing.T) {
	m := New()
	require.False(t, m.active)

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	assert.True(t, m.active)
}

func TestUpdateEscDeactivatesSearch(t *testing.T) {
	m := New()
	m = m.SetActive(true)
	m.textInput.SetValue("search")

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	assert.False(t, m.active)
	assert.Empty(t, m.Value())
}

func TestUpdatePassesMsgToTextInputWhenActive(t *testing.T) {
	m := New()
	m = m.SetActive(true)

	// Simulate typing
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	assert.Equal(t, "a", m.Value())

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	assert.Equal(t, "ab", m.Value())
}

func TestUpdateIgnoresMsgWhenInactive(t *testing.T) {
	m := New()
	m.textInput.SetValue("existing")

	// These should be ignored since search is not active
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	assert.Equal(t, "existing", m.Value()) // Value unchanged
}

func TestViewWhenInactive(t *testing.T) {
	m := New()
	m.textInput.SetValue("search")

	view := m.View()
	assert.Empty(t, view) // Empty when inactive
}

func TestViewWhenActive(t *testing.T) {
	m := New()
	m = m.SetActive(true)
	m.textInput.SetValue("search")

	view := m.View()
	assert.NotEmpty(t, view) // Has content when active
	assert.Contains(t, view, "search")
}

func TestSearchFlowActivateTypeClear(t *testing.T) {
	m := New()
	assert.False(t, m.IsActive())

	// Activate with /
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	assert.True(t, m.IsActive())

	// Type some text
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	assert.Equal(t, "test", m.Value())

	// Deactivate with Esc
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	assert.False(t, m.IsActive())
	assert.Empty(t, m.Value())
}

func TestWidthPropagates(t *testing.T) {
	m := New()
	m = m.SetWidth(100)

	assert.Equal(t, 100, m.width)
	assert.Equal(t, 100, m.textInput.Width)

	m = m.SetWidth(50)
	assert.Equal(t, 50, m.width)
	assert.Equal(t, 50, m.textInput.Width)
}

func TestMultipleActivateDeactivateCycles(t *testing.T) {
	m := New()

	// First cycle
	m = m.SetActive(true)
	m.textInput.SetValue("first")
	m = m.SetActive(false)
	assert.Empty(t, m.Value())

	// Second cycle
	m = m.SetActive(true)
	m.textInput.SetValue("second")
	m = m.SetActive(false)
	assert.Empty(t, m.Value())
}
