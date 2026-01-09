package worktrees

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	testingmocks "gbm/internal/testing"
	"gbm/pkg/tui"
)

func TestStatusLoaderNew(t *testing.T) {
	git := testingmocks.NewMockGitService()
	sl := NewStatusLoader(git)

	assert.NotNil(t, sl)
	assert.Equal(t, git, sl.git)
	assert.NotNil(t, sl.evaluators)
	assert.Len(t, sl.evaluators, 0)
}

func TestStatusLoaderLoadStatus(t *testing.T) {
	status := &tui.BranchStatus{
		Ahead:    2,
		Behind:   0,
		UpToDate: false,
		NoRemote: false,
	}

	git := testingmocks.NewMockGitService().WithBranchStatuses(map[string]*tui.BranchStatus{
		"/path/to/worktree": status,
	})
	sl := NewStatusLoader(git)

	cmd := sl.LoadStatus("feature-x", "/path/to/worktree")
	assert.NotNil(t, cmd)

	// Execute the command (blocking load)
	msg := cmd()
	loadedMsg, ok := msg.(StatusLoadedMsg)
	assert.True(t, ok)
	assert.Equal(t, "feature-x", loadedMsg.Name)
	assert.Equal(t, "/path/to/worktree", loadedMsg.Path)
	assert.Equal(t, status, loadedMsg.Status)
	assert.NoError(t, loadedMsg.Error)
}

func TestStatusLoaderLoadStatusError(t *testing.T) {
	testErr := errors.New("git error")
	git := testingmocks.NewErrorMockGitService(testErr)
	sl := NewStatusLoader(git)

	cmd := sl.LoadStatus("feature-x", "/path/to/nonexistent")
	assert.NotNil(t, cmd)

	msg := cmd()
	loadedMsg, ok := msg.(StatusLoadedMsg)
	assert.True(t, ok)
	assert.Equal(t, "feature-x", loadedMsg.Name)
	assert.Equal(t, testErr, loadedMsg.Error)
}

func TestStatusLoaderLoadAll(t *testing.T) {
	statuses := map[string]*tui.BranchStatus{
		"/path/1": {Ahead: 1, Behind: 0, UpToDate: false, NoRemote: false},
		"/path/2": {Ahead: 0, Behind: 1, UpToDate: false, NoRemote: false},
	}

	git := testingmocks.NewMockGitService().WithBranchStatuses(statuses)
	sl := NewStatusLoader(git)

	worktrees := []tui.Worktree{
		{Name: "feat-1", Branch: "feature/1", Path: "/path/1", IsBare: false},
		{Name: "feat-2", Branch: "feature/2", Path: "/path/2", IsBare: false},
	}

	cmd := sl.LoadAll(worktrees)
	assert.NotNil(t, cmd)

	// Execute command (should queue up loads)
	msg := cmd()
	// LoadAll returns nil message, but evaluators should be set up
	assert.Nil(t, msg)
}

func TestStatusLoaderRefresh(t *testing.T) {
	status := &tui.BranchStatus{
		Ahead:    1,
		Behind:   0,
		UpToDate: false,
		NoRemote: false,
	}

	git := testingmocks.NewMockGitService().WithBranchStatuses(map[string]*tui.BranchStatus{
		"/path/to/worktree": status,
	})
	sl := NewStatusLoader(git)

	// First load
	cmd := sl.LoadStatus("feature-x", "/path/to/worktree")
	msg1 := cmd()
	loadedMsg1 := msg1.(StatusLoadedMsg)
	assert.Equal(t, status, loadedMsg1.Status)

	// Refresh
	cmd = sl.Refresh("feature-x", "/path/to/worktree")
	msg2 := cmd()
	loadedMsg2 := msg2.(StatusLoadedMsg)
	assert.Equal(t, status, loadedMsg2.Status)
}

func TestStatusLoaderIsLoading(t *testing.T) {
	git := testingmocks.NewMockGitService()
	sl := NewStatusLoader(git)

	// Not loading initially
	assert.False(t, sl.IsLoading("/path/to/worktree"))

	// After creating evaluator but before calling Get, should not be loading
	cmd := sl.LoadStatus("feature-x", "/path/to/worktree")
	assert.NotNil(t, cmd)
	assert.False(t, sl.IsLoading("/path/to/worktree"))

	// After Get() completes, should not be loading
	_ = cmd()
	assert.False(t, sl.IsLoading("/path/to/worktree"))
}

func TestStatusLoaderIsLoaded(t *testing.T) {
	status := &tui.BranchStatus{Ahead: 1, Behind: 0, UpToDate: false, NoRemote: false}
	git := testingmocks.NewMockGitService().WithBranchStatuses(map[string]*tui.BranchStatus{
		"/path/to/worktree": status,
	})
	sl := NewStatusLoader(git)

	// Not loaded initially
	assert.False(t, sl.IsLoaded("/path/to/worktree"))

	// Load status
	cmd := sl.LoadStatus("feature-x", "/path/to/worktree")
	_ = cmd()

	// Now should be loaded
	assert.True(t, sl.IsLoaded("/path/to/worktree"))
}

func TestStatusLoaderGetStatus(t *testing.T) {
	status := &tui.BranchStatus{Ahead: 2, Behind: 0, UpToDate: false, NoRemote: false}
	git := testingmocks.NewMockGitService().WithBranchStatuses(map[string]*tui.BranchStatus{
		"/path/to/worktree": status,
	})
	sl := NewStatusLoader(git)

	// Before load, should return error
	_, err := sl.GetStatus("/path/to/worktree")
	assert.Error(t, err)

	// Load status
	cmd := sl.LoadStatus("feature-x", "/path/to/worktree")
	_ = cmd()

	// After load, should return status
	loadedStatus, err := sl.GetStatus("/path/to/worktree")
	assert.NoError(t, err)
	assert.Equal(t, status, loadedStatus)
}

func TestStatusLoaderMultiplePaths(t *testing.T) {
	status1 := &tui.BranchStatus{Ahead: 1, Behind: 0, UpToDate: false, NoRemote: false}
	status2 := &tui.BranchStatus{Ahead: 0, Behind: 2, UpToDate: false, NoRemote: false}

	git := testingmocks.NewMockGitService().WithBranchStatuses(map[string]*tui.BranchStatus{
		"/path/1": status1,
		"/path/2": status2,
	})
	sl := NewStatusLoader(git)

	// Load both
	cmd1 := sl.LoadStatus("feat-1", "/path/1")
	msg1 := cmd1().(StatusLoadedMsg)
	assert.Equal(t, status1, msg1.Status)

	cmd2 := sl.LoadStatus("feat-2", "/path/2")
	msg2 := cmd2().(StatusLoadedMsg)
	assert.Equal(t, status2, msg2.Status)

	// Verify both are loaded
	assert.True(t, sl.IsLoaded("/path/1"))
	assert.True(t, sl.IsLoaded("/path/2"))

	// Verify cached retrieval
	s1, err1 := sl.GetStatus("/path/1")
	assert.NoError(t, err1)
	assert.Equal(t, status1, s1)

	s2, err2 := sl.GetStatus("/path/2")
	assert.NoError(t, err2)
	assert.Equal(t, status2, s2)
}

func TestStatusLoaderLoadStatusWithError(t *testing.T) {
	testErr := errors.New("git error")
	git := testingmocks.NewErrorMockGitService(testErr)
	sl := NewStatusLoader(git)

	cmd := sl.LoadStatus("feature-x", "/path/to/worktree")
	msg := cmd()
	loadedMsg, ok := msg.(StatusLoadedMsg)
	assert.True(t, ok)
	assert.Equal(t, testErr, loadedMsg.Error)
}

func TestStatusLoaderCaching(t *testing.T) {
	status := &tui.BranchStatus{Ahead: 1, Behind: 0, UpToDate: false, NoRemote: false}
	git := testingmocks.NewMockGitService().WithBranchStatuses(map[string]*tui.BranchStatus{
		"/path/to/worktree": status,
	})
	sl := NewStatusLoader(git)

	// First load
	cmd1 := sl.LoadStatus("feature-x", "/path/to/worktree")
	msg1 := cmd1().(StatusLoadedMsg)

	// Second load should use cache (same evaluator key)
	cmd2 := sl.LoadStatus("feature-x", "/path/to/worktree")
	msg2 := cmd2().(StatusLoadedMsg)

	// Both should have the same status
	assert.Equal(t, msg1.Status, msg2.Status)
	// Should have same underlying evaluator
	assert.Equal(t, len(sl.evaluators), 1)
}
