package git

import (
	"gbm/testutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newRebaseWorktree builds a repo with an origin remote and a feature worktree
// cut from origin/main, which is the shape every rebase case starts from.
func newRebaseWorktree(t *testing.T) (*testutil.TestRepo, *Service, string) {
	t.Helper()

	repo := newRemoteTestRepo(t)
	t.Cleanup(repo.Chdir())

	svc := NewService()
	wt, err := svc.AddWorktree(filepath.Join(repo.ParentDir(), "worktrees"), "feat", "feature/x", true, "origin/main", false)
	require.NoError(t, err)

	return repo, svc, wt.Path
}

// advanceMain puts a new commit on main and pushes it, so the feature
// worktree has something to catch up with.
func advanceMain(t *testing.T, repo *testutil.TestRepo, file, content string) {
	t.Helper()

	repo.Git("checkout", "-q", "main")
	repo.CreateFile(file, content)
	repo.Commit("main moves on")
	repo.Git("push", "-q", "origin", "main")
}

func writeFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}

func TestResolveRebaseTarget(t *testing.T) {
	testCases := []struct {
		assertError func(t *testing.T, err error)
		assert      func(t *testing.T, got string)
		setup       func(t *testing.T, repo *testutil.TestRepo)
		name        string
		base        string
	}{
		{
			name:  "an already-qualified remote ref is used as is",
			base:  "origin/main",
			setup: func(_ *testing.T, _ *testutil.TestRepo) {},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.NoError(t, err)
			},
			assert: func(t *testing.T, got string) {
				t.Helper()
				assert.Equal(t, "origin/main", got)
			},
		},
		{
			name:  "a bare branch name resolves to the remote's copy",
			base:  "main",
			setup: func(_ *testing.T, _ *testutil.TestRepo) {},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.NoError(t, err)
			},
			assert: func(t *testing.T, got string) {
				t.Helper()
				assert.Equal(t, "origin/main", got,
					"catching up means rebasing onto what has been pushed, not the stale local branch")
			},
		},
		{
			name: "a slash in the name does not make it a remote ref",
			base: "release/1.0",
			setup: func(t *testing.T, repo *testutil.TestRepo) {
				t.Helper()
				repo.Git("branch", "release/1.0")
				repo.Git("push", "-q", "origin", "release/1.0")
				repo.Git("fetch", "-q", "origin")
			},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.NoError(t, err)
			},
			assert: func(t *testing.T, got string) {
				t.Helper()
				assert.Equal(t, "origin/release/1.0", got)
			},
		},
		{
			name: "a local-only branch is used when the remote has none",
			base: "local-only",
			setup: func(t *testing.T, repo *testutil.TestRepo) {
				t.Helper()
				repo.Git("branch", "local-only")
			},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.NoError(t, err)
			},
			assert: func(t *testing.T, got string) {
				t.Helper()
				assert.Equal(t, "local-only", got)
			},
		},
		{
			name:  "an unknown base is a branch-not-found",
			base:  "nope",
			setup: func(_ *testing.T, _ *testutil.TestRepo) {},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrBranchNotFound)
			},
			assert: func(t *testing.T, got string) {
				t.Helper()
				assert.Empty(t, got)
			},
		},
		{
			name:  "an empty base is rejected",
			base:  "",
			setup: func(_ *testing.T, _ *testutil.TestRepo) {},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrBaseRefEmpty)
			},
			assert: func(t *testing.T, got string) {
				t.Helper()
				assert.Empty(t, got)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			repo, svc, worktreePath := newRebaseWorktree(t)
			tc.setup(t, repo)

			got, err := svc.ResolveRebaseTarget(worktreePath, tc.base)

			tc.assertError(t, err)
			tc.assert(t, got)
		})
	}
}

func TestHasUncommittedChanges(t *testing.T) {
	testCases := []struct {
		dirty  func(t *testing.T, worktreePath string)
		assert func(t *testing.T, got bool)
		name   string
	}{
		{
			name:  "a clean worktree reports false",
			dirty: func(_ *testing.T, _ string) {},
			assert: func(t *testing.T, got bool) {
				t.Helper()
				assert.False(t, got)
			},
		},
		{
			name: "an untracked file counts",
			dirty: func(t *testing.T, worktreePath string) {
				t.Helper()
				require.NoError(t, writeFile(filepath.Join(worktreePath, "scratch.txt"), "wip"))
			},
			assert: func(t *testing.T, got bool) {
				t.Helper()
				assert.True(t, got)
			},
		},
		{
			name: "a modified tracked file counts",
			dirty: func(t *testing.T, worktreePath string) {
				t.Helper()
				require.NoError(t, writeFile(filepath.Join(worktreePath, "README.md"), "changed"))
			},
			assert: func(t *testing.T, got bool) {
				t.Helper()
				assert.True(t, got)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, svc, worktreePath := newRebaseWorktree(t)
			tc.dirty(t, worktreePath)

			got, err := svc.HasUncommittedChanges(worktreePath)

			require.NoError(t, err)
			tc.assert(t, got)
		})
	}
}

func TestRebaseWorktree(t *testing.T) {
	testCases := []struct {
		setup       func(t *testing.T, repo *testutil.TestRepo, worktreePath string)
		assertError func(t *testing.T, err error)
		assert      func(t *testing.T, got *RebaseResult, worktreePath string)
		name        string
	}{
		{
			name: "a branch already containing the base is left alone",
			setup: func(_ *testing.T, _ *testutil.TestRepo, _ string) {
			},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.NoError(t, err)
			},
			assert: func(t *testing.T, got *RebaseResult, _ string) {
				t.Helper()
				assert.False(t, got.Rebased, "there was nothing to replay")
				assert.Zero(t, got.Behind)
				assert.Equal(t, "feature/x", got.Branch)
			},
		},
		{
			name: "commits are replayed on top of the base",
			setup: func(t *testing.T, repo *testutil.TestRepo, worktreePath string) {
				t.Helper()
				advanceMain(t, repo, "from-main.md", "main")
				runGit(t, worktreePath, "commit", "--allow-empty", "-m", "feature work")
				runGit(t, worktreePath, "fetch", "origin")
			},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.NoError(t, err)
			},
			assert: func(t *testing.T, got *RebaseResult, worktreePath string) {
				t.Helper()
				assert.True(t, got.Rebased)
				assert.Equal(t, 1, got.Behind)
				assert.FileExists(t, filepath.Join(worktreePath, "from-main.md"),
					"the base's commit should now be in the worktree")
				assert.Equal(t, "0", runGit(t, worktreePath, "rev-list", "--count", "HEAD..origin/main"))
			},
		},
		{
			name: "a conflict is reported as one",
			setup: func(t *testing.T, repo *testutil.TestRepo, worktreePath string) {
				t.Helper()
				advanceMain(t, repo, "clash.txt", "from main")
				require.NoError(t, writeFile(filepath.Join(worktreePath, "clash.txt"), "from feature"))
				runGit(t, worktreePath, "add", "-A")
				runGit(t, worktreePath, "commit", "-m", "feature adds clash.txt")
				runGit(t, worktreePath, "fetch", "origin")
			},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrRebaseConflict)
			},
			assert: func(t *testing.T, got *RebaseResult, worktreePath string) {
				t.Helper()
				assert.Nil(t, got)
				inProgress, err := NewService().RebaseInProgress(worktreePath)
				require.NoError(t, err)
				assert.True(t, inProgress, "git should have left the rebase open for the user to resolve")
			},
		},
		{
			name: "an unfinished rebase blocks a new one",
			setup: func(t *testing.T, repo *testutil.TestRepo, worktreePath string) {
				t.Helper()
				advanceMain(t, repo, "clash.txt", "from main")
				require.NoError(t, writeFile(filepath.Join(worktreePath, "clash.txt"), "from feature"))
				runGit(t, worktreePath, "add", "-A")
				runGit(t, worktreePath, "commit", "-m", "feature adds clash.txt")
				runGit(t, worktreePath, "fetch", "origin")

				_, err := NewService().RebaseWorktree(worktreePath, "origin/main", false)
				require.ErrorIs(t, err, ErrRebaseConflict)
			},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrRebaseInProgress)
			},
			assert: func(t *testing.T, got *RebaseResult, _ string) {
				t.Helper()
				assert.Nil(t, got)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			repo, svc, worktreePath := newRebaseWorktree(t)
			tc.setup(t, repo, worktreePath)

			got, err := svc.RebaseWorktree(worktreePath, "origin/main", false)

			tc.assertError(t, err)
			tc.assert(t, got, worktreePath)
		})
	}
}

func TestCountAheadBehind(t *testing.T) {
	testCases := []struct {
		setup  func(t *testing.T, repo *testutil.TestRepo, worktreePath string)
		assert func(t *testing.T, ahead, behind int)
		name   string
	}{
		{
			name:  "nothing to catch up with",
			setup: func(_ *testing.T, _ *testutil.TestRepo, _ string) {},
			assert: func(t *testing.T, ahead, behind int) {
				t.Helper()
				assert.Equal(t, 0, behind)
				assert.Equal(t, 0, ahead)
			},
		},
		{
			name: "counts only what the base has and we do not",
			setup: func(t *testing.T, repo *testutil.TestRepo, worktreePath string) {
				t.Helper()
				advanceMain(t, repo, "one.md", "1")
				advanceMain(t, repo, "two.md", "2")
				runGit(t, worktreePath, "commit", "--allow-empty", "-m", "our own work")
				runGit(t, worktreePath, "fetch", "origin")
			},
			assert: func(t *testing.T, ahead, behind int) {
				t.Helper()
				assert.Equal(t, 2, behind, "our own commit must not be counted as behind")
				assert.Equal(t, 1, ahead, "our own commit is what we are ahead by")
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			repo, svc, worktreePath := newRebaseWorktree(t)
			tc.setup(t, repo, worktreePath)

			ahead, behind, err := svc.CountAheadBehind(worktreePath, "origin/main")

			require.NoError(t, err)
			tc.assert(t, ahead, behind)
		})
	}
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()

	out, err := runGitE(dir, args...)
	require.NoErrorf(t, err, "git %v in %s: %s", args, dir, out)
	return out
}

func runGitE(dir string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// newRemoteTestRepo builds a repo with a bare "origin" remote holding main and
// release-1.0, so rebase targets can be resolved against real remote refs.
func newRemoteTestRepo(t *testing.T) *testutil.TestRepo {
	t.Helper()

	repo := testutil.NewTestRepo(t)

	remoteDir := filepath.Join(repo.ParentDir(), "remote.git")
	require.NoError(t, os.MkdirAll(remoteDir, 0o755))
	runGit(t, remoteDir, "init", "--bare")

	repo.CreateFile("README.md", "init")
	repo.Commit("init")
	repo.Git("branch", "release-1.0")
	repo.Git("remote", "add", "origin", remoteDir)
	repo.Git("push", "origin", "main", "release-1.0")
	repo.Git("fetch", "origin")

	return repo
}
