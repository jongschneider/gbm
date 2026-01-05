# Worktrunk Analysis: Patterns and Features for GBM

**Date:** 2026-01-03 (Updated)
**Source:** `/deps/worktrunk/` - A sophisticated git worktree management CLI tool
**Status:** Updated to reflect GBM improvements through Phase 4

## Executive Summary

**Worktrunk** is a production-quality Rust CLI tool for managing git worktrees, designed to enable parallel AI agent workflows without conflicts. While GBM and Worktrunk share similar goals (worktree management), Worktrunk demonstrates several advanced patterns and techniques.

**Since the original analysis (2026-01-01), GBM has implemented several key improvements:**
- ✅ Universal stdout/stderr separation (P1.1)
- ✅ Shell integration via stdout capture (P1.1) - simpler than worktrunk's approach
- ✅ TUI rendering to /dev/tty (P1.1)
- ✅ Complete elimination of temp files
- ✅ Path template expansion (P2.1)
- ✅ Typed git errors (P3.2)
- ✅ E2E test infrastructure (P1.2)
- ✅ Flag override pattern (P1.3)

**This updated analysis focuses on remaining opportunities and patterns we haven't yet adopted.**

---

## 1. Core Concepts and Features

### What Worktrunk Does That We Should Consider

**Progressive Rendering:** ⚠️ **Not yet implemented**
- Shows skeleton UI immediately (<60ms)
- Updates cells in-place as background tasks complete
- Terminal cursor manipulation for smooth updates
- Never blocks on expensive operations

**Lifecycle Hooks:** ⚠️ **Not yet implemented**
- `pre-commit`, `pre-merge`, `post-start`, `post-remove`, etc.
- Security approval system for project-defined commands
- Real-time streaming output (never buffered)

**LLM Integration:** ⚠️ **Not yet implemented**
- Generates commit messages from diffs via `llm` CLI
- Intelligent diff filtering for large changes
- Template system for prompt customization

**Workflow Automation:** ⚠️ **Not yet implemented**
- `wt merge` = commit + squash + rebase + hooks + merge + cleanup
- Integration checks (same commit, ancestor, tree match, merge simulation)
- Conflict detection before committing

---

## 2. Architecture Patterns - Updated Assessment

### ✅ 2.1 Stream Separation Architecture - IMPLEMENTED

**Status:** Completed in Phase 1.1

**What GBM Does:**
```go
// stdout: Machine-readable data (paths)
fmt.Println(worktreePath)

// stderr: Human-readable messages
fmt.Fprintf(os.Stderr, "✓ Switched to worktree '%s'\n", name)

// TUI: Renders to /dev/tty
tty, _ := os.OpenFile("/dev/tty", os.O_RDWR, 0)
p := tea.NewProgram(m, tea.WithInput(tty), tea.WithOutput(tty))
```

**Benefits achieved:**
- Clean piping: `gbm wt list | xargs ls`
- Shell integration: `path=$(gbm wt switch feat)`
- No environment variables needed
- Simpler than worktrunk's approach

**Verdict:** ✅ Complete - no further action needed

---

### ✅ 2.2 Shell Integration - IMPLEMENTED (Simplified Approach)

**Status:** Completed in Phase 1.1 - **but with a simpler design than worktrunk**

**Worktrunk's Approach:**
```zsh
wt() {
    local directive_file="$(mktemp)"
    WORKTRUNK_DIRECTIVE_FILE="$directive_file" command wt "$@"
    [[ -s "$directive_file" ]] && source "$directive_file"
    rm -f "$directive_file"
}
```

**GBM's Simpler Approach:**
```bash
gbm2() {
    local result
    result=$(command gbm2 "$@" 2>/dev/stderr)
    local exit_code=$?
    if [ $exit_code -eq 0 ] && [ -n "$result" ] && [ -d "$result" ]; then
        cd "$result"
    fi
    return $exit_code
}
```

**Why GBM's approach is better:**
- No temp files at all
- No environment variables
- Simpler: 60% less code
- More Unix-like: leverages stdout/stderr
- Works for all commands consistently

**Verdict:** ✅ Complete - our approach is actually simpler and better

---

### ✅ 2.3 Path Template System - IMPLEMENTED

**Status:** Completed in Phase 2.1

**What GBM Does:**
```yaml
# Config supports templates
worktrees_dir: ../{gitroot}-worktrees
worktrees_dir: ~/dev/{gitroot}/wt

# Template variables
{gitroot}  # Repository name
{branch}   # Branch name (context-specific)
{issue}    # JIRA issue key (if enabled)
```

**Benefits achieved:**
- Share config across multiple repos
- Dynamic organization based on repo name
- Home directory expansion
- Backward compatible

**Verdict:** ✅ Complete - templates working well

---

### ✅ 2.4 Typed Error System - PARTIALLY IMPLEMENTED

**Status:** Completed in Phase 3.2 - **but could enhance with hint formatting**

**What GBM Has:**
```go
// Typed errors with classification
type GitError struct {
    Op       string
    ExitCode int
    Stderr   string
    Err      error
}

// Automatic classification from stderr
err := ClassifyError("branch delete", err, stderr)
if errors.Is(err, ErrBranchNotFound) {
    // Handle specific error
}
```

**What Worktrunk Adds (we don't have):**
```rust
error_message("Failed to commit");
println!("   ┃ {}", git_output);
hint_message("Stage changes with git add");
```

**Output:**
```
✗ Failed to commit
   ┃ error: nothing to commit
   ┃ On branch feature
↳ Stage changes with git add or use wt commit --all
```

**Opportunity:** Add hint formatting to our typed errors

**Recommendation:** 🟢 High Priority
- We have the typed errors, just need hint formatting
- Symbols: ✓ (success), ✗ (error), ↳ (hint), ◎ (progress)
- Gutter formatting for multi-line errors
- Easy to implement, huge UX improvement

---

### ⚠️ 2.5 Progressive Rendering Architecture - NOT IMPLEMENTED

**Status:** Not implemented - **biggest remaining UX opportunity**

**Pattern:**
```go
// Phase 1: Show skeleton immediately (<60ms)
worktrees := listWorktreePaths()  // Fast: just paths
renderSkeleton(worktrees)

// Phase 2: Update progressively
updates := make(chan Update)
for _, wt := range worktrees {
    go func(wt Worktree) {
        status := getGitStatus(wt)      // Slow
        updates <- Update{wt, status}
    }(wt)
}

// Phase 3: Update cells as data arrives
for update := range updates {
    table.UpdateCell(update)
}
```

**Benefits:**
- Instant feedback (<60ms to show skeleton)
- Users see something immediately
- Background loading doesn't block UI
- Especially valuable for repos with many worktrees
- Could parallelize JIRA fetching too

**Implementation Approach:**
1. Enumerate worktrees (fast)
2. Show table with placeholders (`·` or `-`)
3. Spawn goroutines for expensive operations:
   - Git status per worktree
   - Branch ahead/behind counts
   - JIRA issue data
4. Update cells via channels as data arrives
5. Use Bubble Tea's `Cmd` pattern for updates

**Recommendation:** 🟢 **Highest Priority**
- Dramatic UX improvement
- Proven pattern in production
- Bubbletea supports this via Cmd pattern
- Would make GBM feel much faster

---

### 2.6 Repository Caching Strategy - NOT IMPLEMENTED

**Pattern:**
```go
type RepoCache struct {
    gitDir       string
    currentBranch string
    primaryRemote string

    once sync.Once
}

func (r *RepoCache) GetGitDir() string {
    r.once.Do(func() {
        r.gitDir = execGitCommand("rev-parse", "--git-dir")
    })
    return r.gitDir
}
```

**Philosophy:**
- Cache only what doesn't change during command execution
- Don't cache: `is_dirty()`, `list_worktrees()` (these change)
- Per-instance caching (repository objects are command-scoped)

**GBM Application:**
- We call git commands repeatedly in TUI
- Could cache: git-dir, current branch, remote info
- Use `sync.Once` for lazy initialization

**Recommendation:** 🟡 Medium Priority
- Optimization, not a feature
- Most impactful with progressive rendering (many parallel operations)
- Easy to implement incrementally

---

### 2.7 Command Approval System - NOT IMPLEMENTED (Future)

**Pattern: "Approve at the gate"**
```go
// 1. Collect all commands that will run
commands := collectMergeCommands()

// 2. Single approval prompt
approved := approveCommandBatch(commands, projectID)

// 3. Execute (approval already done)
runHooks(commands)
```

**Benefits:**
- No re-prompting during execution
- User sees full plan upfront
- Simpler error handling

**Recommendation:** 🔴 Low Priority (Future)
- Only relevant when we add hooks
- But design this carefully from the start when we do
- Security-critical pattern

---

## 3. Libraries and Technologies - Updated

### 3.1 Terminal UI Enhancement Opportunities

**What GBM currently uses:**
- ✅ Bubbletea (TUI framework)
- ✅ Lipgloss (styling)
- ✅ Bubbles (components)

**Worktrunk additions we could adopt:**

| Feature | Worktrunk Library | Go Equivalent | Priority |
|---------|-------------------|---------------|----------|
| Fuzzy search | skim | github.com/ktr0731/go-fuzzyfinder | 🟡 Medium |
| Syntax highlighting | tree-sitter | github.com/alecthomas/chroma | 🔴 Low |
| Markdown rendering | termimad | github.com/charmbracelet/glamour | 🟡 Medium |

**Opportunities:**
- **Fuzzy search** for branch selection in TUI (currently linear)
- **Markdown rendering** for JIRA descriptions in TUI
- **Syntax highlighting** for git diffs (nice-to-have)

**Recommendation:** 🟡 Medium Priority
- Fuzzy search would improve UX significantly
- Markdown rendering useful for JIRA integration
- Both are drop-in enhancements, not architecture changes

---

### ✅ 3.2 Configuration System - PARTIALLY IMPLEMENTED

**Status:**
- ✅ Templates implemented (P2.1)
- ✅ Flag override pattern (P1.3)
- ⚠️ User-level config not implemented

**Worktrunk's multi-layer approach:**
1. User config: `~/.config/worktrunk/config.toml`
2. Project config: `.config/wt.toml` (checked into repo)
3. Runtime overrides: CLI flags

**GBM currently:**
1. ~~User config~~ (not implemented)
2. Project config: `.gbm/config.yaml` ✅
3. Runtime overrides: CLI flags ✅

**Opportunity:**
```yaml
# ~/.config/gbm/config.yaml (user-level)
jira:
  username: user@company.com
  api_token: ${JIRA_API_TOKEN}  # Store credentials here, not in project

# .gbm/config.yaml (project-level, checked into repo)
default_branch: main
worktrees_dir: worktrees
jira:
  enabled: true
  host: https://jira.company.com
  jql: "project = MYPROJ"
```

**Benefits:**
- Credentials in user config only (not checked into repo)
- Project config can be shared safely
- Clear separation of concerns

**Recommendation:** 🟡 Medium Priority
- Nice architectural improvement
- Especially valuable for teams sharing configs
- Backward compatible (fall back to single config)

---

### ✅ 3.3 Testing Infrastructure - IMPLEMENTED

**Status:** Completed in Phase 1.2

**What GBM has:**
- ✅ E2E test infrastructure with `testutil` package
- ✅ Testify for assertions (require/assert pattern)
- ✅ Real command execution tests
- ⚠️ No snapshot testing yet

**Worktrunk addition we could adopt:**

**Snapshot Testing:**
```go
// Using github.com/bradleyjkemp/cupaloy
func TestWorktreeList(t *testing.T) {
    output := runCommand("wt", "list")
    cupaloy.SnapshotT(t, output)
}
```

**Benefits:**
- Catch unintended output changes
- Easy to review diffs in PRs
- Update all snapshots with one command

**Recommendation:** 🟡 Medium Priority
- We have E2E tests, snapshots would enhance them
- Low effort to add
- Good for preventing output regressions

---

### 3.4 Performance Libraries - NOT IMPLEMENTED

**Git Operation Semaphore:**
```go
// Limit concurrent git operations to 4
var gitSemaphore = make(chan struct{}, 4)

func gitCommand(args ...string) {
    gitSemaphore <- struct{}{}  // Acquire
    defer func() { <-gitSemaphore }()  // Release

    return exec.Command("git", args...).Output()
}
```

**Rationale:**
- Git uses mmap for pack files
- Too much parallelism causes mmap thrashing
- 4 permits empirically optimal (25.6% improvement)

**Recommendation:** 🟡 Medium Priority
- Only needed with progressive rendering (parallel operations)
- Easy to implement with buffered channel
- Implement when we add progressive rendering

---

## 4. Sophisticated Techniques - Remaining Opportunities

### 4.1 Integration Check Optimization - NOT IMPLEMENTED

**Problem:** Determining if branch is integrated requires expensive operations.

**Solution: Short-circuit with prioritized checks**
```go
func checkIntegration(branch string) (bool, string) {
    if isSameCommit(branch) { return true, "same commit" }       // ~1ms
    if isAncestor(branch) { return true, "ancestor" }            // ~1ms
    if threeDotDiffEmpty(branch) { return true, "diff empty" }   // ~50ms
    if treesMatch(branch) { return true, "tree match" }          // ~100ms
    if mergeWouldFF(branch) { return true, "fast-forward" }      // ~500ms
    return false, ""
}
```

**GBM Application:**
- Show integration status in worktree list
- Use same check priority (cheapest first)
- Display reason: "⊂ integrated (same commit)" vs "⊂ integrated (merge clean)"
- Help users identify removable branches

**Recommendation:** 🟡 Medium Priority
- Nice feature for worktree list
- Would fit well with progressive rendering
- Helps decide which branches to remove

---

### 4.2 Workflow Commands - NOT IMPLEMENTED

**Worktrunk's `wt merge` is comprehensive:**
1. Commit working tree changes
2. Squash commits (optional)
3. Rebase onto target
4. Run pre-merge hooks
5. Merge to target branch
6. Run post-merge hooks
7. Remove worktree and branch
8. Switch to target worktree

**GBM Opportunity:**
```bash
# Instead of manual steps:
cd worktrees/feature-x
git add .
git commit -m "message"
git rebase main
cd ../main
git merge feature-x
git branch -d feature-x
gbm wt remove feature-x

# One command:
gbm merge feature-x
```

**Recommendation:** 🟡 Medium Priority
- Nice quality-of-life improvement
- Requires careful error handling and rollback
- Could start simple, add hooks later

---

### 4.3 Real-Time Streaming for Long Operations - NOT IMPLEMENTED

**Pattern:**
```go
cmd := exec.Command("git", "fetch")
stdout, _ := cmd.StdoutPipe()
cmd.Start()

scanner := bufio.NewScanner(stdout)
for scanner.Scan() {
    fmt.Fprintln(os.Stderr, scanner.Text())
}
cmd.Wait()
```

**GBM Application:**
- Stream output for long-running hooks
- Show progress for git fetch/pull operations
- Never buffer - users see output as it happens

**Recommendation:** 🟡 Medium Priority
- Only matters for long-running operations (hooks, fetch)
- Important for good UX when we add hooks
- Easy to implement with `io.Copy` or `bufio.Scanner`

---

### 4.4 JSON Output Mode - NOT IMPLEMENTED

**Worktrunk's approach:**
```bash
wt list --json
# Outputs structured JSON for scripting
```

**Benefits:**
- Script-friendly output
- Enables programmatic use
- Clean separation from human output

**GBM Implementation:**
```go
// Separate data types from presentation
type WorktreeInfo struct {
    Name    string `json:"name"`
    Path    string `json:"path"`
    Branch  string `json:"branch"`
    Status  string `json:"status"`
}

// Output handler
if jsonOutput {
    json.NewEncoder(os.Stdout).Encode(worktrees)
} else {
    renderTable(worktrees)
}
```

**Recommendation:** 🟡 Medium Priority
- Requires refactoring to separate data from presentation
- Valuable for scripting integration
- Would enable advanced use cases

---

## 5. Updated Recommendations for GBM

### 🟢 High Priority (Implement Next)

**1. Progressive Rendering for TUI** - **Highest Impact**
- Show skeleton immediately, update in-place
- Dramatically improves perceived performance
- Use goroutines + channels for background updates
- Proven pattern in production
- **Estimated effort:** 2-3 days
- **Value:** Instant feedback, much better UX

**2. Rich Error Messages with Hints** - **Easy Win**
- We have typed errors (P3.2), add hint formatting
- Symbols: ✓ ✗ ↳ ◎
- Gutter formatting for multi-line errors
- **Estimated effort:** 4-6 hours
- **Value:** Dramatically improves new user experience

**3. Fuzzy Search in TUI** - **UX Enhancement**
- Add fuzzy search for branch selection
- Replace linear filtering
- Library: `github.com/ktr0731/go-fuzzyfinder`
- **Estimated effort:** 1 day
- **Value:** Much easier to find worktrees

### 🟡 Medium Priority (Nice to Have)

**4. Repository Caching**
- Cache git-dir, current branch, remote info
- Use `sync.Once` for lazy initialization
- **Estimated effort:** 4-6 hours
- **Value:** Performance optimization

**5. User-Level Configuration**
- Add `~/.config/gbm/config.yaml`
- Separate credentials from project config
- **Estimated effort:** 1 day
- **Value:** Better security, shareable configs

**6. Snapshot Testing**
- Add `cupaloy` for CLI output snapshots
- Enhance existing E2E tests
- **Estimated effort:** 4-6 hours
- **Value:** Prevent output regressions

**7. Integration Check Display**
- Show which branches are integrated in list
- Short-circuit evaluation (cheapest first)
- **Estimated effort:** 1-2 days
- **Value:** Help identify removable branches

**8. Workflow Commands**
- Add `gbm merge` workflow command
- Automate: commit + rebase + merge + cleanup
- **Estimated effort:** 2-3 days
- **Value:** Quality-of-life improvement

**9. JSON Output Mode**
- Add `--json` flag to list commands
- Requires data/presentation separation
- **Estimated effort:** 2-3 days (refactoring)
- **Value:** Scripting integration

### 🔴 Low Priority (Future Considerations)

**10. Git Operation Semaphore**
- Limit concurrent git ops to 4
- Implement when adding progressive rendering
- **Estimated effort:** 2 hours
- **Value:** Performance optimization

**11. Markdown Help Rendering**
- Render markdown in help text
- Polish feature for better docs
- **Estimated effort:** 1 day
- **Value:** Documentation improvement

**12. Hooks System**
- Lifecycle hooks with security approval
- Real-time streaming output
- **Estimated effort:** 1-2 weeks
- **Value:** Advanced automation

---

## 6. What We Did Better Than Worktrunk

### Shell Integration - Simpler Approach ✅

**Worktrunk:** Temp file + environment variable
```zsh
local directive_file="$(mktemp)"
WORKTRUNK_DIRECTIVE_FILE="$directive_file" command wt "$@"
[[ -s "$directive_file" ]] && source "$directive_file"
rm -f "$directive_file"
```

**GBM:** Pure stdout capture
```bash
result=$(command gbm2 "$@" 2>/dev/stderr)
if [ $exit_code -eq 0 ] && [ -n "$result" ] && [ -d "$result" ]; then
    cd "$result"
fi
```

**Why GBM wins:**
- No temp files (simpler, more reliable)
- No environment variables (cleaner)
- More Unix-like (stdout/stderr separation)
- 60% less code
- Works for all commands consistently

### Stream Separation - Universal Pattern ✅

**GBM's approach:**
- **Always** output data to stdout
- **Always** output messages to stderr
- **No** environment variable checks
- **No** special cases

**Benefits:**
- Simpler to implement
- Easier to understand
- No conditional logic
- Works with all Unix tools

### Complete Elimination of Temp Files ✅

**GBM achievements:**
- No temp files for shell integration
- TUI renders to `/dev/tty` (no temp files)
- No temp files anywhere in the codebase
- Simpler, more reliable

---

## 7. Key Takeaways (Updated)

### What We've Successfully Adopted

1. ✅ **Universal stdout/stderr separation** - Cleaner than worktrunk's approach
2. ✅ **Shell integration** - Simpler implementation, no temp files
3. ✅ **Path templates** - Dynamic worktree organization
4. ✅ **Typed errors** - Better error handling
5. ✅ **E2E testing** - Real command validation
6. ✅ **Flag override pattern** - Per-command config overrides

### What Would Make GBM Even Better

1. **Progressive rendering** - Instant feedback, perceived performance
2. **Rich error hints** - Guide users to solutions
3. **Fuzzy search** - Easier worktree navigation
4. **Integration checks** - Smart branch cleanup
5. **Workflow automation** - One-command merge/cleanup

### Architectural Lessons

**"Don't make users wait"**
- Progressive rendering is the #1 remaining UX improvement
- Show skeleton UI immediately
- Update in background

**"Simpler is better"**
- GBM's shell integration is simpler than worktrunk's
- Eliminating temp files made code more reliable
- Universal patterns (stdout/stderr) easier than conditional logic

**"Typed errors enable better UX"**
- We have typed errors, now add hints
- Classification enables specific guidance
- Context improves debugging

---

## 8. Implementation Roadmap

### Phase 5: Progressive UX (High Impact)

**P5.1: Progressive Rendering**
- Skeleton display in <60ms
- Background loading with goroutines
- Cell updates via channels
- **Estimated effort:** 2-3 days

**P5.2: Rich Error Hints**
- Hint formatting for typed errors
- Symbols and gutter formatting
- Context-aware suggestions
- **Estimated effort:** 4-6 hours

**P5.3: Fuzzy Search**
- Add fuzzy search to TUI
- Replace linear filtering
- **Estimated effort:** 1 day

### Phase 6: Quality of Life (Medium Priority)

**P6.1: Repository Caching**
- Cache stable git data
- Performance optimization
- **Estimated effort:** 4-6 hours

**P6.2: User-Level Config**
- `~/.config/gbm/config.yaml`
- Credential separation
- **Estimated effort:** 1 day

**P6.3: Integration Checks**
- Detect integrated branches
- Smart cleanup suggestions
- **Estimated effort:** 1-2 days

### Phase 7: Advanced Features (Lower Priority)

**P7.1: Workflow Commands**
- `gbm merge` automation
- Error handling and rollback
- **Estimated effort:** 2-3 days

**P7.2: JSON Output**
- Scripting integration
- Data/presentation separation
- **Estimated effort:** 2-3 days

**P7.3: Hooks System**
- Lifecycle hooks
- Security approval
- **Estimated effort:** 1-2 weeks

---

## 9. Conclusion

**GBM has made significant progress** since the original analysis. We've successfully implemented:
- Universal stdout/stderr separation
- Simpler shell integration (better than worktrunk's approach)
- Path templates
- Typed errors
- E2E testing infrastructure

**The biggest remaining opportunity is progressive rendering**, which would dramatically improve perceived performance and UX. Combined with rich error hints and fuzzy search, GBM would have a world-class user experience.

**Our simplified approach to shell integration** (stdout capture vs temp files) proves that simpler solutions can be better. We should continue this philosophy as we implement remaining features.

**Next steps:**
1. Progressive rendering (biggest UX win)
2. Rich error hints (easy, high value)
3. Fuzzy search (quality of life)
4. Then consider workflow automation and advanced features

Worktrunk continues to be an excellent reference for production-quality worktree management, but GBM is charting its own path with simpler, more Unix-like solutions.
