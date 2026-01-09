// Package testing provides mock implementations of services for testing and development.
package testing

import (
	"fmt"
	"math/rand"
	"time"

	"gbm/pkg/tui"
)

// applyJitter adds random jitter to a duration (±25% of the base delay).
func applyJitter(baseDuration time.Duration) time.Duration {
	if baseDuration <= 0 {
		return baseDuration
	}
	// Calculate jitter as ±25% of base
	jitterAmount := int64(float64(baseDuration) * 0.25)
	// Random jitter between -25% and +25%
	randomJitter := rand.Int63n(jitterAmount*2+1) - jitterAmount
	return time.Duration(int64(baseDuration) + randomJitter)
}

// MockGitService implements tui.GitService for testing.
type MockGitService struct {
	branches []string
	delay    time.Duration

	// configurable result for BranchExists (default false)
	existsFunc func(string) bool

	// Worktree-related fields
	worktrees       []tui.Worktree
	branchStatuses  map[string]*tui.BranchStatus
	trackedBranches map[string]bool
	currentWorktree *tui.Worktree
}

// NewMockGitService creates a new MockGitService with default branches.
func NewMockGitService() *MockGitService {
	return &MockGitService{
		branches: []string{
			"main",
			"master",
			"develop",
			"staging",
			"production-v1",
			"release/v1.0",
			"release/v1.1",
		},
		delay: 0,
		existsFunc: func(string) bool {
			return false
		},
		worktrees:       []tui.Worktree{},
		branchStatuses:  make(map[string]*tui.BranchStatus),
		trackedBranches: make(map[string]bool),
	}
}

// WithDelay adds a simulated network delay.
func (m *MockGitService) WithDelay(d time.Duration) *MockGitService {
	m.delay = d
	return m
}

// WithBranches sets the list of branches.
func (m *MockGitService) WithBranches(branches []string) *MockGitService {
	m.branches = branches
	return m
}

// WithBranchExists sets a custom function for BranchExists.
func (m *MockGitService) WithBranchExists(fn func(string) bool) *MockGitService {
	m.existsFunc = fn
	return m
}

// ListBranches returns the list of branches with optional delay and jitter.
func (m *MockGitService) ListBranches() ([]string, error) {
	if m.delay > 0 {
		actualDelay := applyJitter(m.delay)
		time.Sleep(actualDelay)
	}
	return m.branches, nil
}

// BranchExists checks if a branch exists with optional delay and jitter.
func (m *MockGitService) BranchExists(name string) (bool, error) {
	if m.delay > 0 {
		actualDelay := applyJitter(m.delay)
		time.Sleep(actualDelay)
	}
	return m.existsFunc(name), nil
}

// WithWorktrees sets the list of worktrees.
func (m *MockGitService) WithWorktrees(worktrees []tui.Worktree) *MockGitService {
	m.worktrees = worktrees
	return m
}

// WithBranchStatuses sets the branch status map (keyed by worktree path).
func (m *MockGitService) WithBranchStatuses(statuses map[string]*tui.BranchStatus) *MockGitService {
	m.branchStatuses = statuses
	return m
}

// WithCurrentWorktree sets the current worktree.
func (m *MockGitService) WithCurrentWorktree(wt *tui.Worktree) *MockGitService {
	m.currentWorktree = wt
	return m
}

// WithTrackedBranches sets which branches are tracked (cannot be pushed).
func (m *MockGitService) WithTrackedBranches(branches ...string) *MockGitService {
	m.trackedBranches = make(map[string]bool)
	for _, branch := range branches {
		m.trackedBranches[branch] = true
	}
	return m
}

// ListWorktrees returns the list of worktrees with optional delay and jitter.
func (m *MockGitService) ListWorktrees() ([]tui.Worktree, error) {
	if m.delay > 0 {
		actualDelay := applyJitter(m.delay)
		time.Sleep(actualDelay)
	}
	return m.worktrees, nil
}

// GetBranchStatus returns the branch status for a worktree path with optional delay.
func (m *MockGitService) GetBranchStatus(worktreePath string) (*tui.BranchStatus, error) {
	if m.delay > 0 {
		actualDelay := applyJitter(m.delay)
		time.Sleep(actualDelay)
	}
	if status, ok := m.branchStatuses[worktreePath]; ok {
		return status, nil
	}
	// Default: up-to-date with remote
	return &tui.BranchStatus{UpToDate: true}, nil
}

// PullWorktree simulates pulling a worktree with optional delay.
func (m *MockGitService) PullWorktree(worktreePath string) error {
	if m.delay > 0 {
		actualDelay := applyJitter(m.delay)
		time.Sleep(actualDelay)
	}
	return nil
}

// PushWorktree simulates pushing a worktree with optional delay.
func (m *MockGitService) PushWorktree(worktreePath string) error {
	if m.delay > 0 {
		actualDelay := applyJitter(m.delay)
		time.Sleep(actualDelay)
	}
	return nil
}

// RemoveWorktree simulates removing a worktree by name with optional delay.
func (m *MockGitService) RemoveWorktree(name string) error {
	if m.delay > 0 {
		actualDelay := applyJitter(m.delay)
		time.Sleep(actualDelay)
	}
	// Remove from the worktrees list
	for i, wt := range m.worktrees {
		if wt.Name == name {
			m.worktrees = append(m.worktrees[:i], m.worktrees[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("worktree '%s' not found", name)
}

// GetCurrentWorktree returns the current worktree with optional delay.
func (m *MockGitService) GetCurrentWorktree() (*tui.Worktree, error) {
	if m.delay > 0 {
		actualDelay := applyJitter(m.delay)
		time.Sleep(actualDelay)
	}
	if m.currentWorktree == nil {
		return nil, fmt.Errorf("not in a worktree")
	}
	return m.currentWorktree, nil
}

// MockJiraService implements tui.JiraService for testing.
type MockJiraService struct {
	issues       []tui.JiraIssue
	delay        time.Duration
	cached       bool            // Whether we've already fetched and cached the results
	cachedIssues []tui.JiraIssue // Cached copy of issues to return on subsequent calls
}

// NewMockJiraService creates a new MockJiraService with default issues.
func NewMockJiraService() *MockJiraService {
	return &MockJiraService{
		issues: []tui.JiraIssue{
			{Key: "INGSVC-6468", Summary: "Add authentication middleware"},
			{Key: "INGSVC-6469", Summary: "Fix database connection pooling"},
			{Key: "INGSVC-6470", Summary: "Implement rate limiting"},
			{Key: "INGSVC-6471", Summary: "Add comprehensive logging"},
			{Key: "INGSVC-6472", Summary: "Optimize query performance"},
			{Key: "INGSVC-6473", Summary: "Security audit and patching"},
			{Key: "INGSVC-6474", Summary: "API documentation improvements"},
			{Key: "INGSVC-6475", Summary: "Add integration tests"},
		},
		delay: 0,
	}
}

// WithDelay adds a simulated network delay.
func (m *MockJiraService) WithDelay(d time.Duration) *MockJiraService {
	m.delay = d
	return m
}

// WithIssues sets the list of issues.
func (m *MockJiraService) WithIssues(issues []tui.JiraIssue) *MockJiraService {
	m.issues = issues
	return m
}

// FetchIssues returns the list of issues with optional delay and jitter.
// On first call, applies delay/jitter and caches results. On subsequent calls,
// returns cached results instantly.
func (m *MockJiraService) FetchIssues() ([]tui.JiraIssue, error) {
	// If already cached, return instantly without delay
	if m.cached {
		result := make([]tui.JiraIssue, len(m.cachedIssues))
		copy(result, m.cachedIssues)
		return result, nil
	}

	// First call: apply delay and jitter
	if m.delay > 0 {
		actualDelay := applyJitter(m.delay)
		time.Sleep(actualDelay)
	}

	// Cache the results for future calls
	m.cached = true
	m.cachedIssues = make([]tui.JiraIssue, len(m.issues))
	copy(m.cachedIssues, m.issues)

	// Return a copy to prevent external modifications
	result := make([]tui.JiraIssue, len(m.issues))
	copy(result, m.issues)
	return result, nil
}

// ErrorMockGitService always returns an error.
type ErrorMockGitService struct {
	err error
}

// NewErrorMockGitService creates a git service that always errors.
func NewErrorMockGitService(err error) *ErrorMockGitService {
	if err == nil {
		err = fmt.Errorf("git service error")
	}
	return &ErrorMockGitService{err: err}
}

// ListBranches returns an error.
func (m *ErrorMockGitService) ListBranches() ([]string, error) {
	return nil, m.err
}

// BranchExists returns an error.
func (m *ErrorMockGitService) BranchExists(name string) (bool, error) {
	return false, m.err
}

// ListWorktrees returns an error.
func (m *ErrorMockGitService) ListWorktrees() ([]tui.Worktree, error) {
	return nil, m.err
}

// GetBranchStatus returns an error.
func (m *ErrorMockGitService) GetBranchStatus(worktreePath string) (*tui.BranchStatus, error) {
	return nil, m.err
}

// PullWorktree returns an error.
func (m *ErrorMockGitService) PullWorktree(worktreePath string) error {
	return m.err
}

// PushWorktree returns an error.
func (m *ErrorMockGitService) PushWorktree(worktreePath string) error {
	return m.err
}

// RemoveWorktree returns an error.
func (m *ErrorMockGitService) RemoveWorktree(name string) error {
	return m.err
}

// GetCurrentWorktree returns an error.
func (m *ErrorMockGitService) GetCurrentWorktree() (*tui.Worktree, error) {
	return nil, m.err
}

// ErrorMockJiraService always returns an error.
type ErrorMockJiraService struct {
	err error
}

// NewErrorMockJiraService creates a JIRA service that always errors.
func NewErrorMockJiraService(err error) *ErrorMockJiraService {
	if err == nil {
		err = fmt.Errorf("jira service error")
	}
	return &ErrorMockJiraService{err: err}
}

// FetchIssues returns an error.
func (m *ErrorMockJiraService) FetchIssues() ([]tui.JiraIssue, error) {
	return nil, m.err
}
