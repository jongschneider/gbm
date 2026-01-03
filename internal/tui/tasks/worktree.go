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
//   - ctx: ProgramContext with git service
//   - name: Worktree name
//   - branch: Branch name
//   - createBranch: Whether to create the branch
//
// Returns:
//   - tea.Cmd that executes the task asynchronously
//
// Example:
//
//	cmd := tasks.AddWorktree(ctx, "feature-x", "feature/x", true)
//	return m, cmd
func AddWorktree(ctx *tuicontext.ProgramContext, name, branch string, createBranch bool) tea.Cmd {
	taskId := fmt.Sprintf("worktree_add_%s", name)

	return fireTask(TaskDefinition{
		Id:           taskId,
		StartText:    fmt.Sprintf("Creating worktree '%s'...", name),
		FinishedText: fmt.Sprintf("Worktree '%s' created", name),
		Execute: func() error {
			// Call the git service to add the worktree
			// Note: We'll need to determine the worktree path and other details
			// For now, this is a placeholder that shows the pattern
			return fmt.Errorf("not yet implemented: would call ctx.GitService.AddWorktree(...)")
		},
		OnComplete: func() tea.Msg {
			// After worktree is created, we might want to refresh the worktree list
			// For now, return a custom message
			return RefreshWorktreesMsg{}
		},
	})
}

// RefreshWorktreesMsg is sent after a worktree operation completes
// to trigger a refresh of the worktree list
type RefreshWorktreesMsg struct{}
