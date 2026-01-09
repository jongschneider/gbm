# testls TUI Bug Analysis and Solutions

## Overview
The `gbm wt testls` command has 5 identified issues that affect the user experience. This document outlines each issue, its root cause, and proposed solutions.

---

## Bug #1: Top Border Missing on Small Terminal Widths

### Issue
When the terminal is 80 columns wide or less, the top border of the table is not rendered. The table only shows side borders (│) and bottom border (└─┘), but the top border is missing.

### Observation
- **With 80-column terminal**: Top border missing, table starts directly with "│ Branch..." header
- **With 120-column terminal**: Top border correctly displayed (┌──┐)
- The table appears to be scrolled off the top of the viewport

### Root Cause
The issue is in [section.go:428-430](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/pkg/tui/sections/worktree/section.go#L428-L430):
```go
// View implements the Section interface.
func (m *Model) View() string {
	if m.width == 0 {
		return ""
	}
```

The section's `View()` method doesn't explicitly handle initial dimensions. The `WithHeight()` method reserves space for the footer (line 488), but with default dimensions on the narrow terminal, the calculation may not be accounting for the top border.

The table component renders with a border style in [table.go:176-182](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/pkg/tui/components/table/table.go#L176-L182), but lipgloss border rendering may clip the top when the available height is insufficient.

### Potential Solutions

**Option A: Explicit Height Management**
- In `section.go`, ensure `withHeight()` reserves sufficient space for:
  - Top border (1 line)
  - Header row (1 line)
  - Data rows (m.height - 2)
  - Bottom border (1 line)
- Verify lipgloss border rendering respects these constraints
- Document the minimum terminal dimensions (e.g., 80x20)

**Option B: Dynamic Border Hiding**
- Detect if the available height is less than a minimum threshold (e.g., 15 lines)
- Use lipgloss `BorderStyle()` to switch to `lipgloss.NoBorder()` on narrow terminals
- Alternatively, render a minimal border (side borders only) on constrained terminals

**Option C: ScrollableView (Future Enhancement)**
- Make the table independently scrollable within its allocated space
- Implement vertical scrolling for the table content
- This would require integration with bubbles/table's existing scroll capabilities

### Files to Modify
1. [pkg/tui/sections/worktree/section.go](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/pkg/tui/sections/worktree/section.go) - Height calculation
2. [pkg/tui/components/table/table.go](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/pkg/tui/components/table/table.go) - Border rendering logic

---

## Bug #2: Enter Key Doesn't Trigger Selection

### Issue
Pressing Enter to select a worktree does not work. The hint text says "enter select" but the key is unresponsive. The only reliable way to select is to use Ctrl+C (which currently exits without selecting).

### Observation
- Press Enter: No effect, TUI remains in selection mode
- Navigate with arrow keys: Works correctly
- Press q: Exit works correctly (no output)
- Press l: Pull works correctly
- Press d: Delete confirmation works correctly

### Root Cause
The problem is in [section.go:243-251](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/pkg/tui/sections/worktree/section.go#L243-L251):

```go
// Select: enter or space
case "enter", " ":
	if row := m.table.SelectedRow(); row != nil {
		if wt, ok := row.Data.(*WorktreeRow); ok {
			m.selectedPath = wt.Path
		}
	}
	return m, func() tea.Msg {
		return tui.SectionCompleteMsg{Result: m.selectedPath}
	}
```

The code correctly returns `SectionCompleteMsg`, but the wrapper model in [cmd/service/worktree_testls.go:32-36](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/cmd/service/worktree_testls.go#L32-L36) doesn't handle this message:

```go
// Update delegates to the wrapped section and converts return type.
func (m *testlsWrapperModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	updatedSection, cmd := m.section.Update(msg)
	m.section = updatedSection
	return m, cmd
}
```

When `SectionCompleteMsg` is returned by the section, it's not being processed by the wrapper. The wrapper just continues running without exiting the program.

### Potential Solutions

**Option A: Handle SectionCompleteMsg in Wrapper (Recommended)**
- Modify `testlsWrapperModel.Update()` to check if `SectionCompleteMsg` was returned
- If `SectionCompleteMsg` is received, call `tea.Quit()` to exit the program
- Store the selected path from the message so it can be retrieved after exit

**Option B: Create Generic Section Handler**
- Extract the message handling logic into a reusable function
- Create a higher-level wrapper that works with any `Section` implementation
- This would benefit future TUI features that use the Section interface

**Option C: Add Channel-Based Communication**
- Use a Go channel to signal completion from the section to the wrapper
- The wrapper can listen on the channel and call `tea.Quit()` when signaled
- This decouples the wrapper from specific message types

### Files to Modify
1. [cmd/service/worktree_testls.go](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/cmd/service/worktree_testls.go) - `testlsWrapperModel.Update()` method

---

## Bug #3: Action Messages Block Footer Hints

### Issue
When an action is performed (pull, push, delete), the success/error message appears in the footer, replacing the help hints. The message does not automatically clear after a timeout, so the footer remains blocked indefinitely until the next action is performed.

### Observation
1. Press "l" to pull → "Pull successful" appears in footer
2. Help hints "↑↓ navigate | enter select..." are not visible
3. Waiting multiple seconds: Message persists
4. Pressing another key or action: Message is replaced (not cleared before next message)

### Root Cause
The footer component in [pkg/tui/components/footer/footer.go:43-52](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/pkg/tui/components/footer/footer.go#L43-L52) has:

```go
// SetMessage sets a transient message with the given style.
func (m *Model) SetMessage(msg string, style MessageStyle) {
	m.message = msg
	m.msgStyle = style
}

// ClearMessage clears the current message.
func (m *Model) ClearMessage() {
	m.message = ""
}
```

The footer can set and clear messages, but there's no timeout mechanism. Messages are "transient" only in concept, not in implementation.

The action handlers in [section.go:353-420](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/pkg/tui/sections/worktree/section.go#L353-L420) set a message but never schedule a clear:

```go
case PullCompleteMsg:
	// ...
	m.footer.SetMessage("Pull successful", footer.MessageSuccess)
	// ... (no timeout or scheduled clear)
```

### Potential Solutions

**Option A: Timed Message Clearing (Recommended)**
- Create a `MessageTimeout` message type that fires after a delay
- When `SetMessage()` is called, schedule a `tea.Tick()` or `time.After()` command
- After the timeout (e.g., 2-3 seconds), automatically clear the message by sending `MessageTimeout`
- Handle `MessageTimeout` in `section.Update()` to call `m.footer.ClearMessage()`
- This requires the footer component to track its own timeout state

**Option B: Lightweight Timer in Section**
- Create a simple timer in the `Model` that counts down render frames
- When a message is set, initialize the timer
- In each `Update()`, decrement the counter
- When counter reaches 0, call `ClearMessage()`
- This is simpler but uses polling instead of event-driven timers

**Option C: Immediate Replacement with Delayed Clear**
- When a new action is performed, immediately replace the old message
- Schedule the clear for the new message
- Users see fresh feedback immediately, then the hints return after 2-3 seconds
- Prevents footer from appearing "stuck"

**Option D: Non-blocking Message Style**
- Show messages above or below the footer in a separate line
- Keep the help hints visible at all times
- This requires restructuring the layout to accommodate messages separately
- May improve overall UX by not hiding help text

### Files to Modify
1. [pkg/tui/components/footer/footer.go](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/pkg/tui/components/footer/footer.go) - Add timeout mechanism
2. [pkg/tui/sections/worktree/section.go](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/pkg/tui/sections/worktree/section.go) - Handle message timeout, add message clearing
3. Potentially add new message type(s) for timeout handling

---

## Bug #4: 'q' Key Doesn't Exit Cleanly

### Issue
Pressing "q" to quit doesn't exit the TUI. The program continues running and doesn't return control to the shell. Ctrl+C is required to force exit.

### Observation
- Press "q": TUI remains active, no visible effect
- Press Ctrl+C: Program exits immediately
- The Exit functionality (lines 235-238 in section.go) should work but doesn't

### Root Cause
Similar to Bug #2, the root cause is in [cmd/service/worktree_testls.go:32-36](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/cmd/service/worktree_testls.go#L32-L36).

When the user presses "q", the section returns `SectionCancelMsg`:
```go
case "q", "esc":
	return m, func() tea.Msg {
		return tui.SectionCancelMsg{}
	}
```

However, the wrapper model doesn't handle `SectionCancelMsg`. It just ignores the message and continues running. The message is sent to `tea.NewProgram()` but without handling, the program loops indefinitely.

### Potential Solutions

**Option A: Handle SectionCancelMsg in Wrapper (Recommended)**
- Modify `testlsWrapperModel.Update()` to detect `SectionCancelMsg`
- When received, call `tea.Quit()` to exit the program
- Return with no selection (empty string or nil result)

**Option B: Return tea.Quit Directly from Section**
- Modify the section's `Update()` to return `tea.Quit()` instead of `SectionCancelMsg`
- This requires changing the `Section` interface signature or creating an exception
- Less clean but more direct

**Option C: Generic Message Routing**
- Create a message router that handles all section completion/cancellation messages
- Apply it consistently across all section implementations
- This provides a reusable pattern for future sections

### Files to Modify
1. [cmd/service/worktree_testls.go](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/cmd/service/worktree_testls.go) - `testlsWrapperModel.Update()` method

---

## Bug #5: Table Width Fixed, Not Filling Terminal Width

### Issue
The table doesn't expand to fill the available terminal width. With an 80-column terminal, the table renders at approximately 64 characters wide, leaving 16 columns of empty space on the right. The table should expand to use the full width.

### Observation
- **80-column terminal**: Table width ≈ 64 chars, empty space on right
- **120-column terminal**: Table width ≈ 96 chars, uses available space better
- Column widths expand when there's more room, but don't fill the terminal width completely
- The table appears "squeezed" on narrow terminals

### Root Cause
The issue is in how the wrapper passes dimensions to the section in [cmd/service/worktree_testls.go:120-123](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/cmd/service/worktree_testls.go#L120-L123):

```go
// Create TUI context with mock service
ctx := tui.NewContext().
	WithDimensions(120, 30).  // HARDCODED 120x30!
	WithTheme(tui.DefaultTheme()).
	WithGitService(mockGit)
```

The dimensions are hardcoded to 120x30, which is larger than the actual terminal size. When `tea.NewProgram()` sends `WindowSizeMsg`, it should override these, but there may be a race condition or initialization issue.

However, even with correct dimensions, the table's column width computation in [table.go:213-280](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/pkg/tui/components/table/table.go#L213-L280) might not distribute space optimally.

Let me examine the column configuration in [section.go:66-100](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/pkg/tui/sections/worktree/section.go#L66-L100):

```go
columns := []table.Column{
	{Title: "Name", Width: 20, MinWidth: 10, MaxWidth: 30, Grow: false, Priority: 0},
	{Title: "Branch", Width: 30, MinWidth: 15, MaxWidth: 50, Grow: true, Priority: 1},
	{Title: "Kind", Width: 8, MinWidth: 6, MaxWidth: 10, Grow: false, Priority: 3},
	{Title: "Status", Width: 12, MinWidth: 8, MaxWidth: 20, Grow: false, Priority: 2},
}
```

Only the "Branch" column has `Grow: true`, but its `MaxWidth: 50` limits expansion. Other columns don't grow.

### Potential Solutions

**Option A: Increase MaxWidth for Grow Columns (Quick Fix)**
- Set "Branch" column `MaxWidth: 0` (unlimited) to allow full expansion
- Adjust other columns' `MaxWidth` values upward
- This is the simplest immediate fix

**Option B: Add Responsive Column Configuration (Better)**
- Create a percentage-based column sizing option (e.g., `GrowPercent: 50` for 50% of available space)
- Modify `computeColumnWidths()` to handle percentage-based allocation
- This gives more control over how space is distributed

**Option C: Reduce Static Column Widths**
- Lower the base `Width` for non-growing columns
- Let the "Branch" column consume more of the available space
- Example:
  ```go
  Name: Width 15 → MaxWidth 20
  Kind: Width 6 → MaxWidth 8 (already small)
  Status: Width 10 → MaxWidth 15
  Branch: MaxWidth 0 (unlimited)
  ```

**Option D: Dynamic Column Hiding Strategy**
- On narrow terminals (< 90 chars), hide non-essential columns
- Show only Name, Branch, and Status
- On wider terminals, show all columns
- Requires priority-based visibility logic

### Files to Modify
1. [cmd/service/worktree_testls.go](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/cmd/service/worktree_testls.go) - Remove hardcoded dimensions or initialize from actual terminal size
2. [pkg/tui/sections/worktree/section.go](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/pkg/tui/sections/worktree/section.go) - Adjust column MaxWidth values
3. Optionally [pkg/tui/components/table/table.go](file:///Users/jschneider/code/scratch/gbm/worktrees/play_tui/pkg/tui/components/table/table.go) - Enhance `computeColumnWidths()` for better space distribution

---

## Priority for Fixing

### Critical (Blocking Usability)
1. **Bug #2**: Enter doesn't select → Users can't actually use the TUI to select a worktree
2. **Bug #4**: q doesn't exit → Users can't gracefully quit

### Important (Degrade UX)
3. **Bug #3**: Messages block hints → Users lose navigation context
4. **Bug #1**: Top border missing → Visual confusion on narrow terminals
5. **Bug #5**: Table width fixed → UI looks unpolished on narrow terminals

### Suggested Implementation Order
1. Fix Bug #2 and #4 together (same root cause, same file)
2. Fix Bug #3 (message timeout)
3. Fix Bug #1 (height calculation)
4. Fix Bug #5 (column widths)

---

## Testing Strategy

### Test Environment
Use the interactive-tmux-session skill to create a fixed-size terminal:
```bash
tmux new-session -d -s "test_80" -x 80 -y 24
tmux new-session -d -s "test_120" -x 120 -y 30
```

### Test Cases
For each bug:
1. Launch testls with `gbm wt testls`
2. Perform the action described
3. Observe the issue
4. Confirm fix resolves it without side effects

### Regression Testing
- After each fix, run the full test suite: `just test`
- Verify all 34+ tests still pass
- Run manual TUI testing with different terminal sizes

---

## Related Documentation
- Bubble Tea: https://github.com/charmbracelet/bubbletea
- Lipgloss: https://github.com/charmbracelet/lipgloss
- Bubbles/Table: https://github.com/charmbracelet/bubbles/tree/master/table
