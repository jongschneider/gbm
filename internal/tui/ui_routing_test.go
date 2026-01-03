package tui

import (
	"testing"

	"gbm/internal/tui/components/section"
	tuicontext "gbm/internal/tui/context"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
)

// MockSection is a test implementation of the Section interface for testing routing.
type MockSection struct {
	id           int
	sectionType  string
	updateCalled bool
	lastMsg      tea.Msg
	ctxUpdateCnt int
}

func (m *MockSection) GetId() int {
	return m.id
}

func (m *MockSection) GetType() string {
	return m.sectionType
}

func (m *MockSection) Update(msg tea.Msg) tea.Cmd {
	m.updateCalled = true
	m.lastMsg = msg
	return nil
}

func (m *MockSection) View() string {
	return "mock"
}

func (m *MockSection) NumRows() int {
	return 0
}

func (m *MockSection) CurrRow() int {
	return 0
}

func (m *MockSection) NextRow()      {}
func (m *MockSection) PrevRow()      {}
func (m *MockSection) SelectRow(int) {}
func (m *MockSection) CurrRowData() interface{} {
	return nil
}

func (m *MockSection) SetIsSearching(bool) {}
func (m *MockSection) GetFilters() string {
	return ""
}
func (m *MockSection) SetFilters(string) {}

func (m *MockSection) UpdateProgramContext(*tuicontext.ProgramContext) {
	m.ctxUpdateCnt++
}

var _ section.Section = (*MockSection)(nil)

// TestRegisterSection verifies sections can be registered with the root model.
func TestRegisterSection(t *testing.T) {
	model := &Model{
		sections: make(map[int]section.Section),
	}

	mockSec := &MockSection{id: 1, sectionType: "test"}
	model.RegisterSection(mockSec)

	assert.Equal(t, 1, len(model.sections))
	assert.Equal(t, mockSec, model.sections[1])
}

// TestRegisterMultipleSections verifies multiple sections can be registered.
func TestRegisterMultipleSections(t *testing.T) {
	model := &Model{
		sections: make(map[int]section.Section),
	}

	sec1 := &MockSection{id: 1, sectionType: "worktrees"}
	sec2 := &MockSection{id: 2, sectionType: "branches"}
	sec3 := &MockSection{id: 3, sectionType: "tags"}

	model.RegisterSection(sec1)
	model.RegisterSection(sec2)
	model.RegisterSection(sec3)

	assert.Equal(t, 3, len(model.sections))
	assert.Equal(t, sec1, model.sections[1])
	assert.Equal(t, sec2, model.sections[2])
	assert.Equal(t, sec3, model.sections[3])
}

// TestHandleSectionMsg routes message to correct section.
func TestHandleSectionMsg(t *testing.T) {
	model := &Model{
		sections: make(map[int]section.Section),
		ctx:      &tuicontext.ProgramContext{},
	}

	mockSec := &MockSection{id: 1, sectionType: "test"}
	model.RegisterSection(mockSec)

	testMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")}
	sectionMsg := section.SectionMsg{
		SectionId: 1,
		Msg:       testMsg,
	}

	resultModel, cmd := model.HandleSectionMsg(sectionMsg)

	resultM := resultModel.(*Model)
	assert.Equal(t, 1, len(resultM.sections))
	assert.Nil(t, cmd)
	assert.True(t, mockSec.updateCalled)
	assert.Equal(t, testMsg, mockSec.lastMsg)
}

// TestHandleSectionMsg_UnknownSection ignores messages for unregistered sections.
func TestHandleSectionMsg_UnknownSection(t *testing.T) {
	model := &Model{
		sections: make(map[int]section.Section),
		ctx:      &tuicontext.ProgramContext{},
	}

	mockSec := &MockSection{id: 1, sectionType: "test"}
	model.RegisterSection(mockSec)

	// Send message to section ID 99 (not registered)
	testMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")}
	sectionMsg := section.SectionMsg{
		SectionId: 99,
		Msg:       testMsg,
	}

	resultModel, cmd := model.HandleSectionMsg(sectionMsg)

	resultM := resultModel.(*Model)
	assert.Equal(t, 1, len(resultM.sections))
	assert.Nil(t, cmd)
	assert.False(t, mockSec.updateCalled) // Original section not called
}

// TestHandleSectionMsg_UpdatesContext verifies context is propagated to section.
func TestHandleSectionMsg_UpdatesContext(t *testing.T) {
	model := &Model{
		sections: make(map[int]section.Section),
		ctx: &tuicontext.ProgramContext{
			ScreenWidth:       100,
			ScreenHeight:      40,
			MainContentWidth:  100,
			MainContentHeight: 35,
		},
	}

	mockSec := &MockSection{id: 1, sectionType: "test"}
	model.RegisterSection(mockSec)

	testMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")}
	sectionMsg := section.SectionMsg{
		SectionId: 1,
		Msg:       testMsg,
	}

	_, _ = model.HandleSectionMsg(sectionMsg)

	// Verify context update was called
	assert.Equal(t, 1, mockSec.ctxUpdateCnt)
}

// TestUpdate_RoutesWindowSizeToAllSections verifies resize is propagated to all registered sections.
func TestUpdate_RoutesWindowSizeToAllSections(t *testing.T) {
	model := Model{
		sections: make(map[int]section.Section),
		ctx: &tuicontext.ProgramContext{
			ScreenWidth:       80,
			ScreenHeight:      24,
			MainContentWidth:  80,
			MainContentHeight: 21,
		},
	}

	sec1 := &MockSection{id: 1, sectionType: "worktrees"}
	sec2 := &MockSection{id: 2, sectionType: "branches"}
	model.RegisterSection(sec1)
	model.RegisterSection(sec2)

	windowMsg := tea.WindowSizeMsg{Width: 120, Height: 40}

	resultModel, _ := model.Update(windowMsg)
	m := resultModel.(Model)

	// Verify context was updated
	assert.Equal(t, 120, m.ctx.ScreenWidth)
	assert.Equal(t, 40, m.ctx.ScreenHeight)
	assert.Equal(t, 120, m.ctx.MainContentWidth)
	assert.Equal(t, 37, m.ctx.MainContentHeight) // 40 - 3

	// Verify both sections got context updates
	assert.Equal(t, 1, sec1.ctxUpdateCnt)
	assert.Equal(t, 1, sec2.ctxUpdateCnt)
}

// TestUpdate_SectionMsg routes through root Update method.
func TestUpdate_SectionMsg(t *testing.T) {
	model := Model{
		sections: make(map[int]section.Section),
		ctx:      &tuicontext.ProgramContext{},
	}

	mockSec := &MockSection{id: 1, sectionType: "test"}
	model.RegisterSection(mockSec)

	testMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")}
	sectionMsg := section.SectionMsg{
		SectionId: 1,
		Msg:       testMsg,
	}

	resultModel, _ := model.Update(sectionMsg)
	m := resultModel.(Model)

	assert.True(t, mockSec.updateCalled)
	assert.Equal(t, testMsg, mockSec.lastMsg)
	// Model should still be valid
	assert.Equal(t, 1, len(m.sections))
}

// TestRegisterSection_ReplaceExisting replaces previous section with same ID.
func TestRegisterSection_ReplaceExisting(t *testing.T) {
	model := &Model{
		sections: make(map[int]section.Section),
	}

	sec1 := &MockSection{id: 1, sectionType: "old"}
	sec2 := &MockSection{id: 1, sectionType: "new"}

	model.RegisterSection(sec1)
	assert.Equal(t, "old", model.sections[1].GetType())

	model.RegisterSection(sec2)
	assert.Equal(t, 1, len(model.sections))
	assert.Equal(t, "new", model.sections[1].GetType())
}

// TestHandleSectionMsg_MultipleMessagesInSequence verifies sections can handle multiple messages.
func TestHandleSectionMsg_MultipleMessagesInSequence(t *testing.T) {
	model := &Model{
		sections: make(map[int]section.Section),
		ctx:      &tuicontext.ProgramContext{},
	}

	mockSec := &MockSection{id: 1, sectionType: "test"}
	model.RegisterSection(mockSec)

	// Send first message
	msg1 := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")}
	sectionMsg1 := section.SectionMsg{SectionId: 1, Msg: msg1}
	_, _ = model.HandleSectionMsg(sectionMsg1)

	assert.True(t, mockSec.updateCalled)
	assert.Equal(t, msg1, mockSec.lastMsg)

	// Reset and send second message
	mockSec.updateCalled = false
	mockSec.lastMsg = nil

	msg2 := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")}
	sectionMsg2 := section.SectionMsg{SectionId: 1, Msg: msg2}
	_, _ = model.HandleSectionMsg(sectionMsg2)

	assert.True(t, mockSec.updateCalled)
	assert.Equal(t, msg2, mockSec.lastMsg)
}

// TestHandleSectionMsg_DifferentSections routes to correct sections independently.
func TestHandleSectionMsg_DifferentSections(t *testing.T) {
	model := &Model{
		sections: make(map[int]section.Section),
		ctx:      &tuicontext.ProgramContext{},
	}

	sec1 := &MockSection{id: 1, sectionType: "worktrees"}
	sec2 := &MockSection{id: 2, sectionType: "branches"}
	model.RegisterSection(sec1)
	model.RegisterSection(sec2)

	// Send message to section 1
	msg1 := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")}
	sectionMsg1 := section.SectionMsg{SectionId: 1, Msg: msg1}
	_, _ = model.HandleSectionMsg(sectionMsg1)

	assert.True(t, sec1.updateCalled)
	assert.False(t, sec2.updateCalled)

	// Send message to section 2
	msg2 := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("b")}
	sectionMsg2 := section.SectionMsg{SectionId: 2, Msg: msg2}
	_, _ = model.HandleSectionMsg(sectionMsg2)

	assert.True(t, sec2.updateCalled)
	assert.Equal(t, msg2, sec2.lastMsg)
	assert.Equal(t, msg1, sec1.lastMsg) // sec1 still has original message
}

// TestEmptyModel_NoSections verifies model works with no registered sections.
func TestEmptyModel_NoSections(t *testing.T) {
	model := Model{
		sections: make(map[int]section.Section),
		ctx:      &tuicontext.ProgramContext{},
	}

	// Should not panic with window resize on empty sections
	windowMsg := tea.WindowSizeMsg{Width: 100, Height: 30}
	resultModel, _ := model.Update(windowMsg)

	m := resultModel.(Model)
	assert.Equal(t, 0, len(m.sections))
	assert.Equal(t, 100, m.ctx.ScreenWidth)
	assert.Equal(t, 30, m.ctx.ScreenHeight)
}

// TestSectionMsg type compatibility.
func TestSectionMsg_Type(t *testing.T) {
	msg := section.SectionMsg{
		SectionId: 5,
		Msg:       tea.KeyMsg{Type: tea.KeyRunes},
	}

	// Verify SectionMsg implements tea.Msg interface
	var _ tea.Msg = msg
	assert.NotNil(t, msg)
}
