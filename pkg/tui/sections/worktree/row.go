// Package worktrees provides the worktree list section for TUI.
package worktrees

import (
	"fmt"

	"gbm/pkg/tui"
	"gbm/pkg/tui/components/table"
)

// WorktreeRow represents a worktree in the list view with display and state information.
type WorktreeRow struct {
	Name    string              // Worktree name
	Branch  string              // Branch name
	Path    string              // Absolute path to worktree
	Kind    string              // "bare" or "linked"
	IsCurrent bool              // True if this is the current worktree
	Status  *tui.BranchStatus   // Branch sync status (nil while loading)
	Loading bool                // True while status is being fetched
	Error   error               // Error from status fetch (if any)
}

// ToTableRow converts a WorktreeRow to a table.Row for display.
func (w *WorktreeRow) ToTableRow() table.Row {
	// Format name with current indicator
	name := w.Name
	if w.IsCurrent {
		name = "* " + name
	}

	// Format status symbol
	status := formatStatus(w.Status, w.Loading, w.Error)

	return table.Row{
		Cells: []string{
			name,
			w.Branch,
			w.Kind,
			status,
		},
		Data: w,
	}
}

// formatStatus returns a human-readable status symbol for the branch.
// Shows:
// - '⋯' while loading
// - '✗' for errors
// - '—' for not applicable (no status available)
// - '✓' for up-to-date
// - '?' for no remote tracking branch
// - '↑ N' for ahead of remote
// - '↓ N' for behind remote
// - '↕ N↑M↓' for diverged (ahead and behind)
func formatStatus(status *tui.BranchStatus, loading bool, err error) string {
	if loading {
		return "⋯"
	}

	if err != nil {
		return "✗"
	}

	if status == nil {
		return "—"
	}

	if status.NoRemote {
		return "?"
	}

	if status.UpToDate {
		return "✓"
	}

	// Both ahead and behind (diverged)
	if status.Ahead > 0 && status.Behind > 0 {
		return fmt.Sprintf("↕ %d↑%d↓", status.Ahead, status.Behind)
	}

	// Ahead only
	if status.Ahead > 0 {
		return fmt.Sprintf("↑ %d", status.Ahead)
	}

	// Behind only
	if status.Behind > 0 {
		return fmt.Sprintf("↓ %d", status.Behind)
	}

	// Shouldn't reach here, but default to up-to-date
	return "✓"
}

// NewWorktreeRow creates a new WorktreeRow from a tui.Worktree.
func NewWorktreeRow(wt tui.Worktree, isCurrent bool) *WorktreeRow {
	kind := "linked"
	if wt.IsBare {
		kind = "bare"
	}

	return &WorktreeRow{
		Name:      wt.Name,
		Branch:    wt.Branch,
		Path:      wt.Path,
		Kind:      kind,
		IsCurrent: isCurrent,
		Status:    nil,
		Loading:   false,
		Error:     nil,
	}
}
