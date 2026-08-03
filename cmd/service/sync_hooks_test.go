package service

import (
	"gbm/internal/git"
	"gbm/testutil"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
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

// TestCreateMissingWorktreeAdoptsRemoteOnlyBranch pins the case BranchExists
// cannot see: a config slot whose branch exists only on the remote must land on
// the real remote tip with tracking, not be cut fresh from default_branch.
func TestCreateMissingWorktreeAdoptsRemoteOnlyBranch(t *testing.T) {
	SetGlobalFlags(&CLIFlags{})

	repo := testutil.NewTestRepo(t)
	repo.CreateFile("README.md", "seed\n")
	repo.Commit("seed")

	// A bare remote holding a release branch that has content main does not.
	remoteDir := filepath.Join(repo.ParentDir(), "remote.git")
	require.NoError(t, os.MkdirAll(remoteDir, 0o755))
	runGitIn(t, remoteDir, "init", "--bare")

	repo.Git("checkout", "-b", "release-9.9")
	repo.CreateFile("release-only.md", "only on the release branch\n")
	repo.Commit("release work")
	releaseTip := repo.Git("rev-parse", "HEAD")
	repo.Git("remote", "add", "origin", remoteDir)
	repo.Git("push", "origin", "main", "release-9.9")
	repo.Git("checkout", "main")
	repo.Git("branch", "-D", "release-9.9")
	repo.Git("fetch", "origin")

	// Precondition: the branch is genuinely remote-only.
	exists, err := (&git.Service{}).BranchExists("release-9.9")
	require.NoError(t, err)
	require.False(t, exists, "precondition: release-9.9 must not exist locally")

	t.Cleanup(repo.Chdir())

	svc := &Service{
		Git:         git.NewService(),
		RepoRoot:    repo.Root,
		WorktreeDir: "worktrees",
		config: &Config{
			DefaultBranch: "main",
			WorktreesDir:  "worktrees",
			Worktrees:     map[string]WorktreeConfig{"release": {Branch: "release-9.9"}},
		},
	}

	worktreesDir, err := svc.GetWorktreesPath()
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(worktreesDir, 0o755))

	require.NoError(t, createMissingWorktrees(svc, []string{"release"}, worktreesDir, false))

	wtPath := filepath.Join(worktreesDir, "release")
	assert.FileExists(t, filepath.Join(wtPath, "release-only.md"),
		"the worktree must hold the remote branch's content, not a fresh cut of main")
	assert.Equal(t, releaseTip, runGitIn(t, wtPath, "rev-parse", "HEAD"),
		"HEAD must be the remote branch tip")
	assert.Equal(t, "release-9.9", runGitIn(t, wtPath, "rev-parse", "--abbrev-ref", "HEAD"))
}

func runGitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	require.NoErrorf(t, err, "git %v in %s: %s", args, dir, out)
	return strings.TrimSpace(string(out))
}
