package footer

import (
	"gbm/pkg/tui"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewFooter(t *testing.T) {
	tests := []struct {
		name     string
		helpText string
		theme    *tui.Theme
		expect   func(t *testing.T, m *Model)
	}{
		{
			name:     "with custom theme",
			helpText: "Help: ? for more",
			theme:    tui.DefaultTheme(),
			expect: func(t *testing.T, m *Model) {
				assert.Equal(t, "Help: ? for more", m.helpText)
				assert.Equal(t, "", m.message)
				assert.Equal(t, MessageInfo, m.msgStyle)
				assert.NotNil(t, m.theme)
			},
		},
		{
			name:     "with nil theme (defaults)",
			helpText: "Help: q to quit",
			theme:    nil,
			expect: func(t *testing.T, m *Model) {
				assert.Equal(t, "Help: q to quit", m.helpText)
				assert.NotNil(t, m.theme)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(tt.helpText, tt.theme)
			tt.expect(t, m)
		})
	}
}

func TestSetMessage(t *testing.T) {
	tests := []struct {
		name   string
		msg    string
		style  MessageStyle
		expect func(t *testing.T, m *Model)
	}{
		{
			name:  "success message",
			msg:   "Worktree pulled successfully",
			style: MessageSuccess,
			expect: func(t *testing.T, m *Model) {
				assert.Equal(t, "Worktree pulled successfully", m.message)
				assert.Equal(t, MessageSuccess, m.msgStyle)
			},
		},
		{
			name:  "error message",
			msg:   "Failed to pull worktree",
			style: MessageError,
			expect: func(t *testing.T, m *Model) {
				assert.Equal(t, "Failed to pull worktree", m.message)
				assert.Equal(t, MessageError, m.msgStyle)
			},
		},
		{
			name:  "info message",
			msg:   "Loading status...",
			style: MessageInfo,
			expect: func(t *testing.T, m *Model) {
				assert.Equal(t, "Loading status...", m.message)
				assert.Equal(t, MessageInfo, m.msgStyle)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New("Help", nil)
			m.SetMessage(tt.msg, tt.style)
			tt.expect(t, m)
		})
	}
}

func TestClearMessage(t *testing.T) {
	m := New("Help", nil)
	m.SetMessage("Test message", MessageSuccess)
	assert.Equal(t, "Test message", m.message)

	m.ClearMessage()
	assert.Equal(t, "", m.message)
}

func TestSetWidth(t *testing.T) {
	m := New("Help", nil)
	assert.Equal(t, 0, m.width)

	m.SetWidth(80)
	assert.Equal(t, 80, m.width)
}

func TestViewWithNoMessage(t *testing.T) {
	m := New("Help: q to quit", nil)
	view := m.View()
	assert.NotEmpty(t, view)
	assert.Contains(t, view, "Help: q to quit")
}

func TestViewWithMessage(t *testing.T) {
	m := New("Help", nil)
	m.SetMessage("Action completed", MessageSuccess)
	view := m.View()
	assert.NotEmpty(t, view)
	assert.Contains(t, view, "Action completed")
}

func TestViewClearsMessageDisplay(t *testing.T) {
	m := New("Help text", nil)
	m.SetMessage("Temporary message", MessageInfo)
	view1 := m.View()
	assert.Contains(t, view1, "Temporary message")

	m.ClearMessage()
	view2 := m.View()
	assert.Contains(t, view2, "Help text")
	assert.NotContains(t, view2, "Temporary message")
}

func TestInit(t *testing.T) {
	m := New("Help", nil)
	cmd := m.Init()
	assert.Nil(t, cmd)
}

func TestUpdate(t *testing.T) {
	m := New("Help", nil)
	updated, cmd := m.Update(nil)
	assert.Equal(t, m, updated)
	assert.Nil(t, cmd)
}

func TestMessageStyleVariants(t *testing.T) {
	tests := []struct {
		style MessageStyle
		name  string
	}{
		{MessageInfo, "Info"},
		{MessageSuccess, "Success"},
		{MessageError, "Error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New("Help", nil)
			m.SetMessage("Test", tt.style)
			view := m.View()
			assert.NotEmpty(t, view)
		})
	}
}
