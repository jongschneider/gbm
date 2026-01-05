# gbm - Git Branch Manager

CLI tool for managing git worktrees using bare repo structure. Interactive TUI + JIRA integration.

## Tech Stack
- **CLI**: Cobra (commands) + Bubble Tea (TUI)
- **Git**: exec wrapper (`os/exec` → `git` commands)
- **JIRA**: REST API client for issue-based worktree creation
- **Pattern**: Finite state machine for TUI navigation

## Structure
```
cmd/
  main.go              # entry point
  service/             # cobra commands + TUI
    root.go            # root command
    worktree_tui.go    # bubble tea model
    worktree_fsm.go    # state machine
    worktree_*.go      # TUI components
    init|clone|sync.go # subcommands
internal/
  git/                 # git exec wrapper
    service.go         # runCommand() helper
    worktree.go        # worktree operations
  jira/                # JIRA API client
    service.go         # client
    issues.go          # fetch/filter
    branch.go          # name generation
```

## Build/Test
```bash
just build           # → ./gbm
just run [ARGS]      # build + run
just validate        # format + vet + lint + test
just test-changed    # test modified packages only
```

## Key Patterns

**Git Operations** - All through `internal/git.Service.runCommand()`:
- Executes `exec.Command("git", ...)`
- Handles dry-run mode
- Uses `--git-dir` for bare repos, `-C` for worktrees

**TUI Flow** - FSM-driven Bubble Tea:
- States defined in `worktree_fsm.go`
- Update/View in `worktree_tui.go`
- Helpers in `worktree_helpers.go`

**JIRA Integration**:
- Config in `.gbm/config.yaml`
- `jira.Service` methods for API
- Branch name generation in `branch.go`

**Repo Detection**:
- Use `FindGitRoot()` not `git rev-parse`
- Handles bare repos + worktree detection

## Command Flow
```
main.go → service.Execute() → cobra commands
  ├─ git operations → internal/git.Service → exec.Command("git")
  ├─ JIRA operations → internal/jira.Service → JIRA API
  └─ interactive → Bubble Tea TUI → FSM states
```

## Adding Features
- New command: create in `cmd/service/`, register in `root.go`
- Git operation: add to `internal/git/`, use `runCommand()`
- TUI state: add to FSM in `worktree_fsm.go`, implement in `worktree_tui.go`
- JIRA feature: extend `internal/jira/Service`
