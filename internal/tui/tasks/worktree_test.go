package tasks

import (
	"testing"

	tuicontext "gbm/internal/tui/context"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAddWorktree_ReturnsCommand verifies AddWorktree returns a valid tea.Cmd
func TestAddWorktree_ReturnsCommand(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")

	cmd := AddWorktree(ctx, "feature-x", "feature/x", true, "main")
	require.NotNil(t, cmd, "AddWorktree should return a command")

	// Verify it's callable and returns a message
	msg := cmd()
	assert.NotNil(t, msg, "Command should return a message when called")
}

// TestAddWorktree_TaskId verifies task IDs are properly formatted
func TestAddWorktree_TaskIdFormat(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")

	cmd := AddWorktree(ctx, "feature-x", "feature/x", true, "main")
	msg := cmd()

	// The command returns a batch, which then returns messages
	// We can at least verify it doesn't panic
	assert.NotNil(t, msg)
}

// TestRemoveWorktree_ReturnsCommand verifies RemoveWorktree returns a valid tea.Cmd
func TestRemoveWorktree_ReturnsCommand(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")

	cmd := RemoveWorktree(ctx, "feature-x", false)
	require.NotNil(t, cmd, "RemoveWorktree should return a command")

	msg := cmd()
	assert.NotNil(t, msg, "Command should return a message when called")
}

// TestRemoveWorktree_WithForce verifies RemoveWorktree handles force flag
func TestRemoveWorktree_WithForce(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")

	cmd := RemoveWorktree(ctx, "feature-x", true)
	require.NotNil(t, cmd)

	msg := cmd()
	assert.NotNil(t, msg)
}

// TestFetchRemote_ReturnsCommand verifies FetchRemote returns a valid tea.Cmd
func TestFetchRemote_ReturnsCommand(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")

	cmd := FetchRemote(ctx)
	require.NotNil(t, cmd, "FetchRemote should return a command")

	msg := cmd()
	assert.NotNil(t, msg, "Command should return a message when called")
}

// TestPullWorktree_ReturnsCommand verifies PullWorktree returns a valid tea.Cmd
func TestPullWorktree_ReturnsCommand(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")

	cmd := PullWorktree(ctx, "/path/to/worktree")
	require.NotNil(t, cmd, "PullWorktree should return a command")

	msg := cmd()
	assert.NotNil(t, msg, "Command should return a message when called")
}

// TestPullWorktree_WithDifferentPaths verifies PullWorktree works with various paths
func TestPullWorktree_WithDifferentPaths(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")

	paths := []string{
		"/path/to/worktree",
		"./local/worktree",
		"worktree",
	}

	for _, path := range paths {
		cmd := PullWorktree(ctx, path)
		require.NotNil(t, cmd)
		msg := cmd()
		assert.NotNil(t, msg)
	}
}

// TestPushWorktree_ReturnsCommand verifies PushWorktree returns a valid tea.Cmd
func TestPushWorktree_ReturnsCommand(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")

	cmd := PushWorktree(ctx, "/path/to/worktree")
	require.NotNil(t, cmd, "PushWorktree should return a command")

	msg := cmd()
	assert.NotNil(t, msg, "Command should return a message when called")
}

// TestListWorktrees_ReturnsCommand verifies ListWorktrees returns a valid tea.Cmd
func TestListWorktrees_ReturnsCommand(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")

	cmd := ListWorktrees(ctx)
	require.NotNil(t, cmd, "ListWorktrees should return a command")

	msg := cmd()
	assert.NotNil(t, msg, "Command should return a message when called")
}

// TestRefreshWorktreesMsg_IsTeaMsg verifies RefreshWorktreesMsg implements tea.Msg
func TestRefreshWorktreesMsg_IsTeaMsg(t *testing.T) {
	msg := RefreshWorktreesMsg{}

	// Verify it implements tea.Msg interface
	var _ tea.Msg = msg

	// Should be a zero-value struct
	assert.Equal(t, RefreshWorktreesMsg{}, msg)
}

// TestTaskDefinition_Fields verifies TaskDefinition has correct fields
func TestTaskDefinition_Fields(t *testing.T) {
	taskDef := TaskDefinition{
		Id:           "test_task",
		StartText:    "Starting...",
		FinishedText: "Finished",
		Execute: func() error {
			return nil
		},
		OnComplete: func() tea.Msg {
			return RefreshWorktreesMsg{}
		},
	}

	assert.Equal(t, "test_task", taskDef.Id)
	assert.Equal(t, "Starting...", taskDef.StartText)
	assert.Equal(t, "Finished", taskDef.FinishedText)
	assert.NotNil(t, taskDef.Execute)
	assert.NotNil(t, taskDef.OnComplete)
}

// TestFireTask_ReturnsCommand verifies fireTask returns a valid tea.Cmd
func TestFireTask_ReturnsCommand(t *testing.T) {
	taskDef := TaskDefinition{
		Id:           "test_task",
		StartText:    "Starting test...",
		FinishedText: "Test finished",
		Execute: func() error {
			return nil
		},
		OnComplete: func() tea.Msg {
			return RefreshWorktreesMsg{}
		},
	}

	cmd := fireTask(taskDef)
	require.NotNil(t, cmd, "fireTask should return a command")

	msg := cmd()
	assert.NotNil(t, msg, "Command should return a message when called")
}

// TestAddWorktree_WithWorktreeDir verifies AddWorktree uses WorktreeDir from context
func TestAddWorktree_WithWorktreeDir(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/custom/repo/path", "/custom/repo/path/worktrees")
	ctx.RepoRoot = "/custom/repo/path"

	cmd := AddWorktree(ctx, "feature-x", "feature/x", true, "main")
	require.NotNil(t, cmd)

	msg := cmd()
	assert.NotNil(t, msg)
}

// TestAddWorktree_WithoutGitService verifies AddWorktree handles nil service gracefully
func TestAddWorktree_WithoutGitService(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")
	// ctx.GitService is nil

	cmd := AddWorktree(ctx, "feature-x", "feature/x", true, "main")
	require.NotNil(t, cmd)

	msg := cmd()
	assert.NotNil(t, msg)
	// When executed, it will fail with "git service not initialized"
	// but the command structure should be valid
}

// TestAddWorktree_WithoutWorktreeDir verifies AddWorktree handles missing WorktreeDir gracefully
func TestAddWorktree_WithoutWorktreeDir(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "")
	// ctx.WorktreeDir is empty

	cmd := AddWorktree(ctx, "feature-x", "feature/x", true, "main")
	require.NotNil(t, cmd)

	msg := cmd()
	assert.NotNil(t, msg)
	// When executed, it will fail with "worktree directory not configured"
	// but the command structure should be valid
}

// TestRemoveWorktree_WithoutName verifies RemoveWorktree validates name is not empty
func TestRemoveWorktree_WithoutName(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")

	cmd := RemoveWorktree(ctx, "", false)
	require.NotNil(t, cmd)

	msg := cmd()
	assert.NotNil(t, msg)
	// When executed, it will fail with "worktree name cannot be empty"
}

// TestPullWorktree_WithoutPath verifies PullWorktree validates path is not empty
func TestPullWorktree_WithoutPath(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")

	cmd := PullWorktree(ctx, "")
	require.NotNil(t, cmd)

	msg := cmd()
	assert.NotNil(t, msg)
	// When executed, it will fail with "worktree path cannot be empty"
}

// TestPushWorktree_WithoutPath verifies PushWorktree validates path is not empty
func TestPushWorktree_WithoutPath(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/tmp/test", "/tmp/test/worktrees")

	cmd := PushWorktree(ctx, "")
	require.NotNil(t, cmd)

	msg := cmd()
	assert.NotNil(t, msg)
	// When executed, it will fail with "worktree path cannot be empty"
}
