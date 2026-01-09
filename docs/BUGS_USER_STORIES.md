# testls TUI Bugs - User Stories Template

Use these templates to create user stories/issues in your project management system.

---

## 🔴 CRITICAL BUG #1: Fix Enter Key Selection

**Title:** `Fix: Enter key doesn't select worktree in testls TUI`

**User Story:**
```
As a user of the gbm wt testls command,
I want to press Enter to select a worktree,
So that I can choose a worktree interactively without resorting to Ctrl+C.
```

**Current Behavior:**
- User presses Enter after navigating to a worktree
- TUI shows "enter select" in help text
- Nothing happens, TUI remains active

**Expected Behavior:**
- User presses Enter
- Selected worktree path is printed to stdout
- TUI exits cleanly
- Shell prompt returns

**Root Cause:**
The `testlsWrapperModel` in `cmd/service/worktree_testls.go` doesn't handle the `tui.SectionCompleteMsg` that is returned by the section when Enter is pressed.

**Acceptance Criteria:**
- [ ] Pressing Enter after selecting a worktree exits the TUI
- [ ] Selected worktree path is printed to stdout
- [ ] No error messages are shown
- [ ] Works consistently on all terminal sizes
- [ ] All existing tests pass

**Implementation Notes:**
- Modify `testlsWrapperModel.Update()` in `cmd/service/worktree_testls.go`
- Add case handling for `tui.SectionCompleteMsg`
- Call `tea.Quit()` when message is received

**Estimated Effort:** 15 minutes

---

## 🔴 CRITICAL BUG #2: Fix 'q' Key Exit

**Title:** `Fix: 'q' key doesn't exit testls TUI`

**User Story:**
```
As a user of the gbm wt testls command,
I want to press 'q' to quit the TUI,
So that I can gracefully exit without selecting a worktree.
```

**Current Behavior:**
- User presses 'q' (or Esc)
- TUI shows "q quit" in help text
- Nothing happens, TUI remains active
- Only Ctrl+C reliably exits

**Expected Behavior:**
- User presses 'q' or Esc
- TUI exits cleanly
- No worktree path is printed to stdout
- Shell prompt returns

**Root Cause:**
The `testlsWrapperModel` in `cmd/service/worktree_testls.go` doesn't handle the `tui.SectionCancelMsg` that is returned by the section when 'q' is pressed.

**Acceptance Criteria:**
- [ ] Pressing 'q' exits the TUI cleanly
- [ ] Pressing Esc exits the TUI cleanly
- [ ] No output is printed to stdout
- [ ] Works consistently on all terminal sizes
- [ ] All existing tests pass

**Implementation Notes:**
- Modify `testlsWrapperModel.Update()` in `cmd/service/worktree_testls.go`
- Add case handling for `tui.SectionCancelMsg`
- Call `tea.Quit()` when message is received
- Can be fixed in same PR as BUG #1

**Estimated Effort:** 15 minutes (combined with BUG #1)

---

## Bug #3: Add Message Timeout

**Title:** `Feature: Auto-clear action messages in testls TUI`

**User Story:**
```
As a user of the gbm wt testls command,
I want action success/error messages to automatically disappear after 2 seconds,
So that the help hints remain visible and the footer doesn't stay blocked.
```

**Current Behavior:**
- User performs action (pull, push, delete)
- Success/error message appears in footer, replacing help hints
- Message stays indefinitely until next action
- Help text is not visible, reducing discoverability

**Expected Behavior:**
- User performs action
- Message appears and is styled appropriately
- After 2 seconds, message automatically clears
- Help hints reappear

**Root Cause:**
The footer component has no timeout mechanism. Messages are conceptually "transient" but have no automatic clearing.

**Acceptance Criteria:**
- [ ] Action success/error messages appear immediately
- [ ] Messages clear automatically after 2 seconds
- [ ] Help hints are visible again after message clears
- [ ] Messages clear before the next action if user acts quickly
- [ ] All colors/styles are preserved during display
- [ ] All existing tests pass

**Implementation Notes:**
- Add `messageTimeoutMsg` type to signal message timeout
- Modify `section.Update()` to schedule timeout after setting message
- Use `tea.Tick()` or similar for timing
- Handle timeout message by calling `footer.ClearMessage()`
- Consider making timeout duration configurable

**Estimated Effort:** 30 minutes

---

## Bug #4: Fix Top Border Missing on Narrow Terminals

**Title:** `Fix: Table top border missing on narrow terminals`

**User Story:**
```
As a user with an 80-column terminal,
I want to see the complete table border including the top border,
So that the interface appears properly framed and not cut off.
```

**Current Behavior:**
- Terminal is 80 columns wide
- Table renders without top border (┌─┐)
- Only shows side borders (│) and bottom (└─┘)
- Appears visually incomplete/clipped

**Expected Behavior:**
- Table is fully bordered on all sides
- Top border (┌──┐) is visible
- Bottom border (└──┘) is visible
- Side borders (│) are visible throughout

**Root Cause:**
Lipgloss border rendering clips the top border when available height is insufficient. The section's height calculation doesn't account for the top border taking up space.

**Acceptance Criteria:**
- [ ] Top border displays on 80-column terminals
- [ ] All borders render correctly on terminals 60-120+ columns wide
- [ ] Minimum supported terminal size is documented (e.g., 80x20)
- [ ] No content is clipped or hidden
- [ ] All existing tests pass

**Implementation Notes:**
- Review `section.go` height calculation
- Review `table.go` border rendering
- Consider lipgloss border style options
- May need to adjust table height allocation
- Test on multiple terminal sizes: 60, 80, 100, 120, 160 columns

**Estimated Effort:** 45 minutes

---

## Bug #5: Improve Table Column Width Distribution

**Title:** `Improve: Table columns should fill terminal width on narrow terminals`

**User Story:**
```
As a user with a narrow terminal,
I want the table to fill the available width,
So that the layout looks balanced and makes better use of space.
```

**Current Behavior:**
- Terminal is 80 columns wide
- Table renders at ~64 characters wide
- ~16 columns of empty space on right side
- Layout appears off-balance

**Expected Behavior:**
- Table expands to fill available terminal width
- Columns grow proportionally to their importance
- Important columns (Name, Branch) get more space
- Layout appears balanced

**Root Cause:**
Multiple factors:
1. Hardcoded dimensions in testls command (120x30)
2. Limited MaxWidth for growing columns (max 50)
3. Only Branch column has Grow=true
4. Initial dimensions may not match actual terminal size

**Acceptance Criteria:**
- [ ] Table fills terminal width on 60-column terminals
- [ ] Table fills terminal width on 80-column terminals
- [ ] Table fills terminal width on 120-column terminals
- [ ] Column widths are responsive to terminal size
- [ ] Important columns (Name, Branch) expand first
- [ ] All columns maintain minimum readability
- [ ] All existing tests pass

**Implementation Notes:**
- Remove hardcoded 120x30 dimensions from testls command
- Increase or remove MaxWidth limits on Branch column
- Consider enabling Grow on Status column if space allows
- May need to dynamically hide low-priority columns on very narrow terminals
- Test width expansion: 60, 80, 100, 120, 160 columns

**Estimated Effort:** 30 minutes

---

## Summary for Project Planning

| Bug | Priority | Est. Time | Files | Status |
|-----|----------|-----------|-------|--------|
| #1 - Enter key | 🔴 CRITICAL | 15m | `worktree_testls.go` | Ready |
| #2 - 'q' exit | 🔴 CRITICAL | 15m | `worktree_testls.go` | Ready |
| #3 - Messages | 🟠 HIGH | 30m | `footer.go`, `section.go` | Ready |
| #4 - Top border | 🟡 MEDIUM | 45m | `table.go`, `section.go` | Ready |
| #5 - Column width | 🟡 MEDIUM | 30m | `worktree_testls.go`, `section.go` | Ready |

**Total Estimated Time:** ~2 hours

**Recommended Sequence:**
1. BUG #1 & #2 together (same file, same pattern) → 20 min
2. BUG #3 (message timeout) → 30 min
3. BUG #4 (top border) → 45 min  
4. BUG #5 (column width) → 30 min

---

## Testing Checklist

After implementing fixes, verify:

- [ ] `just test` passes all 34+ tests
- [ ] `just build` creates binary successfully
- [ ] `./gbm wt testls` runs without errors
- [ ] Test on 60-column terminal: top border visible, table fills width
- [ ] Test on 80-column terminal: all features work
- [ ] Test on 120-column terminal: all features work
- [ ] Press Enter: exits with output ✅ BUG #1
- [ ] Press 'q': exits without output ✅ BUG #2
- [ ] Pull action: message appears, clears after 2sec ✅ BUG #3
- [ ] Table shows with complete border ✅ BUG #4
- [ ] Table fills available width ✅ BUG #5

---

**Document Created:** Session 13 (Bug Investigation)
**Last Updated:** 2024-01-09
