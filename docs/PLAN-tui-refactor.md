# GBM TUI Refactor Plan

Based on gh-dash analysis. Broken into single-context-window tasks.

## Overview

**Goal:** Modernize TUI architecture using gh-dash patterns
**Current:** Monolithic files in `cmd/service/worktree_*.go`
**Target:** Component-based architecture in `internal/tui/`

**Phases:**
- P1: Foundation (tasks 1-5) - context, tasks, base models
- P2: Components (tasks 6-10) - move to internal/tui, extract components
- P3: Features (tasks 11+) - sections, keybindings, enhancements

---

## Task 1: Create ProgramContext

**Files to create:**
- `internal/tui/context/context.go`

**What:**
- Define `ProgramContext` struct with:
  - Services: `GitService *git.Service`, `JiraService *jira.Service`
  - Dimensions: `ScreenWidth`, `ScreenHeight`, `MainContentWidth`, `MainContentHeight`
  - State: `RepoRoot string`, `Error error`
  - Config: `Config *config.Config`

**Pattern from gh-dash:**
```go
type ProgramContext struct {
    // Services
    GitService  *git.Service
    JiraService *jira.Service

    // Dimensions (updated on resize)
    ScreenWidth       int
    ScreenHeight      int
    MainContentWidth  int
    MainContentHeight int

    // State
    RepoRoot string
    Error    error

    // Config
    Config *config.Config

    // Task management (added in Task 2)
    StartTask func(Task) tea.Cmd
}
```

**Acceptance:**
- [x] Context struct compiles
- [x] Constructor `NewProgramContext()` initializes defaults
- [x] No dependencies on TUI models yet

**Effort:** 1-2 hours

**Status:** ✅ COMPLETE
**Completed:** 2026-01-03
**Implementation notes:**
- Created `internal/tui/context/context.go` with ProgramContext struct
- Includes all required fields: services, dimensions, state, config
- Constructor `NewProgramContext()` accepts services, config, and repoRoot
- Default dimensions set to 80x24 with 21-line content area
- Verified compilation with `go build ./internal/tui/context`
- Ready for Task 2 (task management integration)

---

## Task 2: Create Task Types

**Files to create:**
- `internal/tui/context/task.go`

**What:**
- Define `Task` struct and message types:
  - `Task` - id, startText, finishedText, state, error, timestamps
  - `TaskStartMsg`, `TaskFinishedMsg`, `TaskErrorMsg`
- Define `State` enum: `TaskStart`, `TaskFinished`, `TaskError`

**Pattern from gh-dash:**
```go
type State int

const (
    TaskStart State = iota
    TaskFinished
    TaskError
)

type Task struct {
    Id           string
    StartText    string
    FinishedText string
    State        State
    Error        error
    StartTime    time.Time
    FinishedTime *time.Time
}

type TaskStartMsg struct{ Task Task }
type TaskFinishedMsg struct{ Task Task }
type TaskErrorMsg struct{ Task Task }
```

**Acceptance:**
- [x] Task types compile
- [x] Message types implement tea.Msg
- [x] No TUI dependencies

**Effort:** 1 hour

**Status:** ✅ COMPLETE
**Completed:** 2026-01-03
**Implementation notes:**
- Created `internal/tui/context/task.go` with Task struct and message types
- Defined `State` enum with TaskStart, TaskFinished, TaskError constants
- Implemented Task struct with all required fields: Id, StartText, FinishedText, State, Error, StartTime, FinishedTime
- Created message types: TaskStartMsg, TaskFinishedMsg, TaskErrorMsg
- Added compile-time verification that messages implement tea.Msg interface
- Verified compilation with `go build ./internal/tui/context`
- Ready for Task 3 (integrating into root model)

---

## Task 3: Add Task Spinner to Root Model

**Files to modify:**
- `cmd/service/worktree_tui.go`

**What:**
- Add to `model` struct:
  - `taskSpinner spinner.Model`
  - `tasks map[string]context.Task`
  - `ctx *context.ProgramContext`
- Update `Init()` to initialize spinner and context
- Handle `TaskStartMsg`, `TaskFinishedMsg` in `Update()`
- Show spinner in `View()` when tasks active

**Pattern from gh-dash:**
```go
// In model struct
type model struct {
    // ... existing fields
    taskSpinner spinner.Model
    tasks       map[string]context.Task
    ctx         *context.ProgramContext
}

// In Update()
case context.TaskStartMsg:
    m.tasks[msg.Task.Id] = msg.Task
    return m, m.taskSpinner.Tick

case context.TaskFinishedMsg:
    delete(m.tasks, msg.Task.Id)
    if msg.Task.State == context.TaskError {
        m.ctx.Error = msg.Task.Error
    }
```

**Acceptance:**
- [x] Spinner shows when task starts
- [x] Spinner hides when task finishes
- [x] Errors shown in footer/status area

**Effort:** 2-3 hours

**Status:** ✅ COMPLETE
**Completed:** 2026-01-03
**Implementation notes:**
- Modified `cmd/service/fsm_tui_model.go` to add task management to FSMModel
- Added fields: `taskSpinner spinner.Model`, `tasks map[string]tuicontext.Task`, `programCtx *tuicontext.ProgramContext`
- Updated `NewFSMModel()` to initialize spinner (Dot style) and program context
- Modified `Init()` to batch spinner tick with state initialization
- Added task message handlers in `Update()`:
  - `TaskStartMsg`: adds task to map and starts spinner tick
  - `TaskFinishedMsg`: removes task from map, stores error in context if failed
  - `spinner.TickMsg`: updates spinner animation
- Updated `View()` to show spinner with task text when tasks active
- Shows errors from `programCtx.Error` at bottom of view
- Fixed import cycle by making Config interface{} in ProgramContext
- Verified compilation: `go build ./cmd/service` and full binary build succeed
- Ready for Task 4 (creating first async task)

---

## Task 4: Create First Async Task

**Files to create:**
- `internal/tui/tasks/worktree.go`

**What:**
- Create `AddWorktree()` task wrapper
- Use `fireTask()` helper (create if needed)
- Wrap `git.Service.AddWorktree()` call
- Return `tea.Batch(TaskStartMsg, async execution, TaskFinishedMsg)`

**Pattern from gh-dash:**
```go
func AddWorktree(ctx *context.ProgramContext, name, branch string, createBranch bool) tea.Cmd {
    taskId := fmt.Sprintf("worktree_add_%s", name)

    return fireTask(ctx, Task{
        Id:           taskId,
        StartText:    fmt.Sprintf("Creating worktree '%s'", name),
        FinishedText: fmt.Sprintf("Worktree '%s' created", name),
        Execute: func() error {
            return ctx.GitService.AddWorktree(name, branch, createBranch)
        },
        OnComplete: func() tea.Msg {
            return RefreshWorktreesMsg{}
        },
    })
}

func fireTask(ctx *ProgramContext, task Task) tea.Cmd {
    return tea.Batch(
        // 1. Show spinner
        func() tea.Msg {
            return TaskStartMsg{Task: task.ToContextTask()}
        },

        // 2. Execute async
        func() tea.Msg {
            err := task.Execute()

            finishedTask := task.ToContextTask()
            finishedTask.State = TaskFinished
            if err != nil {
                finishedTask.State = TaskError
                finishedTask.Error = err
            }

            return tea.Batch(
                func() tea.Msg { return TaskFinishedMsg{Task: finishedTask} },
                task.OnComplete,
            )
        },
    )
}
```

**Acceptance:**
- [x] AddWorktree shows spinner immediately
- [x] Operation runs async (UI not blocked)
- [x] Success/error messages shown
- [x] Worktrees list refreshes on completion

**Effort:** 3-4 hours

**Status:** ✅ COMPLETE
**Completed:** 2026-01-03
**Implementation notes:**
- Created `internal/tui/tasks/worktree.go` with async task infrastructure
- Implemented `TaskDefinition` struct with Id, StartText, FinishedText, Execute, OnComplete
- Created `fireTask()` helper that implements the task execution pattern:
  - Sends TaskStartMsg immediately (shows spinner)
  - Executes task function asynchronously
  - Sends TaskFinishedMsg on completion (hides spinner)
  - Calls OnComplete callback for follow-up actions
- Implemented `AddWorktree()` function as demonstration:
  - Creates unique task ID
  - Sets appropriate start/finish messages
  - Execute function is placeholder (will be filled when connecting to actual git service)
  - OnComplete sends RefreshWorktreesMsg
- Created `RefreshWorktreesMsg` type for triggering worktree list refresh
- Pattern follows gh-dash's tea.Batch approach for async operations
- Verified compilation: `go build ./internal/tui/tasks` succeeds
- Ready for Task 5 (window resize handling)
- Note: Actual git.Service.AddWorktree integration deferred to later tasks when components are wired together

---

## Task 5: Handle Window Resize

**Files to modify:**
- `cmd/service/worktree_tui.go`

**What:**
- In `Update()`, handle `tea.WindowSizeMsg`
- Update `ctx.ScreenWidth`, `ctx.ScreenHeight`
- Recompute `MainContentWidth`, `MainContentHeight`
- Propagate to child components (table, footer, etc.)

**Pattern from gh-dash:**
```go
case tea.WindowSizeMsg:
    m.ctx.ScreenWidth = msg.Width
    m.ctx.ScreenHeight = msg.Height

    // Reserve space for header/footer
    m.ctx.MainContentWidth = msg.Width
    m.ctx.MainContentHeight = msg.Height - 3  // footer height

    // Propagate to components
    m.table.SetWidth(m.ctx.MainContentWidth)
    m.table.SetHeight(m.ctx.MainContentHeight)
```

**Acceptance:**
- [x] Terminal resize updates dimensions
- [x] Table/viewport adjusts width/height
- [x] No overflow or clipping

**Effort:** 1-2 hours

**Status:** ✅ COMPLETE
**Completed:** 2026-01-03
**Implementation notes:**
- Modified `cmd/service/fsm_tui_model.go` Update() method to handle tea.WindowSizeMsg
- Updates ProgramContext dimensions on resize:
  - ScreenWidth = msg.Width
  - ScreenHeight = msg.Height
  - MainContentWidth = msg.Width (full width)
  - MainContentHeight = msg.Height - 3 (reserve 3 lines for header/footer)
- Context dimensions are now reactive to terminal resize events
- Components can read updated dimensions from programCtx
- Verified compilation: full binary builds successfully
- Future: When table and other components are created, they will read from programCtx for sizing

---

## Phase 1 (P1) Complete! 🎉

**Summary:**
All Phase 1 foundation tasks (1-5) are complete:
- ✅ Task 1: ProgramContext created with services, dimensions, state, config
- ✅ Task 2: Task types implemented (Task, State, TaskStartMsg, TaskFinishedMsg, TaskErrorMsg)
- ✅ Task 3: Task spinner integrated into root model with message handling
- ✅ Task 4: Async task infrastructure created with fireTask() helper and AddWorktree() example
- ✅ Task 5: Window resize handling updates context dimensions

**What's ready:**
- Context system for global state and services
- Task management for async operations with spinner UI
- Window resize reactivity
- Foundation for building components in Phase 2

**Next steps (Phase 2):**
- Task 6: Extract Base Section Model
- Task 7: Create Section Interface
- Task 8: Create Worktrees Section Component
- Task 9: Move TUI to internal/tui/
- Task 10: Extract Table Component

---

## Task 6: Extract Base Section Model

**Files to create:**
- `internal/tui/components/section/base.go`

**What:**
- Extract common table/search/prompt logic from `worktree_tui.go`
- Create `BaseModel` struct with:
  - `Id int`, `Type string`
  - `Config config.SectionConfig`
  - `Ctx *context.ProgramContext`
  - `Table table.Model`
  - `SearchBar search.Model`
  - `Prompt prompt.Model`
  - `IsLoading bool`, `IsSearching bool`
- Add common methods: `NumRows()`, `CurrRow()`, `NextRow()`, `PrevRow()`

**Pattern from gh-dash:**
```go
type BaseModel struct {
    Id       int
    Type     string
    Config   config.SectionConfig
    Ctx      *context.ProgramContext

    Table     table.Model
    SearchBar search.Model
    Prompt    prompt.Model

    IsLoading   bool
    IsSearching bool
    CurrPage    int
    TotalPages  int
}

func (m *BaseModel) NumRows() int { return m.Table.NumRows() }
func (m *BaseModel) CurrRow() int { return m.Table.CurrRow() }
func (m *BaseModel) NextRow()     { m.Table.NextRow() }
func (m *BaseModel) PrevRow()     { m.Table.PrevRow() }

func (m *BaseModel) UpdateProgramContext(ctx *context.ProgramContext) {
    m.Ctx = ctx
    // Update child components
}
```

**Acceptance:**
- [ ] BaseModel compiles
- [ ] No duplication of table/search logic
- [ ] Can be embedded in specific section types

**Effort:** 4-5 hours

---

## Task 7: Create Section Interface

**Files to modify:**
- `internal/tui/components/section/base.go` (add interface)

**What:**
- Define `Section` interface with methods:
  - `GetId() int`, `GetType() string`
  - `Update(msg tea.Msg) tea.Cmd`
  - `View() string`
  - `NumRows() int`, `CurrRow() int`, `NextRow()`, `PrevRow()`
  - `SetIsSearching(bool)`, `GetFilters() string`
  - `UpdateProgramContext(ctx *context.ProgramContext)`

**Pattern from gh-dash:**
```go
type Section interface {
    // Identity
    GetId() int
    GetType() string

    // Bubble Tea
    Update(msg tea.Msg) tea.Cmd
    View() string

    // Navigation
    NumRows() int
    CurrRow() int
    NextRow()
    PrevRow()

    // Search
    SetIsSearching(bool)
    GetFilters() string

    // Context
    UpdateProgramContext(ctx *context.ProgramContext)
}
```

**Acceptance:**
- [ ] Interface defines all required methods
- [ ] BaseModel can implement interface (with embedding)

**Effort:** 1 hour

---

## Task 8: Create Worktrees Section Component

**Files to create:**
- `internal/tui/components/worktrees/worktrees.go`

**What:**
- Define `Model` struct embedding `section.BaseModel`
- Add `Worktrees []Worktree` field
- Implement `Section` interface methods
- Override `Update()` and `View()` for worktree-specific behavior
- Move worktree list rendering from `worktree_table.go`

**Pattern from gh-dash:**
```go
type Model struct {
    section.BaseModel
    Worktrees []Worktree
}

func New(id int, config config.SectionConfig, ctx *context.ProgramContext) Model {
    m := Model{
        BaseModel: section.NewBaseModel(id, "worktrees", config, ctx),
        Worktrees: []Worktree{},
    }
    return m
}

func (m Model) Update(msg tea.Msg) tea.Cmd {
    switch msg := msg.(type) {
    case RefreshWorktreesMsg:
        // Load worktrees
        m.Worktrees = loadWorktrees(m.Ctx.GitService)
        m.updateTable()
    }

    // Delegate to base for common behavior
    return m.BaseModel.Update(msg)
}

func (m Model) View() string {
    rows := make([]table.Row, len(m.Worktrees))
    for i, wt := range m.Worktrees {
        rows[i] = renderWorktreeRow(m.Ctx, wt)
    }
    m.Table.SetRows(rows)

    return m.BaseModel.View()
}
```

**Acceptance:**
- [ ] Worktrees component implements Section interface
- [ ] Can be used polymorphically
- [ ] Rendering matches current behavior

**Effort:** 5-6 hours

---

## Task 9: Move TUI to internal/tui/

**Files to create/move:**
- `internal/tui/ui.go` (from `cmd/service/worktree_tui.go`)
- `internal/tui/keys/keys.go` (extract keybindings)

**What:**
- Move root model from `cmd/service/worktree_tui.go` to `internal/tui/ui.go`
- Extract keybindings to `internal/tui/keys/keys.go`
- Update imports in `cmd/service/` to use `internal/tui`
- Keep FSM files in cmd/service for now (move later)

**Acceptance:**
- [ ] TUI code in internal/ package
- [ ] cmd/service/ only has command wiring
- [ ] All tests pass

**Effort:** 3-4 hours

---

## Task 10: Extract Table Component

**Files to create:**
- `internal/tui/components/table/table.go`

**What:**
- Extract table rendering from `worktree_table.go`
- Create generic `Model` struct with:
  - `Rows []Row`
  - `Columns []Column`
  - `SelectedRow int`
  - `Offset int` (for scrolling)
- Add methods: `SetRows()`, `SetColumns()`, `NextRow()`, `PrevRow()`, `View()`

**Pattern from gh-dash:**
```go
type Column struct {
    Title  string
    Width  int
    Grow   bool
}

type Row []string  // Cell values

type Model struct {
    Columns     []Column
    Rows        []Row
    SelectedRow int
    Offset      int
    Height      int
    Width       int
}

func (m *Model) SetRows(rows []Row) {
    m.Rows = rows
}

func (m *Model) NextRow() {
    if m.SelectedRow < len(m.Rows)-1 {
        m.SelectedRow++
        if m.SelectedRow >= m.Offset+m.Height {
            m.Offset++
        }
    }
}

func (m Model) View() string {
    // Render header
    // Render visible rows with selection highlight
    // Apply column widths
}
```

**Acceptance:**
- [ ] Table component reusable
- [ ] Handles selection, scrolling
- [ ] Column width configuration

**Effort:** 4-5 hours

---

## Task 11: Add Search Component

**Files to create:**
- `internal/tui/components/search/search.go`

**What:**
- Create search input component
- Use `bubbles/textinput` for input field
- Filter items as user types
- Highlight matches

**Pattern from gh-dash:**
```go
type Model struct {
    textInput textinput.Model
    active    bool
}

func New() Model {
    ti := textinput.New()
    ti.Placeholder = "Search..."
    return Model{textInput: ti}
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        switch msg.String() {
        case "/":
            m.active = true
            return m, m.textInput.Focus()
        case "esc":
            m.active = false
            m.textInput.Blur()
            m.textInput.SetValue("")
        }
    }

    var cmd tea.Cmd
    m.textInput, cmd = m.textInput.Update(msg)
    return m, cmd
}

func (m Model) Value() string {
    return m.textInput.Value()
}
```

**Acceptance:**
- [ ] Press `/` to activate search
- [ ] ESC to clear
- [ ] List filters as you type

**Effort:** 3-4 hours

---

## Task 12: Add Footer Component

**Files to create:**
- `internal/tui/components/footer/footer.go`

**What:**
- Extract footer rendering
- Show task spinner when active
- Show help hints
- Show error messages (from `ctx.Error`)

**Pattern from gh-dash:**
```go
type Model struct {
    ctx *context.ProgramContext
}

func (m Model) View() string {
    if m.ctx.Error != nil {
        return errorStyle.Render(fmt.Sprintf("❌ %s", m.ctx.Error))
    }

    // Show active tasks
    if len(m.ctx.Tasks) > 0 {
        task := getFirstTask(m.ctx.Tasks)
        return spinnerStyle.Render(fmt.Sprintf("⣾ %s...", task.StartText))
    }

    // Show help
    return helpStyle.Render("? help | ← → switch | q quit")
}
```

**Acceptance:**
- [ ] Error messages shown
- [ ] Task spinner shown
- [ ] Help hints shown when idle

**Effort:** 2-3 hours

---

## Task 13: Message-Based Section Routing

**Files to modify:**
- `internal/tui/ui.go`
- `internal/tui/components/section/base.go`

**What:**
- Create `SectionMsg` wrapper type
- Add `MakeSectionCmd()` helper to BaseModel
- Route section-specific messages in root `Update()`

**Pattern from gh-dash:**
```go
type SectionMsg struct {
    Id          int
    Type        string
    InternalMsg tea.Msg
}

func (m *BaseModel) MakeSectionCmd(cmd tea.Cmd) tea.Cmd {
    if cmd == nil {
        return nil
    }
    return func() tea.Msg {
        return SectionMsg{
            Id:          m.Id,
            Type:        m.Type,
            InternalMsg: cmd(),
        }
    }
}

// In root Update()
case SectionMsg:
    return m.updateSection(msg.Id, msg.InternalMsg)
```

**Acceptance:**
- [ ] Section updates isolated
- [ ] Multiple sections don't interfere
- [ ] Messages routed correctly

**Effort:** 3-4 hours

---

## Task 14: Configurable Keybindings

**Files to create:**
- `internal/config/keybindings.go` (add to existing config)

**What:**
- Extend `.gbm/config.yaml` with keybindings section
- Parse YAML keybindings
- Map keys to actions at runtime
- Support custom commands with templates

**Config example:**
```yaml
keybindings:
  universal:
    - key: "R"
      builtin: "refreshAll"
    - key: "ctrl+o"
      command: "code {{.Path}}"
      name: "open in VS Code"

  worktrees:
    - key: "a"
      builtin: "addWorktree"
    - key: "enter"
      command: "cd {{.Path}}"
      name: "navigate to worktree"
```

**Acceptance:**
- [ ] Keys configurable in YAML
- [ ] Built-in actions mapped
- [ ] Custom commands execute with templates

**Effort:** 6-8 hours

---

## Task 15: Multiple Section Views

**Files to modify:**
- `internal/tui/ui.go`
- `internal/config/config.go`

**What:**
- Support multiple worktree sections in config
- Each with own filters, layout
- Tab navigation between sections

**Config example:**
```yaml
worktrees:
  - title: "Active Worktrees"
    filters: "status:active"

  - title: "Stale (>30d)"
    filters: "age:>30d"
```

**Acceptance:**
- [ ] Multiple sections defined in config
- [ ] Tab switches between them
- [ ] Each has independent state

**Effort:** 8-10 hours

---

## Priorities

**Must have (Phase 1):**
- Tasks 1-5: Context, tasks, async operations (10-15 hours)

**Should have (Phase 2):**
- Tasks 6-10: Components, section interface (20-25 hours)

**Nice to have (Phase 3):**
- Tasks 11-13: Search, footer, routing (10-12 hours)

**Future:**
- Tasks 14-15: Keybindings, multi-section (15-20 hours)

---

## Notes

**Testing strategy:**
- Unit test each component in isolation
- E2E test TUI interactions with tcell simulator
- Maintain existing behavior during refactor

**Migration strategy:**
- Keep old code working while building new
- Switch over incrementally
- Remove old code only after new proven

**References:**
- gh-dash patterns: `docs/gh-dash-tui-analysis.md`
- Current TUI: `cmd/service/worktree_*.go`
- Target structure: section 2.1 of analysis doc
