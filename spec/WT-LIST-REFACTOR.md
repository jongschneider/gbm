# Worktree List TUI Refactor Specification

Refactor `gbm wt list` TUI to use async.Cell pattern from `testls` for responsive UI with spinner animations.

## Goals

1. Replace synchronous status loading with async.Cell pattern
2. Add spinner animations for all async operations
3. Maintain feature parity with current implementation
4. Enable concurrent operations on multiple rows
5. Remove `testls` command after validation

## Current State

**File:** `cmd/service/worktree_table.go` (~434 lines)

**Current behavior:**
- Synchronous `git fetch --all` at startup
- Parallel status loading via `sync.WaitGroup` (blocking init)
- Operations (pull/push/delete) execute synchronously
- Delete uses blocking `y/n` confirmation prompt
- Messages persist until next action

## Target State

### Architecture

```
worktreeTableModel
├── table.Model                          // Bubbles table
├── worktrees []git.Worktree             // Data source
├── trackedBranches map[string]bool      // Protected branches
├── asyncStatuses map[int]*async.Cell[string]    // Row → status cell
├── asyncOperations map[int]*async.Cell[string]  // Row → operation cell
├── operationStates map[int]operationState       // Row → operation metadata
├── confirmingDelete bool                // Modal state for delete confirmation
├── deleteTarget int                     // Row index pending delete
└── svc *Service                         // Git/config services
```

### Async Loading Pattern

1. **Init phase:**
   - Create `async.Cell[string]` for each worktree's status
   - Each cell's fetch function: `git fetch` for that branch, then `GetBranchStatus()`
   - Call `StartLoading()` on all cells (concurrent)
   - Table renders immediately with spinners in "Git Status" column

2. **Tick loop:**
   - `tea.Every(100ms)` sends `tickMsg`
   - All cells call `Tick()` to advance spinner animation
   - Table rows refresh to show updated spinner frames

3. **Completion:**
   - `async.CellLoadedMsg` triggers row update
   - Spinner replaced with status value (`✓`, `↑ 3`, `↓ 2`, etc.)

### Operations

| Key | Operation | Behavior |
|-----|-----------|----------|
| `l` | Pull | Start async pull, show spinner, display `[✓ pulled]` on success |
| `p` | Push | Blocked on tracked branches. Otherwise same as pull |
| `d` | Delete | Enter modal confirmation state |
| `y` | Confirm delete | (In modal) Start async delete |
| `n`/other | Cancel delete | (In modal) Exit confirmation, resume normal navigation |
| `enter`/`space` | Select | Output path to stdout, quit |
| `q`/`esc` | Quit | Exit TUI |

### Delete Confirmation Modal

When `d` is pressed:
1. Set `confirmingDelete = true`, `deleteTarget = cursor`
2. Show confirmation in help text: `"Delete <name>? (y/n)"`
3. Block all operations except `y`/`n`/navigation keys
4. `y` → start async delete operation
5. Any other key → cancel, return to normal state

### Tracked Branch Protection

Branches in `trackedBranches` map (from config) are protected:
- **Push:** Blocked (current behavior)
- **Delete:** Blocked (new requirement)
- Help text hides `p` option when on tracked branch
- Help text hides `d` option when on tracked branch

### Operation Result Display

After operation completes:
- Append result to Git Status column: `"✓ [✓ pulled]"`
- Auto-clear after 2 seconds via `tea.Tick` → `clearOperationMsg`
- Errors display same way: `"✓ [error: failed to pull]"`

### Concurrency

- Multiple operations can run simultaneously on different rows
- Each row has independent `asyncOperations[rowIdx]` cell
- User can navigate freely while operations are in progress
- No queuing or blocking between rows

### Row Reindexing on Delete

When delete completes:
1. Remove worktree from `worktrees` slice
2. Reindex all maps for rows > deleted index:
   - `asyncStatuses[i]` → `asyncStatuses[i-1]`
   - `asyncOperations[i]` → `asyncOperations[i-1]`
   - `operationStates[i]` → `operationStates[i-1]`
3. Adjust cursor if deleted row was last row
4. Clear operation state (no 2-second display for delete)

## Implementation Steps

### Phase 1: Add Async Infrastructure

1. Add fields to `worktreeTableModel`:
   - `asyncStatuses map[int]*async.Cell[string]`
   - `asyncOperations map[int]*async.Cell[string]`
   - `operationStates map[int]operationState`

2. Add tick loop in `Init()` and handle `tickMsg` in `Update()`

3. Refactor `updateTableRows()` to read from async cells

### Phase 2: Async Status Loading

1. Replace `sync.WaitGroup` loading with async.Cell per row
2. Create cells in `Init()`, call `StartLoading()`
3. Handle `async.CellLoadedMsg` to update display
4. Verify spinners animate correctly

### Phase 3: Async Operations

1. Refactor pull (`l`) to use async.Cell pattern
2. Refactor push (`p`) to use async.Cell pattern
3. Add operation result display with auto-clear
4. Test concurrent operations on multiple rows

### Phase 4: Delete Modal

1. Change delete (`d`) to enter modal confirmation state
2. Handle `y`/`n` keys in modal state
3. Refactor delete to use async.Cell pattern
4. Implement row reindexing after delete completes
5. Add tracked branch protection for delete

### Phase 5: Testing & Validation

1. Add teatest integration tests (see Testing section)
2. Manual validation via `validate-tmux-session` skill
3. Verify feature parity with current implementation
4. Remove `testls` command

## File Organization

Keep single file `worktree_table.go` unless it exceeds ~600 lines. The async pattern adds complexity but the operations are cohesive. If splitting becomes necessary:

- `worktree_table.go` - Model, Init, Update, View
- `worktree_table_ops.go` - Operation triggers, row reindexing helpers

## Testing

### Automated (teatest)

Create `worktree_table_test.go` with tests for:

1. **Initial loading** - Verify spinners appear, then resolve to status values
2. **Navigation** - Arrow keys move cursor correctly
3. **Pull operation** - `l` triggers pull, shows spinner, displays result
4. **Push operation** - `p` triggers push on ad-hoc, blocked on tracked
5. **Delete flow** - `d` enters modal, `y` confirms, `n` cancels
6. **Delete protection** - `d` blocked on tracked branches
7. **Concurrent operations** - Multiple rows can have active operations
8. **Auto-clear** - Results disappear after 2 seconds
9. **Selection** - `enter` outputs path and quits

### Manual Validation

```bash
# Install as gbm2
just install

# Test in dedicated test repo
# Use: validate-tmux-session ~/code/scratch/test/worktrees/TEST
```

Validation checklist:
- [ ] Table loads with spinners, then shows statuses
- [ ] Pull works on any worktree
- [ ] Push blocked on tracked branches (main, etc.)
- [ ] Delete shows confirmation prompt
- [ ] Delete blocked on tracked branches
- [ ] Results auto-clear after 2 seconds
- [ ] Multiple concurrent operations work
- [ ] Selection outputs path to stdout

## Migration

1. Implement refactor on feature branch
2. Run automated tests
3. Manual validation in test repo
4. PR review
5. Merge and remove `testls` command
6. Delete `cmd/service/worktree_testls.go`

## Dependencies

- `pkg/tui/async` - Cell and Eval abstractions (existing)
- `github.com/charmbracelet/bubbles/table` - Table component (existing)
- `github.com/charmbracelet/bubbles/spinner` - Spinner (via async.Cell)

## References

- Current implementation: `cmd/service/worktree_table.go`
- Async pattern reference: `cmd/service/worktree_testls.go`
- Async abstractions: `pkg/tui/async/cell.go`, `pkg/tui/async/eval.go`
- Bubble Tea best practices: `spec/BUBBLETEA.md`

## Decisions Log

| Question | Decision |
|----------|----------|
| Fetch strategy | Async per-row (fetch + status in one cell) |
| Delete on tracked branch | Hide `d` from help text |
| Additional operations | None (pull, push, delete only) |
