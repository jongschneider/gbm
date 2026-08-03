package git

import (
	"gbm/testutil"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newBaseTestRepo builds a repo with a "release-1.0" branch that main has since
// moved past, so a base recorded against it is distinguishable from HEAD.
func newBaseTestRepo(t *testing.T) *testutil.TestRepo {
	t.Helper()

	repo := testutil.NewTestRepo(t)
	repo.CreateFile("README.md", "init")
	repo.Commit("init")
	repo.Git("branch", "release-1.0")
	repo.CreateFile("moved.md", "main moves on")
	repo.Commit("main moves on")

	return repo
}

func TestRecordBranchBase(t *testing.T) {
	testCases := []struct {
		assertError func(t *testing.T, err error)
		assert      func(t *testing.T, repo *testutil.TestRepo, svc *Service)
		name        string
		branch      string
		baseRef     string
	}{
		{
			name:    "records ref and resolved sha",
			branch:  "feature/x",
			baseRef: "release-1.0",
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.NoError(t, err)
			},
			assert: func(t *testing.T, repo *testutil.TestRepo, svc *Service) {
				t.Helper()
				got, err := svc.BranchBaseFromConfig(repo.Root, "feature/x")
				require.NoError(t, err)
				assert.Equal(t, "release-1.0", got.Ref)
				assert.Equal(t, repo.Git("rev-parse", "release-1.0"), got.SHA,
					"sha should be the base as it stood at record time")
			},
		},
		{
			name:    "empty branch name is rejected",
			branch:  "",
			baseRef: "release-1.0",
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrBranchNameEmpty)
			},
			assert: func(t *testing.T, repo *testutil.TestRepo, svc *Service) {
				t.Helper()
				_, err := svc.BranchBaseFromConfig(repo.Root, "feature/x")
				require.ErrorIs(t, err, ErrNoRecordedBase, "nothing should have been written")
			},
		},
		{
			name:    "empty base ref is rejected",
			branch:  "feature/x",
			baseRef: "",
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrBaseRefEmpty)
			},
			assert: func(t *testing.T, repo *testutil.TestRepo, svc *Service) {
				t.Helper()
				_, err := svc.BranchBaseFromConfig(repo.Root, "feature/x")
				require.ErrorIs(t, err, ErrNoRecordedBase, "nothing should have been written")
			},
		},
		{
			name:    "unresolvable base ref is reported",
			branch:  "feature/x",
			baseRef: "no-such-branch",
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.Error(t, err)
			},
			assert: func(t *testing.T, repo *testutil.TestRepo, svc *Service) {
				t.Helper()
				_, err := svc.BranchBaseFromConfig(repo.Root, "feature/x")
				require.ErrorIs(t, err, ErrNoRecordedBase,
					"a bad ref should not leave a half-written record")
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newBaseTestRepo(t)
			defer repo.Chdir()()

			svc := &Service{}
			err := svc.RecordBranchBase(repo.Root, tc.branch, tc.baseRef, false)

			tc.assertError(t, err)
			tc.assert(t, repo, svc)
		})
	}
}

// TestRecordBranchBase_RemovedWithBranch pins the reason the record lives in the
// branch's own config section: git cleans it up, so deleted branches leave nothing behind.
func TestRecordBranchBase_RemovedWithBranch(t *testing.T) {
	repo := newBaseTestRepo(t)
	defer repo.Chdir()()

	svc := &Service{}
	repo.Git("branch", "feature/x", "release-1.0")
	require.NoError(t, svc.RecordBranchBase(repo.Root, "feature/x", "release-1.0", false))

	_, err := svc.BranchBaseFromConfig(repo.Root, "feature/x")
	require.NoError(t, err, "precondition: base was recorded")

	repo.Git("branch", "-D", "feature/x")

	_, err = svc.BranchBaseFromConfig(repo.Root, "feature/x")
	assert.ErrorIs(t, err, ErrNoRecordedBase, "git should drop the branch config section")
}

func TestRecordBranchBase_DryRun(t *testing.T) {
	repo := newBaseTestRepo(t)
	defer repo.Chdir()()

	svc := &Service{}
	require.NoError(t, svc.RecordBranchBase(repo.Root, "feature/x", "release-1.0", true))

	_, err := svc.BranchBaseFromConfig(repo.Root, "feature/x")
	assert.ErrorIs(t, err, ErrNoRecordedBase, "dry run should not write config")
}

func TestBranchBaseFromReflog(t *testing.T) {
	testCases := []struct {
		setup       func(t *testing.T, repo *testutil.TestRepo)
		assertError func(t *testing.T, err error)
		assert      func(t *testing.T, repo *testutil.TestRepo, got *BranchBase)
		name        string
		branch      string
	}{
		{
			name:   "recovers base from a worktree-created branch",
			branch: "feature/x",
			setup: func(t *testing.T, repo *testutil.TestRepo) {
				t.Helper()
				// Exactly what AddWorktree runs.
				repo.Git("worktree", "add", "-b", "feature/x", repo.ParentDir()+"/wt-x", "release-1.0")
			},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.NoError(t, err)
			},
			assert: func(t *testing.T, repo *testutil.TestRepo, got *BranchBase) {
				t.Helper()
				assert.Equal(t, "release-1.0", got.Ref)
				assert.Equal(t, repo.Git("rev-parse", "release-1.0"), got.SHA)
			},
		},
		{
			name:   "survives commits landing on top of the branch",
			branch: "feature/x",
			setup: func(t *testing.T, repo *testutil.TestRepo) {
				t.Helper()
				repo.Git("branch", "feature/x", "release-1.0")
				repo.Git("checkout", "feature/x")
				repo.CreateFile("work.md", "work")
				repo.Commit("work")
				repo.Git("checkout", "main")
			},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.NoError(t, err)
			},
			assert: func(t *testing.T, repo *testutil.TestRepo, got *BranchBase) {
				t.Helper()
				assert.Equal(t, "release-1.0", got.Ref,
					"the creation entry is the oldest, not the newest")
			},
		},
		{
			name:   "branch created from HEAD names nothing useful",
			branch: "from-head",
			setup: func(t *testing.T, repo *testutil.TestRepo) {
				t.Helper()
				repo.Git("branch", "from-head", "HEAD")
			},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrNoRecordedBase)
			},
			assert: func(t *testing.T, _ *testutil.TestRepo, got *BranchBase) {
				t.Helper()
				assert.Nil(t, got)
			},
		},
		{
			name:   "unknown branch has no reflog",
			branch: "no-such-branch",
			setup: func(t *testing.T, _ *testutil.TestRepo) {
				t.Helper()
			},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrNoRecordedBase)
			},
			assert: func(t *testing.T, _ *testutil.TestRepo, got *BranchBase) {
				t.Helper()
				assert.Nil(t, got)
			},
		},
		{
			name:   "empty branch name is rejected",
			branch: "",
			setup: func(t *testing.T, _ *testutil.TestRepo) {
				t.Helper()
			},
			assertError: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrBranchNameEmpty)
			},
			assert: func(t *testing.T, _ *testutil.TestRepo, got *BranchBase) {
				t.Helper()
				assert.Nil(t, got)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newBaseTestRepo(t)
			defer repo.Chdir()()

			tc.setup(t, repo)

			svc := &Service{}
			got, err := svc.BranchBaseFromReflog(repo.Root, tc.branch)

			tc.assertError(t, err)
			tc.assert(t, repo, got)
		})
	}
}
