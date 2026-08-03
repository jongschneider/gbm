package git

import (
	"gbm/testutil"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// remoteHead returns the commit a branch points at in the bare remote, or empty
// string when the remote has no such branch.
func remoteHead(t *testing.T, repo *testutil.TestRepo, branch string) string {
	t.Helper()

	remoteDir := filepath.Join(repo.ParentDir(), "remote.git")
	out, err := runGitE(remoteDir, "rev-parse", "refs/heads/"+branch)
	if err != nil {
		return ""
	}
	return out
}

func TestAddWorktreeDoesNotInheritBaseAsUpstream(t *testing.T) {
	testCases := []struct {
		assert func(t *testing.T, svc *Service, worktreePath string)
		name   string
		branch string
		base   string
	}{
		{
			name:   "remote-tracking base leaves the new branch untracked",
			branch: "hotfix/urgent",
			base:   "origin/release-1.0",
			assert: func(t *testing.T, svc *Service, worktreePath string) {
				t.Helper()
				upstream, err := svc.UpstreamBranchName(worktreePath, "hotfix/urgent")
				require.NoError(t, err)
				assert.Empty(t, upstream,
					"a branch cut from origin/release-1.0 must not adopt release-1.0 as its upstream")
			},
		},
		{
			name:   "local base leaves the new branch untracked",
			branch: "feature/x",
			base:   "release-1.0",
			assert: func(t *testing.T, svc *Service, worktreePath string) {
				t.Helper()
				upstream, err := svc.UpstreamBranchName(worktreePath, "feature/x")
				require.NoError(t, err)
				assert.Empty(t, upstream)
			},
		},
		{
			name:   "the base is still recoverable from the reflog",
			branch: "hotfix/reflog",
			base:   "origin/release-1.0",
			assert: func(t *testing.T, svc *Service, worktreePath string) {
				t.Helper()
				base, err := svc.BranchBaseFromReflog(worktreePath, "hotfix/reflog")
				require.NoError(t, err)
				assert.Equal(t, "origin/release-1.0", base.Ref,
					"--no-track must not cost us the record of where the branch came from")
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newRemoteTestRepo(t)
			defer repo.Chdir()()

			svc := NewService()
			worktreesDir := filepath.Join(repo.ParentDir(), "worktrees")

			wt, err := svc.AddWorktree(worktreesDir, "wt", tc.branch, true, tc.base, false)
			require.NoError(t, err)

			tc.assert(t, svc, wt.Path)
		})
	}
}

func TestUpstreamBranchName(t *testing.T) {
	testCases := []struct {
		assertError func(t *testing.T, err error)
		assert      func(t *testing.T, got string)
		setUpstream func(t *testing.T, repo *testutil.TestRepo)
		name        string
		worktreeDir string
		branch      string
	}{
		{
			name:        "no upstream reports empty",
			branch:      "hotfix/urgent",
			setUpstream: func(_ *testing.T, _ *testutil.TestRepo) {},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.NoError(t, err)
			},
			assert: func(t *testing.T, got string) {
				t.Helper()
				assert.Empty(t, got)
			},
		},
		{
			name:   "tracking its own remote branch reports that branch",
			branch: "hotfix/urgent",
			setUpstream: func(t *testing.T, repo *testutil.TestRepo) {
				t.Helper()
				repo.Git("config", "branch.hotfix/urgent.remote", "origin")
				repo.Git("config", "branch.hotfix/urgent.merge", "refs/heads/hotfix/urgent")
			},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.NoError(t, err)
			},
			assert: func(t *testing.T, got string) {
				t.Helper()
				assert.Equal(t, "hotfix/urgent", got)
			},
		},
		{
			name:   "an inherited base upstream reports the base, not the branch",
			branch: "hotfix/urgent",
			setUpstream: func(t *testing.T, repo *testutil.TestRepo) {
				t.Helper()
				repo.Git("config", "branch.hotfix/urgent.remote", "origin")
				repo.Git("config", "branch.hotfix/urgent.merge", "refs/heads/release-1.0")
			},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.NoError(t, err)
			},
			assert: func(t *testing.T, got string) {
				t.Helper()
				assert.Equal(t, "release-1.0", got)
			},
		},
		{
			name:        "empty worktree path is rejected",
			branch:      "hotfix/urgent",
			worktreeDir: "-",
			setUpstream: func(_ *testing.T, _ *testutil.TestRepo) {},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrWorktreePathEmpty)
			},
			assert: func(t *testing.T, got string) {
				t.Helper()
				assert.Empty(t, got)
			},
		},
		{
			name:        "empty branch name is rejected",
			branch:      "",
			setUpstream: func(_ *testing.T, _ *testutil.TestRepo) {},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrBranchNameEmpty)
			},
			assert: func(t *testing.T, got string) {
				t.Helper()
				assert.Empty(t, got)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newRemoteTestRepo(t)
			tc.setUpstream(t, repo)

			path := repo.Root
			if tc.worktreeDir == "-" {
				path = ""
			}

			got, err := NewService().UpstreamBranchName(path, tc.branch)

			tc.assertError(t, err)
			tc.assert(t, got)
		})
	}
}

// TestPushWorktreeWithInheritedBaseUpstream covers worktrees created before
// AddWorktree started passing --no-track: their branch still tracks the base, and
// a bare push would land the work on the release branch.
func TestPushWorktreeWithInheritedBaseUpstream(t *testing.T) {
	repo := newRemoteTestRepo(t)
	defer repo.Chdir()()

	svc := NewService()
	worktreesDir := filepath.Join(repo.ParentDir(), "worktrees")

	wt, err := svc.AddWorktree(worktreesDir, "wt", "hotfix/urgent", true, "origin/release-1.0", false)
	require.NoError(t, err)

	// Recreate the pre-fix state that git's autoSetupMerge used to leave behind.
	runGit(t, wt.Path, "config", "branch.hotfix/urgent.remote", "origin")
	runGit(t, wt.Path, "config", "branch.hotfix/urgent.merge", "refs/heads/release-1.0")

	releaseBefore := remoteHead(t, repo, "release-1.0")
	require.NotEmpty(t, releaseBefore)

	runGit(t, wt.Path, "commit", "--allow-empty", "-m", "hotfix work")

	require.NoError(t, svc.PushWorktree(wt.Path, false))

	assert.Equal(t, releaseBefore, remoteHead(t, repo, "release-1.0"),
		"pushing a hotfix must not move the release branch it was cut from")
	assert.Equal(t, runGit(t, wt.Path, "rev-parse", "HEAD"), remoteHead(t, repo, "hotfix/urgent"),
		"the hotfix should land on its own branch")
}

// TestPullWorktreeWithInheritedBaseUpstream is the read side of the same problem:
// a bare pull against an inherited base merges the release branch into the hotfix.
func TestPullWorktreeWithInheritedBaseUpstream(t *testing.T) {
	repo := newRemoteTestRepo(t)
	defer repo.Chdir()()

	svc := NewService()
	worktreesDir := filepath.Join(repo.ParentDir(), "worktrees")

	wt, err := svc.AddWorktree(worktreesDir, "wt", "hotfix/urgent", true, "origin/release-1.0", false)
	require.NoError(t, err)

	runGit(t, wt.Path, "config", "branch.hotfix/urgent.remote", "origin")
	runGit(t, wt.Path, "config", "branch.hotfix/urgent.merge", "refs/heads/release-1.0")

	// The release branch moves on after the cut.
	repo.Git("checkout", "release-1.0")
	repo.CreateFile("release-only.md", "shipped on the release branch")
	repo.Commit("release moves on")
	repo.Git("push", "origin", "release-1.0")
	repo.Git("checkout", "main")

	before := runGit(t, wt.Path, "rev-parse", "HEAD")

	// Nothing to pull: the hotfix branch has no remote counterpart yet.
	require.Error(t, svc.PullWorktree(wt.Path, false))

	assert.Equal(t, before, runGit(t, wt.Path, "rev-parse", "HEAD"),
		"pulling must not quietly merge the base branch into the hotfix")
	assert.NoFileExists(t, filepath.Join(wt.Path, "release-only.md"))
}
