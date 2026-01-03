# GBM TUI Refactor Progress

**Goal:** Modernize TUI architecture using gh-dash patterns  
**Status:** In Progress  
**Last Updated:** 2026-01-03

## Overview

Refactoring the TUI from monolithic files (`cmd/service/worktree_*.go`) to a component-based architecture in `internal/tui/`.

**Original Structure:**
- `cmd/service/worktree_tui.go` - Main TUI model
- `cmd/service/worktree_fsm.go` - FSM for state management
- `cmd/service/worktree_table.go` - Table rendering
- `cmd/service/worktree_helpers.go` - Helper functions
- `cmd/service/worktree_validators.go` - Input validation

**Target Structure:**
```
internal/tui/
├── context/          # Core context and task management
├── components/       # Reusable TUI components
│   ├── table/       # Table component
│   ├── search/      # Search input component
│   └── footer/      # Footer/status component
└── models/          # View models
```

---

## Phase 1: Foundation ✅ COMPLETE

Core infrastructure for task management and context.

### Task 1: Create ProgramContext ✅ 2026-01-03

**File:** `internal/tui/context/context.go`

**What was done:**
- ✅ Created `ProgramContext` struct with all required fields
- ✅ Services: GitService, JiraService
- ✅ Dimensions: ScreenWidth, ScreenHeight, MainContentWidth, MainContentHeight
- ✅ State: RepoRoot, Error
- ✅ Config support
- ✅ Constructor `NewProgramContext()` with sensible defaults
- ✅ Compiles without errors

**Status:** Ready for use

---

### Task 2: Create Task Types ✅ 2026-01-03

**File:** `internal/tui/context/task.go`

**What was done:**
- ✅ Defined `Task` struct with all fields: Id, StartText, FinishedText, State, Error, StartTime, FinishedTime
- ✅ Created `State` enum: TaskStart, TaskFinished, TaskError
- ✅ Defined message types: TaskStartMsg, TaskFinishedMsg, TaskErrorMsg
- ✅ All messages implement tea.Msg interface
- ✅ No TUI dependencies (pure data structures)

**Status:** Ready for use

---

### Task 3: Add Task Spinner to Root Model ✅ 2026-01-03

**File:** `cmd/service/fsm_tui_model.go`

**What was done:**
- ✅ Added fields to FSMModel: taskSpinner, tasks map, programCtx
- ✅ Initialized spinner (Dot style) in NewFSMModel()
- ✅ Modified Init() to batch spinner tick with state initialization
- ✅ Added task message handlers in Update():
  - TaskStartMsg: adds task to map, starts spinner
  - TaskFinishedMsg: removes task, stores error if failed
  - spinner.TickMsg: updates animation
- ✅ Updated View() to show spinner when tasks active
- ✅ Error display in footer
- ✅ Fixed import cycles (Config as interface{})
- ✅ Binary compiles successfully

**Status:** Ready for Task 4+

---

## Phase 2: Components ✅ IN PROGRESS

Extracting reusable components into `internal/tui/components/`.

### Task 10: Create Table Component ✅ 2026-01-03

**Files:** `internal/tui/components/table/table.go`, `table_test.go`

**What was done:**
- ✅ Created generic, reusable Table component
- ✅ `Column` struct with Title, Width, Grow fields
- ✅ `Row` type as []string
- ✅ `Model` struct with complete state
- ✅ Navigation methods: NextRow, PrevRow, PageDown, PageUp, Home, End
- ✅ Dynamic sizing: SetDimensions()
- ✅ View() rendering with proper scrolling and highlighting
- ✅ Cell formatting: truncation, padding
- ✅ Selection and data retrieval: SelectedRowData(), CurrRow()
- ✅ Customizable styles: SetStyles()

**Testing:** 26 tests, all passing
- Initialization and setup
- Row/column management
- Navigation (next, prev, page, home, end)
- Selection and data retrieval
- Scrolling and viewport management
- Cell formatting
- Edge cases

**Status:** Ready for use by worktrees list, PR list, etc.

---

### Task 11: Add Search Component ✅ 2026-01-03

**Files:** `internal/tui/components/search/search.go`, `search_test.go`

**What was done:**
- ✅ Created search input component using bubbles/textinput
- ✅ `New()` constructor with sensible defaults
- ✅ Update() handles key events:
  - `/` activates search (focus)
  - `ESC` deactivates, clears, blurs
  - Text input passes through to textinput model
- ✅ Methods: Value(), IsActive(), SetActive(), SetWidth(), Clear(), Reset()
- ✅ View() returns empty string when inactive (doesn't render)
- ✅ When active: renders textinput with placeholder

**Testing:** 15 tests, all passing
- Initialization and defaults
- Value retrieval and manipulation
- Active/inactive state transitions
- Width management
- Clear and reset operations
- Key event handling
- Complete workflows

**Status:** Ready for integration with table for filtering

---

### Task 12: Add Footer Component ✅ 2026-01-03

**Files:** `internal/tui/components/footer/footer.go`, `footer_test.go`

**What was done:**
- ✅ Created Footer component
- ✅ Task spinner with animation
- ✅ Task lifecycle: AddTask(), RemoveTask(), HasActiveTasks()
- ✅ Thread-safe task management using sync.RWMutex
- ✅ Priority-based View() rendering:
  1. Error message (highest priority)
  2. Task spinner with text
  3. Help hints (default/idle)
- ✅ Customizable styles (error in red, task in cyan, help in dim)
- ✅ Support for displaying multiple concurrent tasks

**Status:** Ready for integration

---

## Phase 3: Features 🚀 IN PROGRESS

Integrating components into the TUI and adding enhancements.

**Current Focus:** Section routing and message dispatch infrastructure

### Task 13: Message-Based Section Routing ✅ 2026-01-03

**Files:** `internal/tui/ui.go`, `internal/tui/ui_routing_test.go`

**What was done:**
- ✅ Added `sections map[int]section.Section` to root Model for managing registered sections
- ✅ Implemented `RegisterSection(s section.Section)` to register sections with root model
- ✅ Implemented `HandleSectionMsg(msg section.SectionMsg)` for routing section messages
- ✅ Updated `Update()` to:
  - Route `section.SectionMsg` to registered sections
  - Propagate window resize events to all registered sections via `UpdateProgramContext()`
- ✅ Created comprehensive test suite: 12 tests covering:
  - Section registration (single and multiple)
  - Message routing to correct sections
  - Handling unknown section IDs (ignored gracefully)
  - Context propagation on resize
  - Message routing through Update() method
  - Section replacement
  - Multiple sequential messages
  - Different sections receiving different messages
  - Empty model with no sections
  - Message type compatibility
- ✅ All 12 routing tests pass
- ✅ Full test suite passes (no regressions)
- ✅ Binary builds successfully

**Pattern from gh-dash:**
- `SectionMsg` wrapper type for routing (already in base.go)
- `MakeSectionCmd()` helper in BaseModel to wrap commands (already in base.go)
- Root model routes wrapped messages to appropriate sections
- Window resize propagates to all sections automatically

**Status:** Ready for integration with section implementations

---

### Task 4: Create First Async Task ⏳ PENDING

**File:** `internal/tui/tasks/worktree.go`

**What needs to do:**
- Create `AddWorktree()` task wrapper
- Implement `fireTask()` helper for async execution
- Wrap `git.Service.AddWorktree()` call
- Return `tea.Batch(TaskStartMsg, async execution, TaskFinishedMsg)`

**Effort:** 3-4 hours

**Blockers:** None - all dependencies ready

---

### Task 5-9: Additional Async Tasks ⏳ PENDING

- Task 5: Remove Worktree
- Task 6: Switch Worktree
- Task 7: Sync Worktree
- Task 8: Create from JIRA Issue
- Task 9: List Worktrees

**Status:** Pending Task 4 completion

---

### Task 13-15: Integration & Polish ⏳ PENDING

- Task 13: Integrate components into worktree model
- Task 14: Add keybindings help
- Task 15: Add error recovery flows

**Status:** Pending component completion

---

## File Structure

### Created Files
```
internal/tui/
├── context/
│   ├── context.go          ✅ ProgramContext
│   └── task.go             ✅ Task, State, Messages
├── components/
│   ├── table/
│   │   ├── table.go        ✅ Reusable table
│   │   └── table_test.go   ✅ 26 tests
│   ├── search/
│   │   ├── search.go       ✅ Search input
│   │   └── search_test.go  ✅ 15 tests
│   └── footer/
│       ├── footer.go       ✅ Footer/status display
│       └── footer_test.go  ✅ Tests
└── tasks/                  (pending)
```

### Modified Files
```
cmd/service/
├── fsm_tui_model.go        ✅ Added task spinner + context
```

---

## Test Status

**All tests passing:**
- `internal/tui/components/table`: 26 tests ✅
- `internal/tui/components/search`: 15 tests ✅
- `internal/tui/components/footer`: Tests ✅
- Full binary build: ✅ No regressions

**Run tests:**
```bash
go test ./...                    # All tests
go test ./internal/tui/...       # TUI tests only
just test                        # With justfile
```

---

## Next Steps

1. **Integrate section implementations** 
   - Create section models that implement Section interface
   - Use MakeSectionCmd() to wrap commands
   - Register with root model
   - Test polymorphic message routing

2. **Task 14: Configurable Keybindings**
   - Extend `.gbm/config.yaml` with keybindings section
   - Parse YAML keybindings
   - Map keys to actions at runtime
   - Support custom commands with templates

3. **Task 15: Multiple Section Views**
   - Support multiple worktree sections in config
   - Each with own filters, layout
   - Tab navigation between sections
   - Each with independent state

4. **Polish and E2E testing**
   - Full workflow testing
   - Error handling and recovery
   - Integration with shell-integration

---

## References

- **Plan:** See `docs/PLAN-tui-refactor.md` for detailed task descriptions
- **Architecture:** See `CLAUDE.md` for project structure and patterns
- **Pattern Reference:** gh-dash patterns for component design

---

## Notes

- All components are independent (no circular dependencies)
- Pattern matches gh-dash for consistency
- Foundation is solid - no rework expected for Tasks 4+
- Binary builds successfully with no regressions
- Test coverage ensures stability as we add features
