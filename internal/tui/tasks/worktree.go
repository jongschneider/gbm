package tasks

import (
	"fmt"
	"time"

	tuicontext "gbm/internal/tui/context"

	tea "github.com/charmbracelet/bubbletea"
)

// TaskFunc is a function that executes a task and returns an error if it fails
type TaskFunc func() error

// TaskDefinition defines a task to be executed asynchronously
type TaskDefinition struct {
	Id           string
	StartText    string
	FinishedText string
	Execute      TaskFunc
	OnComplete   tea.Cmd
}

// fireTask executes a task asynchronously and returns messages for start, finish, and completion.
// This is the core pattern for async operations in the TUI.
//
// Flow:
//  1. Immediately sends TaskStartMsg (shows spinner)
//  2. Executes the task function async
//  3. Sends TaskFinishedMsg when done (hides spinner)
//  4. Calls OnComplete callback if provided
//
// Based on gh-dash's task execution pattern.
func fireTask(task TaskDefinition) tea.Cmd {
	return tea.Batch(
		// 1. Show spinner immediately
		func() tea.Msg {
			return tuicontext.TaskStartMsg{
				Task: tuicontext.Task{
					Id:        task.Id,
					StartText: task.StartText,
					State:     tuicontext.TaskStart,
					StartTime: time.Now(),
				},
			}
		},

		// 2. Execute async
		func() tea.Msg {
			err := task.Execute()

			finishedTime := time.Now()
			finishedTask := tuicontext.Task{
				Id:           task.Id,
				StartText:    task.StartText,
				FinishedText: task.FinishedText,
				State:        tuicontext.TaskFinished,
				StartTime:    time.Now(), // Note: This won't match StartMsg time, but that's ok
				FinishedTime: &finishedTime,
			}

			if err != nil {
				finishedTask.State = tuicontext.TaskError
				finishedTask.Error = err
			}

			// Return both the finished message and the completion callback
			return tea.Batch(
				func() tea.Msg {
					return tuicontext.TaskFinishedMsg{Task: finishedTask}
				},
				task.OnComplete,
			)
		},
	)
}

// AddWorktree creates a task for adding a new worktree.
// This wraps git.Service.AddWorktree() in an async task with spinner.
//
// Parameters:
//   - ctx: ProgramContext with git service and pre-resolved WorktreeDir
//   - name: Worktree name
//   - branch: Branch name
//   - createBranch: Whether to create the branch
//   - baseBranch: Base branch for new branches (e.g., "main")
//
// Returns:
//   - tea.Cmd that executes the task asynchronously
//
// Note: WorktreeDir is obtained from ctx.WorktreeDir (pre-resolved by caller from config)
//
// Example:
//
//	cmd := tasks.AddWorktree(ctx, "feature-x", "feature/x", true, "main")
//	return m, cmd
func AddWorktree(ctx *tuicontext.ProgramContext, name, branch string, createBranch bool, baseBranch string) tea.Cmd {
	taskId := fmt.Sprintf("worktree_add_%s", name)

	return fireTask(TaskDefinition{
		Id:           taskId,
		StartText:    fmt.Sprintf("Creating worktree '%s'...", name),
		FinishedText: fmt.Sprintf("Worktree '%s' created", name),
		Execute: func() error {
			if ctx.GitService == nil {
				return fmt.Errorf("git service not initialized")
			}

			if ctx.WorktreeDir == "" {
				return fmt.Errorf("worktree directory not configured")
			}

			// Call the git service to add the worktree
			// WorktreeDir is pre-resolved by the caller from config
			_, err := ctx.GitService.AddWorktree(ctx.WorktreeDir, name, branch, createBranch, baseBranch, false)
			return err
		},
		OnComplete: func() tea.Msg {
			// After worktree is created, trigger a refresh of the worktree list
			return RefreshWorktreesMsg{}
		},
	})
}

// RemoveWorktree creates a task for removing a worktree.
// This wraps git.Service.RemoveWorktree() in an async task with spinner.
//
// Parameters:
//   - ctx: ProgramContext with git service
//   - name: Worktree name to remove
//   - force: Force removal without checking clean status
//
// Returns:
//   - tea.Cmd that executes the task asynchronously
//
// Example:
//
//	cmd := tasks.RemoveWorktree(ctx, "feature-x", false)
//	return m, cmd
func RemoveWorktree(ctx *tuicontext.ProgramContext, name string, force bool) tea.Cmd {
	taskId := fmt.Sprintf("worktree_remove_%s", name)

	return fireTask(TaskDefinition{
		Id:           taskId,
		StartText:    fmt.Sprintf("Removing worktree '%s'...", name),
		FinishedText: fmt.Sprintf("Worktree '%s' removed", name),
		Execute: func() error {
			if ctx.GitService == nil {
				return fmt.Errorf("git service not initialized")
			}

			if name == "" {
				return fmt.Errorf("worktree name cannot be empty")
			}

			// Call the git service to remove the worktree
			_, err := ctx.GitService.RemoveWorktree(name, force, false)
			return err
		},
		OnComplete: func() tea.Msg {
			// After removal, refresh the worktree list
			return RefreshWorktreesMsg{}
		},
	})
}

// FetchRemote creates a task for fetching from remote.
// This wraps git.Service.Fetch() in an async task with spinner.
//
// Parameters:
//   - ctx: ProgramContext with git service
//
// Returns:
//   - tea.Cmd that executes the task asynchronously
//
// Example:
//
//	cmd := tasks.FetchRemote(ctx)
//	return m, cmd
func FetchRemote(ctx *tuicontext.ProgramContext) tea.Cmd {
	taskId := "fetch_remote"

	return fireTask(TaskDefinition{
		Id:           taskId,
		StartText:    "Fetching from remote...",
		FinishedText: "Fetch complete",
		Execute: func() error {
			if ctx.GitService == nil {
				return fmt.Errorf("git service not initialized")
			}

			// Call the git service to fetch
			return ctx.GitService.Fetch(false)
		},
		OnComplete: func() tea.Msg {
			// After fetch, refresh the worktree list
			return RefreshWorktreesMsg{}
		},
	})
}

// PullWorktree creates a task for pulling changes in a worktree.
// This wraps git.Service.PullWorktree() in an async task with spinner.
//
// Parameters:
//   - ctx: ProgramContext with git service
//   - worktreePath: Path to the worktree
//
// Returns:
//   - tea.Cmd that executes the task asynchronously
//
// Example:
//
//	cmd := tasks.PullWorktree(ctx, "/path/to/worktree")
//	return m, cmd
func PullWorktree(ctx *tuicontext.ProgramContext, worktreePath string) tea.Cmd {
	taskId := fmt.Sprintf("pull_%s", worktreePath)

	return fireTask(TaskDefinition{
		Id:           taskId,
		StartText:    "Pulling latest changes...",
		FinishedText: "Pull complete",
		Execute: func() error {
			if ctx.GitService == nil {
				return fmt.Errorf("git service not initialized")
			}

			if worktreePath == "" {
				return fmt.Errorf("worktree path cannot be empty")
			}

			// Call the git service to pull
			return ctx.GitService.PullWorktree(worktreePath, false)
		},
		OnComplete: func() tea.Msg {
			// After pull, refresh the worktree status
			return RefreshWorktreesMsg{}
		},
	})
}

// PushWorktree creates a task for pushing changes in a worktree.
// This wraps git.Service.PushWorktree() in an async task with spinner.
//
// Parameters:
//   - ctx: ProgramContext with git service
//   - worktreePath: Path to the worktree
//
// Returns:
//   - tea.Cmd that executes the task asynchronously
//
// Example:
//
//	cmd := tasks.PushWorktree(ctx, "/path/to/worktree")
//	return m, cmd
func PushWorktree(ctx *tuicontext.ProgramContext, worktreePath string) tea.Cmd {
	taskId := fmt.Sprintf("push_%s", worktreePath)

	return fireTask(TaskDefinition{
		Id:           taskId,
		StartText:    "Pushing changes...",
		FinishedText: "Push complete",
		Execute: func() error {
			if ctx.GitService == nil {
				return fmt.Errorf("git service not initialized")
			}

			if worktreePath == "" {
				return fmt.Errorf("worktree path cannot be empty")
			}

			// Call the git service to push
			return ctx.GitService.PushWorktree(worktreePath, false)
		},
		OnComplete: func() tea.Msg {
			// After push, refresh the worktree status
			return RefreshWorktreesMsg{}
		},
	})
}

// ListWorktrees creates a task for listing all worktrees.
// This wraps git.Service.ListWorktrees() in an async task with spinner.
//
// Parameters:
//   - ctx: ProgramContext with git service
//
// Returns:
//   - tea.Cmd that executes the task asynchronously
//
// Example:
//
//	cmd := tasks.ListWorktrees(ctx)
//	return m, cmd
func ListWorktrees(ctx *tuicontext.ProgramContext) tea.Cmd {
	taskId := "list_worktrees"

	return fireTask(TaskDefinition{
		Id:           taskId,
		StartText:    "Loading worktrees...",
		FinishedText: "Worktrees loaded",
		Execute: func() error {
			if ctx.GitService == nil {
				return fmt.Errorf("git service not initialized")
			}

			// Call the git service to list worktrees
			// We don't use the result here, just validate the operation succeeds
			_, err := ctx.GitService.ListWorktrees(false)
			return err
		},
		OnComplete: func() tea.Msg {
			// After listing, send a refresh message
			return RefreshWorktreesMsg{}
		},
	})
}

// RefreshWorktreesMsg is sent after a worktree operation completes
// to trigger a refresh of the worktree list
type RefreshWorktreesMsg struct{}
