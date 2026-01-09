package worktrees

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"gbm/pkg/tui"
	"gbm/pkg/tui/async"
)

// StatusLoadedMsg signals that a status has been loaded for a worktree.
type StatusLoadedMsg struct {
	Name   string
	Path   string
	Status *tui.BranchStatus
	Error  error
}

// StatusLoader manages async loading of branch status for worktrees.
type StatusLoader struct {
	git        tui.GitService
	evaluators map[string]*async.Eval[*tui.BranchStatus]
}

// NewStatusLoader creates a new StatusLoader with the given GitService.
func NewStatusLoader(git tui.GitService) *StatusLoader {
	return &StatusLoader{
		git:        git,
		evaluators: make(map[string]*async.Eval[*tui.BranchStatus]),
	}
}

// LoadStatus returns a Cmd that loads status for a single worktree.
// Caches the result and returns it in subsequent calls.
func (sl *StatusLoader) LoadStatus(name, path string) tea.Cmd {
	key := path

	// Get or create evaluator for this path
	evaluator, exists := sl.evaluators[key]
	if !exists {
		evaluator = async.New(func() (*tui.BranchStatus, error) {
			return sl.git.GetBranchStatus(path)
		})
		sl.evaluators[key] = evaluator
	}

	return func() tea.Msg {
		status, err := evaluator.Get()
		return StatusLoadedMsg{
			Name:   name,
			Path:   path,
			Status: status,
			Error:  err,
		}
	}
}

// LoadAll returns a Cmd that loads status for multiple worktrees concurrently.
func (sl *StatusLoader) LoadAll(worktrees []tui.Worktree) tea.Cmd {
	return func() tea.Msg {
		// Load all statuses (sequentially, each sends its own message)
		for _, wt := range worktrees {
			// Trigger async load for each
			// This returns immediately as the command queues up the loads
			sl.LoadStatus(wt.Name, wt.Path)()
		}
		return nil
	}
}

// Refresh invalidates the cached status for a worktree and reloads it.
func (sl *StatusLoader) Refresh(name, path string) tea.Cmd {
	key := path
	if evaluator, exists := sl.evaluators[key]; exists {
		evaluator.Invalidate()
	}
	return sl.LoadStatus(name, path)
}

// IsLoading returns true if status is currently being loaded for the given path.
func (sl *StatusLoader) IsLoading(path string) bool {
	if evaluator, exists := sl.evaluators[path]; exists {
		return evaluator.IsLoading()
	}
	return false
}

// IsLoaded returns true if status has been successfully loaded for the given path.
func (sl *StatusLoader) IsLoaded(path string) bool {
	if evaluator, exists := sl.evaluators[path]; exists {
		return evaluator.IsLoaded()
	}
	return false
}

// GetStatus returns the cached status for a worktree, or error if not loaded.
func (sl *StatusLoader) GetStatus(path string) (*tui.BranchStatus, error) {
	if evaluator, exists := sl.evaluators[path]; exists {
		return evaluator.Get()
	}
	return nil, fmt.Errorf("status not loaded for path: %s", path)
}
