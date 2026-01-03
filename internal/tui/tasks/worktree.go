package tasks

import (
	"fmt"
	"time"

	"gbm/internal/tui/context"

	tea "github.com/charmbracelet/bubbletea"
)

// TaskFunc defines a function that executes a task operation
type TaskFunc func() error

// OnCompleteFunc is called after a task completes successfully
type OnCompleteFunc func() tea.Msg

// ExecutableTask defines a task that can be executed asynchronously
type ExecutableTask struct {
	// Id uniquely identifies this task
	Id string

	// StartText is shown when the task begins
	StartText string

	// FinishedText is shown when the task completes
	FinishedText string

	// Execute is the function that performs the operation
	Execute TaskFunc

	// OnComplete is called after successful execution (optional)
	OnComplete OnCompleteFunc
}

// ToContextTask converts an ExecutableTask to a context.Task
func (t ExecutableTask) ToContextTask() context.Task {
	return context.Task{
		Id:           t.Id,
		StartText:    t.StartText,
		FinishedText: t.FinishedText,
		State:        context.TaskStart,
		StartTime:    time.Now(),
	}
}

// FireTask executes a task asynchronously and returns a Bubble Tea command that:
// 1. Sends TaskStartMsg immediately to show spinner
// 2. Executes the task in the background
// 3. Sends TaskFinishedMsg when complete (with error if failed)
// 4. Calls OnComplete callback (if provided)
//
// The returned command is a Bubble Tea Batch that contains:
// - A sync command that sends TaskStartMsg (shows spinner immediately)
// - An async command that executes the task and sends TaskFinishedMsg
func FireTask(ctx *context.ProgramContext, task ExecutableTask) tea.Cmd {
	// Return a Batch command containing:
	// 1. Immediate TaskStartMsg (shows spinner right away)
	// 2. Async execution that sends TaskFinishedMsg when done
	return tea.Batch(
		// 1. Show spinner immediately
		func() tea.Msg {
			return context.TaskStartMsg{Task: task.ToContextTask()}
		},

		// 2. Execute async in background
		func() tea.Msg {
			// Execute the task
			err := task.Execute()

			// Prepare the completion task
			finishedTask := task.ToContextTask()
			finishedTask.State = context.TaskFinished
			finishedTask.FinishedTime = ptrTime(time.Now())

			if err != nil {
				finishedTask.State = context.TaskError
				finishedTask.Error = err
			}

			// Build list of messages to send
			msgs := []tea.Msg{context.TaskFinishedMsg{Task: finishedTask}}

			// Add callback message if provided
			if task.OnComplete != nil {
				msgs = append(msgs, task.OnComplete())
			}

			// Return batch of all messages
			return tea.Batch(msgsToBatch(msgs)...)()
		},
	)
}

// msgsToBatch converts a slice of tea.Msg to a slice of tea.Cmd
func msgsToBatch(msgs []tea.Msg) []tea.Cmd {
	cmds := make([]tea.Cmd, len(msgs))
	for i, msg := range msgs {
		m := msg // capture in closure
		cmds[i] = func() tea.Msg {
			return m
		}
	}
	return cmds
}

// ptrTime is a helper to create a pointer to a time.Time
func ptrTime(t time.Time) *time.Time {
	return &t
}

// Common task completion messages
type RefreshWorktreesMsg struct{}
type WorktreeCreatedMsg struct{ Name string }
type WorktreeRemovedMsg struct{ Name string }

// Ensure these implement tea.Msg
var (
	_ tea.Msg = RefreshWorktreesMsg{}
	_ tea.Msg = WorktreeCreatedMsg{}
	_ tea.Msg = WorktreeRemovedMsg{}
)

// WorktreeTaskOptions provides optional configuration for worktree tasks
type WorktreeTaskOptions struct {
	// OnSuccess is called after successful completion
	OnSuccess OnCompleteFunc

	// TaskId overrides the default task ID (useful for testing)
	TaskId string
}

// AddWorktree creates an async task for adding a new worktree
// Parameters:
//   - ctx: Program context with git service
//   - name: Worktree name (e.g., "feature-x")
//   - branch: Branch name (e.g., "feature/x")
//   - baseBranch: Base branch for new branches (e.g., "main")
//   - createBranch: Whether to create the branch (vs use existing)
//   - opts: Optional task configuration
func AddWorktree(ctx *context.ProgramContext, name, branch, baseBranch string, createBranch bool, opts *WorktreeTaskOptions) tea.Cmd {
	if opts == nil {
		opts = &WorktreeTaskOptions{}
	}

	taskId := opts.TaskId
	if taskId == "" {
		taskId = fmt.Sprintf("worktree_add_%s", name)
	}

	task := ExecutableTask{
		Id:           taskId,
		StartText:    fmt.Sprintf("Creating worktree '%s'...", name),
		FinishedText: fmt.Sprintf("Worktree '%s' created", name),
		Execute: func() error {
			// git.Service.AddWorktree signature:
			// AddWorktree(worktreesDir, worktreeName, branchName string, createBranch bool, baseBranch string, dryRun bool)
			_, err := ctx.GitService.AddWorktree(ctx.WorktreeDir, name, branch, createBranch, baseBranch, false)
			return err
		},
	}

	// Set callback if provided
	if opts.OnSuccess != nil {
		task.OnComplete = opts.OnSuccess
	} else {
		task.OnComplete = func() tea.Msg {
			return WorktreeCreatedMsg{Name: name}
		}
	}

	return FireTask(ctx, task)
}

// RemoveWorktree creates an async task for removing a worktree
// Parameters:
//   - ctx: Program context with git service
//   - name: Worktree name to remove
//   - opts: Optional task configuration
func RemoveWorktree(ctx *context.ProgramContext, name string, opts *WorktreeTaskOptions) tea.Cmd {
	if opts == nil {
		opts = &WorktreeTaskOptions{}
	}

	taskId := opts.TaskId
	if taskId == "" {
		taskId = fmt.Sprintf("worktree_remove_%s", name)
	}

	task := ExecutableTask{
		Id:           taskId,
		StartText:    fmt.Sprintf("Removing worktree '%s'...", name),
		FinishedText: fmt.Sprintf("Worktree '%s' removed", name),
		Execute: func() error {
			// git.Service.RemoveWorktree signature:
			// RemoveWorktree(worktreeName string, force bool, dryRun bool) (*Worktree, error)
			_, err := ctx.GitService.RemoveWorktree(name, false, false)
			return err
		},
	}

	// Set callback if provided
	if opts.OnSuccess != nil {
		task.OnComplete = opts.OnSuccess
	} else {
		task.OnComplete = func() tea.Msg {
			return WorktreeRemovedMsg{Name: name}
		}
	}

	return FireTask(ctx, task)
}

// ListWorktrees creates an async task for listing all worktrees
func ListWorktrees(ctx *context.ProgramContext, opts *WorktreeTaskOptions) tea.Cmd {
	if opts == nil {
		opts = &WorktreeTaskOptions{}
	}

	taskId := opts.TaskId
	if taskId == "" {
		taskId = "worktree_list"
	}

	task := ExecutableTask{
		Id:           taskId,
		StartText:    "Loading worktrees...",
		FinishedText: "Worktrees loaded",
		Execute: func() error {
			// This is a dry-run - the actual list is fetched separately
			// Just verify the git service is accessible
			if ctx.GitService == nil {
				return fmt.Errorf("git service not available")
			}
			return nil
		},
	}

	// Set callback if provided
	if opts.OnSuccess != nil {
		task.OnComplete = opts.OnSuccess
	} else {
		task.OnComplete = func() tea.Msg {
			return RefreshWorktreesMsg{}
		}
	}

	return FireTask(ctx, task)
}

// PullWorktree creates an async task for pulling latest changes in a worktree
// Parameters:
//   - ctx: Program context with git service
//   - worktreePath: Full path to the worktree
//   - opts: Optional task configuration
func PullWorktree(ctx *context.ProgramContext, worktreePath string, opts *WorktreeTaskOptions) tea.Cmd {
	if opts == nil {
		opts = &WorktreeTaskOptions{}
	}

	taskId := opts.TaskId
	if taskId == "" {
		taskId = fmt.Sprintf("worktree_pull_%s", worktreePath)
	}

	task := ExecutableTask{
		Id:           taskId,
		StartText:    "Pulling latest changes...",
		FinishedText: "Updated",
		Execute: func() error {
			// git.Service.PullWorktree signature:
			// PullWorktree(worktreePath string, dryRun bool) error
			return ctx.GitService.PullWorktree(worktreePath, false)
		},
	}

	// Set callback if provided
	if opts.OnSuccess != nil {
		task.OnComplete = opts.OnSuccess
	} else {
		task.OnComplete = func() tea.Msg {
			return RefreshWorktreesMsg{}
		}
	}

	return FireTask(ctx, task)
}

// PushWorktree creates an async task for pushing changes in a worktree
// Parameters:
//   - ctx: Program context with git service
//   - worktreePath: Full path to the worktree
//   - opts: Optional task configuration
func PushWorktree(ctx *context.ProgramContext, worktreePath string, opts *WorktreeTaskOptions) tea.Cmd {
	if opts == nil {
		opts = &WorktreeTaskOptions{}
	}

	taskId := opts.TaskId
	if taskId == "" {
		taskId = fmt.Sprintf("worktree_push_%s", worktreePath)
	}

	task := ExecutableTask{
		Id:           taskId,
		StartText:    "Pushing changes...",
		FinishedText: "Pushed",
		Execute: func() error {
			// git.Service.PushWorktree signature:
			// PushWorktree(worktreePath string, dryRun bool) error
			return ctx.GitService.PushWorktree(worktreePath, false)
		},
	}

	// Set callback if provided
	if opts.OnSuccess != nil {
		task.OnComplete = opts.OnSuccess
	} else {
		task.OnComplete = func() tea.Msg {
			return RefreshWorktreesMsg{}
		}
	}

	return FireTask(ctx, task)
}
