package service

import (
	"errors"
	"gbm/internal/git"
	"testing"

	"github.com/stretchr/testify/assert"
)

// fakeBaseLookup stands in for the git service. Absent bases return
// ErrNoRecordedBase, matching what the real lookups do.
type fakeBaseLookup struct {
	recorded *git.BranchBase
	reflog   *git.BranchBase
}

func (f fakeBaseLookup) BranchBaseFromConfig(_, _ string) (*git.BranchBase, error) {
	if f.recorded == nil {
		return nil, git.ErrNoRecordedBase
	}
	return f.recorded, nil
}

func (f fakeBaseLookup) BranchBaseFromReflog(_, _ string) (*git.BranchBase, error) {
	if f.reflog == nil {
		return nil, git.ErrNoRecordedBase
	}
	return f.reflog, nil
}

func TestResolveBase(t *testing.T) {
	config := &Config{
		DefaultBranch: "main",
		Worktrees: map[string]WorktreeConfig{
			"preview":  {Branch: "preview", MergeInto: "production"},
			"unmerged": {Branch: "feat/x"},
		},
	}

	testCases := []struct {
		lookup baseLookup
		assert func(t *testing.T, base, sha, source string)
		name   string
		wtName string
		branch string
	}{
		{
			name:   "config merge_into wins over everything",
			wtName: "preview",
			branch: "preview",
			lookup: fakeBaseLookup{recorded: &git.BranchBase{Ref: "recorded-base", SHA: "abc"}},
			assert: func(t *testing.T, base, sha, source string) {
				t.Helper()
				assert.Equal(t, "production", base)
				assert.Empty(t, sha, "a declared base has no commit attached")
				assert.Equal(t, BaseSourceConfig, source)
			},
		},
		{
			name:   "config entry matched by branch, not by name",
			wtName: "some-ad-hoc-dir",
			branch: "preview",
			lookup: fakeBaseLookup{},
			assert: func(t *testing.T, base, sha, source string) {
				t.Helper()
				assert.Equal(t, "production", base)
				assert.Empty(t, sha)
				assert.Equal(t, BaseSourceConfig, source)
			},
		},
		{
			name:   "recorded base is used when config declares none",
			wtName: "unmerged",
			branch: "feat/x",
			lookup: fakeBaseLookup{recorded: &git.BranchBase{Ref: "release-1.0", SHA: "deadbeef"}},
			assert: func(t *testing.T, base, sha, source string) {
				t.Helper()
				assert.Equal(t, "release-1.0", base)
				assert.Equal(t, "deadbeef", sha)
				assert.Equal(t, BaseSourceRecorded, source)
			},
		},
		{
			name:   "reflog is the fallback for branches gbm never recorded",
			wtName: "unmerged",
			branch: "feat/x",
			lookup: fakeBaseLookup{reflog: &git.BranchBase{Ref: "release-0.9", SHA: "cafe"}},
			assert: func(t *testing.T, base, sha, source string) {
				t.Helper()
				assert.Equal(t, "release-0.9", base)
				assert.Equal(t, "cafe", sha)
				assert.Equal(t, BaseSourceReflog, source)
			},
		},
		{
			name:   "nothing known falls back to default_branch",
			wtName: "unmerged",
			branch: "feat/x",
			lookup: fakeBaseLookup{},
			assert: func(t *testing.T, base, sha, source string) {
				t.Helper()
				assert.Equal(t, "main", base)
				assert.Empty(t, sha)
				assert.Equal(t, BaseSourceDefault, source, "a guess must be labelled as one")
			},
		},
		{
			name:   "nil lookup still resolves",
			wtName: "unknown",
			branch: "feat/y",
			lookup: nil,
			assert: func(t *testing.T, base, sha, source string) {
				t.Helper()
				assert.Equal(t, "main", base)
				assert.Empty(t, sha)
				assert.Equal(t, BaseSourceDefault, source)
			},
		},
		{
			name:   "a lookup returning nil without an error does not panic",
			wtName: "unmerged",
			branch: "feat/x",
			lookup: nilReturningLookup{},
			assert: func(t *testing.T, base, sha, source string) {
				t.Helper()
				assert.Equal(t, "main", base)
				assert.Empty(t, sha)
				assert.Equal(t, BaseSourceDefault, source)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			base, sha, source := resolveBase(config, tc.wtName, tc.branch, "/some/worktree", tc.lookup)
			tc.assert(t, base, sha, source)
		})
	}
}

// nilReturningLookup breaks the contract by reporting success with no base.
type nilReturningLookup struct{}

func (nilReturningLookup) BranchBaseFromConfig(_, _ string) (*git.BranchBase, error) {
	return nil, nil
}

func (nilReturningLookup) BranchBaseFromReflog(_, _ string) (*git.BranchBase, error) {
	return nil, nil
}

func TestFormatBaseSource(t *testing.T) {
	testCases := []struct {
		assert func(t *testing.T, got string)
		name   string
		source string
	}{
		{
			name:   "a recorded base needs no label",
			source: BaseSourceRecorded,
			assert: func(t *testing.T, got string) {
				t.Helper()
				assert.Empty(t, got)
			},
		},
		{
			name:   "an empty source needs no label",
			source: "",
			assert: func(t *testing.T, got string) {
				t.Helper()
				assert.Empty(t, got)
			},
		},
		{
			name:   "a default is spelled out as an assumption",
			source: BaseSourceDefault,
			assert: func(t *testing.T, got string) {
				t.Helper()
				assert.Contains(t, got, "assumed")
				assert.Contains(t, got, "default_branch")
			},
		},
		{
			name:   "other sources are named",
			source: BaseSourceReflog,
			assert: func(t *testing.T, got string) {
				t.Helper()
				assert.Equal(t, "  (reflog)", got)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.assert(t, formatBaseSource(tc.source))
		})
	}
}

// TestResolveBaseIgnoresLookupErrors pins that a broken lookup degrades to the
// default rather than failing the command.
func TestResolveBaseIgnoresLookupErrors(t *testing.T) {
	config := &Config{DefaultBranch: "trunk"}

	base, sha, source := resolveBase(config, "wt", "feat/x", "/p", erroringLookup{})

	assert.Equal(t, "trunk", base)
	assert.Empty(t, sha)
	assert.Equal(t, BaseSourceDefault, source)
}

type erroringLookup struct{}

func (erroringLookup) BranchBaseFromConfig(_, _ string) (*git.BranchBase, error) {
	return nil, errors.New("git exploded")
}

func (erroringLookup) BranchBaseFromReflog(_, _ string) (*git.BranchBase, error) {
	return nil, errors.New("git exploded")
}
