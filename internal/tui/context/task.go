package context

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// State represents the current state of a task
type State int

const (
	// TaskStart indicates a task has started
	TaskStart State = iota
	// TaskFinished indicates a task completed successfully
	TaskFinished
	// TaskError indicates a task failed with an error
	TaskError
)

// Task represents an asynchronous operation in the TUI.
// Tasks are used to show loading spinners and manage async operations
// like fetching worktrees, creating branches, etc.
//
// Based on gh-dash's task pattern for async operations.
type Task struct {
	// Id uniquely identifies this task
	Id string

	// StartText is shown when the task begins (e.g., "Loading worktrees...")
	StartText string

	// FinishedText is shown when the task completes (e.g., "Worktrees loaded")
	FinishedText string

	// State tracks the current state of the task
	State State

	// Error holds any error that occurred during execution
	Error error

	// StartTime records when the task started
	StartTime time.Time

	// FinishedTime records when the task completed (nil if still running)
	FinishedTime *time.Time
}

// TaskStartMsg is sent when a task begins execution.
// The TUI should start showing a spinner and the StartText.
type TaskStartMsg struct {
	Task Task
}

// TaskFinishedMsg is sent when a task completes successfully.
// The TUI should hide the spinner and optionally show FinishedText.
type TaskFinishedMsg struct {
	Task Task
}

// TaskErrorMsg is sent when a task fails.
// The TUI should hide the spinner and show the error.
type TaskErrorMsg struct {
	Task Task
}

// Ensure message types implement tea.Msg
var (
	_ tea.Msg = TaskStartMsg{}
	_ tea.Msg = TaskFinishedMsg{}
	_ tea.Msg = TaskErrorMsg{}
)
