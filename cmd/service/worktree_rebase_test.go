package service

import (
	"errors"
	"gbm/internal/git"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveRebaseBase(t *testing.T) {
	testCases := []struct {
		config *Config
		lookup baseLookup
		assert func(t *testing.T, base, source string)
		name   string
		onto   string
		branch string
	}{
		{
			name:   "--onto wins over everything the repository knows",
			onto:   "origin/release-2.0",
			branch: "feature/x",
			config: &Config{DefaultBranch: "main"},
			lookup: fakeBaseLookup{recorded: &git.BranchBase{Ref: "origin/main"}},
			assert: func(t *testing.T, base, source string) {
				t.Helper()
				assert.Equal(t, "origin/release-2.0", base)
				assert.Equal(t, BaseSourceFlag, source)
			},
		},
		{
			name:   "a tracked worktree rebases onto its merge_into",
			branch: "feature/x",
			config: &Config{
				DefaultBranch: "main",
				Worktrees: map[string]WorktreeConfig{
					"feat": {Branch: "feature/x", MergeInto: "develop"},
				},
			},
			lookup: fakeBaseLookup{},
			assert: func(t *testing.T, base, source string) {
				t.Helper()
				assert.Equal(t, "develop", base)
				assert.Equal(t, BaseSourceConfig, source)
			},
		},
		{
			name:   "an untracked worktree rebases onto the recorded base",
			branch: "hotfix/urgent",
			config: &Config{DefaultBranch: "main"},
			lookup: fakeBaseLookup{recorded: &git.BranchBase{Ref: "origin/production-2026-07-1"}},
			assert: func(t *testing.T, base, source string) {
				t.Helper()
				assert.Equal(t, "origin/production-2026-07-1", base)
				assert.Equal(t, BaseSourceRecorded, source)
			},
		},
		{
			name:   "with nothing recorded it falls back to default_branch",
			branch: "hotfix/urgent",
			config: &Config{DefaultBranch: "main"},
			lookup: fakeBaseLookup{},
			assert: func(t *testing.T, base, source string) {
				t.Helper()
				assert.Equal(t, "main", base)
				assert.Equal(t, BaseSourceDefault, source,
					"the caller needs to know this base is only a guess")
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			target := &git.Worktree{Name: "feat", Path: "/repo/worktrees/feat", Branch: tc.branch}

			base, source := resolveRebaseBase(tc.config, target, tc.lookup, tc.onto)

			tc.assert(t, base, source)
		})
	}
}

func TestDescribeRebaseFailure(t *testing.T) {
	testCases := []struct {
		err    error
		assert func(t *testing.T, got error)
		name   string
	}{
		{
			name: "a conflict says how to finish or back out",
			err:  git.ErrRebaseConflict,
			assert: func(t *testing.T, got error) {
				t.Helper()
				require.Error(t, got)
				assert.Contains(t, got.Error(), "git rebase --continue")
				assert.Contains(t, got.Error(), "git rebase --abort")
				assert.Contains(t, got.Error(), "origin/main")
			},
		},
		{
			name: "an unfinished rebase says to deal with that first",
			err:  git.ErrRebaseInProgress,
			assert: func(t *testing.T, got error) {
				t.Helper()
				require.Error(t, got)
				assert.Contains(t, got.Error(), "in the middle of a rebase")
				assert.NotContains(t, got.Error(), "stash",
					"conflict markers are not something to stash")
			},
		},
		{
			name: "anything else keeps git's own wording",
			err:  errors.New("some other git failure"),
			assert: func(t *testing.T, got error) {
				t.Helper()
				require.Error(t, got)
				assert.Contains(t, got.Error(), "some other git failure")
				assert.Contains(t, got.Error(), "feat")
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := describeRebaseFailure("feat", "origin/main", tc.err)

			tc.assert(t, got)
		})
	}
}

func TestPluralizeCommits(t *testing.T) {
	testCases := []struct {
		assert func(t *testing.T, got string)
		name   string
		count  int
	}{
		{
			name:  "one commit is singular",
			count: 1,
			assert: func(t *testing.T, got string) {
				t.Helper()
				assert.Equal(t, "1 new commit", got)
			},
		},
		{
			name:  "several commits are plural",
			count: 4,
			assert: func(t *testing.T, got string) {
				t.Helper()
				assert.Equal(t, "4 new commits", got)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.assert(t, pluralizeCommits(tc.count))
		})
	}
}
