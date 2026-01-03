package worktrees

import (
	"testing"

	"gbm/internal/git"
	tuicontext "gbm/internal/tui/context"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	gitSvc := git.NewService()
	ctx := tuicontext.NewProgramContext(gitSvc, nil, nil, "/test/repo", "/test/repo/worktrees")

	m := New(1, ctx, gitSvc)

	assert.Equal(t, 1, m.GetId(), "should have correct ID")
	assert.Equal(t, "worktrees", m.GetType(), "should be worktrees section")
	assert.Empty(t, m.Worktrees, "should start with no worktrees")
	assert.NotNil(t, m.TrackedBranches, "should initialize tracked branches map")
	assert.NotNil(t, m.BranchStatuses, "should initialize branch statuses map")
}

func TestFormatGitStatus(t *testing.T) {
	tests := []struct {
		name     string
		status   *git.BranchStatus
		expected string
	}{
		{
			name:     "nil status",
			status:   nil,
			expected: "—",
		},
		{
			name: "no remote",
			status: &git.BranchStatus{
				NoRemote: true,
			},
			expected: "?",
		},
		{
			name: "up to date",
			status: &git.BranchStatus{
				UpToDate: true,
			},
			expected: "✓",
		},
		{
			name: "ahead only",
			status: &git.BranchStatus{
				Ahead: 2,
			},
			expected: "↑ 2",
		},
		{
			name: "behind only",
			status: &git.BranchStatus{
				Behind: 1,
			},
			expected: "↓ 1",
		},
		{
			name: "ahead and behind",
			status: &git.BranchStatus{
				Ahead:  3,
				Behind: 2,
			},
			expected: "↕ 3↑2↓",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatGitStatus(tt.status)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestModelImplementsSection(t *testing.T) {
	gitSvc := git.NewService()
	ctx := tuicontext.NewProgramContext(gitSvc, nil, nil, "/test/repo", "/test/repo/worktrees")

	m := New(1, ctx, gitSvc)

	// Verify that Model implements Section interface methods
	assert.Equal(t, 1, m.GetId())
	assert.Equal(t, "worktrees", m.GetType())
	assert.Equal(t, 0, m.NumRows())

	// Test row navigation
	m.NextRow()
	assert.Equal(t, 0, m.CurrRow(), "should stay at 0 when no rows")

	m.PrevRow()
	assert.Equal(t, 0, m.CurrRow(), "should stay at 0 when no rows")
}

func TestUpdateWorktrees(t *testing.T) {
	gitSvc := git.NewService()
	ctx := tuicontext.NewProgramContext(gitSvc, nil, nil, "/test/repo", "/test/repo/worktrees")

	m := New(1, ctx, gitSvc)
	m.TrackedBranches = map[string]bool{
		"feature/tracked": true,
	}

	// Create test data
	worktrees := []git.Worktree{
		{
			Name:       "main",
			Path:       "/repo/worktrees/main",
			Branch:     "main",
			Commit:     "abc1234",
			IsBare:     false,
			BaseBranch: "main",
		},
		{
			Name:       "tracked",
			Path:       "/repo/worktrees/tracked",
			Branch:     "feature/tracked",
			Commit:     "def5678",
			IsBare:     false,
			BaseBranch: "main",
		},
		{
			Name:       "adhoc",
			Path:       "/repo/worktrees/adhoc",
			Branch:     "feature/adhoc",
			Commit:     "ghi9012",
			IsBare:     false,
			BaseBranch: "main",
		},
	}

	current := &worktrees[0] // main is current

	m.updateWorktrees(worktrees, current)

	// Verify worktrees loaded
	require.Equal(t, 3, len(m.Worktrees), "should have 3 worktrees")

	// Verify categorization: current first, then tracked, then ad hoc
	assert.Equal(t, "main", m.Worktrees[0].Name, "first should be current")
	assert.True(t, m.Worktrees[0].IsCurrent, "first should be marked current")

	assert.Equal(t, "tracked", m.Worktrees[1].Name, "second should be tracked")
	assert.Equal(t, "tracked", m.Worktrees[1].Kind, "tracked worktree should have kind 'tracked'")

	assert.Equal(t, "adhoc", m.Worktrees[2].Name, "third should be ad hoc")
	assert.Equal(t, "ad hoc", m.Worktrees[2].Kind, "ad hoc worktree should have kind 'ad hoc'")

	// Verify table was updated
	assert.Equal(t, 3, m.NumRows(), "table should have 3 rows")
	assert.Contains(t, m.BaseModel.Table.Rows()[0][0], "*", "current worktree should have * prefix")
}

func TestUpdateWorktrees_SkipsBare(t *testing.T) {
	gitSvc := git.NewService()
	ctx := tuicontext.NewProgramContext(gitSvc, nil, nil, "/test/repo", "/test/repo/worktrees")

	m := New(1, ctx, gitSvc)

	worktrees := []git.Worktree{
		{
			Name:       ".git",
			Path:       "/repo/.git",
			Branch:     "",
			Commit:     "",
			IsBare:     true,
			BaseBranch: "",
		},
		{
			Name:       "feature",
			Path:       "/repo/worktrees/feature",
			Branch:     "feature/ABC-123",
			Commit:     "abc1234",
			IsBare:     false,
			BaseBranch: "main",
		},
	}

	m.updateWorktrees(worktrees, nil)

	// Should skip bare repo
	assert.Equal(t, 1, len(m.Worktrees), "should skip bare repository")
	assert.Equal(t, "feature", m.Worktrees[0].Name)
}

func TestDeleteConfirmedMsg(t *testing.T) {
	// Verify DeleteConfirmedMsg can be created
	msg := DeleteConfirmedMsg{WorktreeName: "feature-x"}
	assert.Equal(t, "feature-x", msg.WorktreeName)
}

func TestRefreshWorktreesMsg(t *testing.T) {
	// Verify RefreshWorktreesMsg can be created
	msg := RefreshWorktreesMsg{}
	assert.NotNil(t, msg)
}
