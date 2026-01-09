# testls Bug Fix Reference

This directory contains analysis and documentation for investigating 5 bugs in the `gbm wt testls` command.

## Quick Reference

### 📄 Main Analysis Document
- **[testls-bugs-analysis.md](testls-bugs-analysis.md)** - Complete bug analysis with root causes and solutions (360 lines)

### 📊 Bug Summary

| Bug | Severity | Root Cause | Primary File |
|-----|----------|-----------|--------------|
| Top border missing | Medium | Border rendering with insufficient height | `table.go`, `section.go` |
| Enter doesn't select | 🔴 CRITICAL | Wrapper doesn't handle `SectionCompleteMsg` | `worktree_testls.go` |
| Messages block hints | High | No timeout for transient messages | `footer.go`, `section.go` |
| 'q' doesn't exit | 🔴 CRITICAL | Wrapper doesn't handle `SectionCancelMsg` | `worktree_testls.go` |
| Table width fixed | Low | Hardcoded dims, low MaxWidth, no Grow | `worktree_testls.go`, `section.go` |

### 🎯 Fix Priority

**Phase 1 (CRITICAL)** - Bugs #2 & #4
- Same root cause in `worktree_testls.go`
- Blocks TUI from being usable
- ~20 lines to fix

**Phase 2 (HIGH)** - Bug #3
- Message timeout mechanism
- Improves UX significantly
- ~30 lines to add

**Phase 3 (MEDIUM)** - Bugs #1 & #5
- Visual polish on narrow terminals
- Non-blocking but improve appearance
- ~40 lines to adjust

## Implementation Guide

Each bug has **3 potential solutions** documented in the main analysis:
- **Option A** - Usually the recommended approach
- **Option B** - Alternative with different trade-offs
- **Option C** - Future enhancement or comprehensive solution

### Testing Strategy

```bash
# Create fixed-size test terminals
tmux new-session -d -s "test_80" -x 80 -y 24
tmux new-session -d -s "test_120" -x 120 -y 30

# Test each bug scenario
./gbm wt testls  # Test in 80-col terminal
./gbm wt testls --delay 500  # Test with delay for message visibility

# Verify fixes with test suite
just test
```

## Files Referenced in Analysis

### Primary Files to Modify
1. `cmd/service/worktree_testls.go` - Wrapper model for Bugs #2, #4, #5
2. `pkg/tui/sections/worktree/section.go` - Section logic for Bugs #1, #3, #5
3. `pkg/tui/components/footer/footer.go` - Message handling for Bug #3
4. `pkg/tui/components/table/table.go` - Border/width rendering for Bugs #1, #5

### Related Test Files
- `pkg/tui/sections/worktree/section_test.go` - Update tests for section changes
- `internal/testing/mock_git.go` - May need updates for test scenarios

## Code Snippets for Quick Reference

### Bug #2 & #4: Wrapper Message Handling
**Current (broken):**
```go
func (m *testlsWrapperModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	updatedSection, cmd := m.section.Update(msg)
	m.section = updatedSection
	return m, cmd  // ❌ Ignores SectionCompleteMsg and SectionCancelMsg
}
```

**Need to add:**
```go
case tui.SectionCompleteMsg:
	return m, tea.Quit
case tui.SectionCancelMsg:
	return m, tea.Quit
```

### Bug #3: Message Timeout
**Current (persistent):**
```go
m.footer.SetMessage("Pull successful", footer.MessageSuccess)
// Message stays until next action
```

**Solution approach:**
```go
m.footer.SetMessage("Pull successful", footer.MessageSuccess)
return m, tea.Tick(2*time.Second, func(t time.Time) tea.Msg {
	return messageTimeoutMsg{}  // New message type
})
```

### Bug #5: Column MaxWidth
**Current (limited):**
```go
{Title: "Branch", Width: 30, MaxWidth: 50, Grow: true}
```

**Fix:**
```go
{Title: "Branch", Width: 30, MaxWidth: 0, Grow: true}  // 0 = unlimited
```

---

**Last Updated:** Session 13 (Bug Investigation)
**Status:** Analysis Complete - Ready for Implementation
