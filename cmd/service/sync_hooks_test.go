package service

import (
	"gbm/internal/git"
	"gbm/testutil"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newSyncHookRepo makes a repo holding one commit plus spare branches, then
// points a Service at it with a single worktree.created hook that drops a marker
// file into the new worktree.
func newSyncHookRepo(t *testing.T) (*Service, string) {
	t.Helper()
	SetGlobalFlags(&CLIFlags{})

	repo := testutil.NewTestRepo(t)
	repo.CreateFile("README.md", "seed\n")
	repo.Commit("seed")
	repo.Git("branch", "preview")
	repo.Git("branch", "stale")
	t.Cleanup(repo.Chdir())

	svc := &Service{
		Git:         git.NewService(),
		RepoRoot:    repo.Root,
		WorktreeDir: "worktrees",
		config: &Config{
			DefaultBranch: "main",
			WorktreesDir:  "worktrees",
			Worktrees:     map[string]WorktreeConfig{"preview": {Branch: "preview"}},
			Hooks: map[string][]HookAction{
				EventWorktreeCreated: {{Run: HookCommand{Shell: "touch hook-ran.txt"}}},
			},
		},
	}

	worktreesDir, err := svc.GetWorktreesPath()
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(worktreesDir, 0o755))
	return svc, worktreesDir
}

// TestSyncRunsPostCreateTasks covers the gap where sync built worktrees without
// running the worktree.created reactions, so declared hooks never fired. It
// asserts on a declared hook; that the file_copy block joins the same pipeline
// is covered by TestHookActionsForEvent.
func TestSyncRunsPostCreateTasks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("hook execution test uses a POSIX shell")
	}

	testCases := []struct {
		run         func(t *testing.T, svc *Service, worktreesDir string) error
		assertError func(t *testing.T, err error)
		assert      func(t *testing.T, worktreesDir string)
		name        string
	}{
		{
			name: "missing worktree on an existing branch",
			run: func(_ *testing.T, svc *Service, worktreesDir string) error {
				return createMissingWorktrees(svc, []string{"preview"}, worktreesDir, false)
			},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				assert.NoError(t, err)
			},
			assert: func(t *testing.T, worktreesDir string) {
				t.Helper()
				assert.FileExists(t, filepath.Join(worktreesDir, "preview", "hook-ran.txt"))
			},
		},
		{
			name: "missing worktree cutting a new branch",
			run: func(_ *testing.T, svc *Service, worktreesDir string) error {
				svc.config.Worktrees = map[string]WorktreeConfig{"fresh": {Branch: "brand-new"}}
				return createMissingWorktrees(svc, []string{"fresh"}, worktreesDir, false)
			},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				assert.NoError(t, err)
			},
			assert: func(t *testing.T, worktreesDir string) {
				t.Helper()
				assert.FileExists(t, filepath.Join(worktreesDir, "fresh", "hook-ran.txt"))
			},
		},
		{
			// The release-promotion rotation lands here: an existing worktree is
			// removed and rebuilt on the branch config asks for.
			name: "recreated worktree after a branch change",
			run: func(t *testing.T, svc *Service, worktreesDir string) error {
				t.Helper()
				require.NoError(t, createMissingWorktrees(svc, []string{"preview"}, worktreesDir, false))
				require.NoError(t, os.Remove(filepath.Join(worktreesDir, "preview", "hook-ran.txt")))

				svc.config.Worktrees = map[string]WorktreeConfig{"preview": {Branch: "stale"}}
				changes := map[string]BranchChange{
					"preview": {WorktreeName: "preview", CurrentBranch: "preview", DesiredBranch: "stale"},
				}
				return handleBranchChanges(svc, changes, worktreesDir, false, func(string) bool { return true })
			},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				assert.NoError(t, err)
			},
			assert: func(t *testing.T, worktreesDir string) {
				t.Helper()
				assert.FileExists(t, filepath.Join(worktreesDir, "preview", "hook-ran.txt"),
					"a recreated worktree must run the hooks again")
			},
		},
		{
			// Creation is fail-stop: a broken hook must surface, not be swallowed.
			name: "failing hook stops creation",
			run: func(_ *testing.T, svc *Service, worktreesDir string) error {
				svc.config.Hooks = map[string][]HookAction{
					EventWorktreeCreated: {{Run: HookCommand{Shell: "exit 3"}}},
				}
				return createMissingWorktrees(svc, []string{"preview"}, worktreesDir, false)
			},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				assert.ErrorContains(t, err, "hook")
			},
			assert: func(t *testing.T, worktreesDir string) {
				t.Helper()
				assert.NoFileExists(t, filepath.Join(worktreesDir, "preview", "hook-ran.txt"))
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			svc, worktreesDir := newSyncHookRepo(t)
			tc.assertError(t, tc.run(t, svc, worktreesDir))
			tc.assert(t, worktreesDir)
		})
	}
}

// TestRunPostCreateTasksBestEffort pins the rotation contract: a failing hook is
// reported but never returned, so a half-finished rotation is not abandoned.
func TestRunPostCreateTasksBestEffort(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("hook execution test uses a POSIX shell")
	}

	testCases := []struct {
		assert func(t *testing.T, worktreesDir string)
		name   string
		hook   HookAction
	}{
		{
			name: "failing hook does not stop the caller",
			hook: HookAction{Run: HookCommand{Shell: "exit 3"}},
			assert: func(t *testing.T, worktreesDir string) {
				t.Helper()
				assert.NoFileExists(t, filepath.Join(worktreesDir, "preview", "hook-ran.txt"))
			},
		},
		{
			name: "succeeding hook still runs",
			hook: HookAction{Run: HookCommand{Shell: "touch hook-ran.txt"}},
			assert: func(t *testing.T, worktreesDir string) {
				t.Helper()
				assert.FileExists(t, filepath.Join(worktreesDir, "preview", "hook-ran.txt"))
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			svc, worktreesDir := newSyncHookRepo(t)
			require.NoError(t, createMissingWorktrees(svc, []string{"preview"}, worktreesDir, false))
			require.NoError(t, os.Remove(filepath.Join(worktreesDir, "preview", "hook-ran.txt")))

			svc.config.Hooks = map[string][]HookAction{EventWorktreeCreated: {tc.hook}}
			svc.runPostCreateTasksBestEffort("preview", "preview")

			tc.assert(t, worktreesDir)
		})
	}
}
