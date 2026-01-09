package worktrees

import (
	"errors"
	"testing"

	"gbm/pkg/tui"
	"github.com/stretchr/testify/assert"
)

func TestNewWorktreeRow(t *testing.T) {
	tests := []struct {
		name       string
		wt         tui.Worktree
		isCurrent  bool
		expect     func(t *testing.T, row *WorktreeRow)
	}{
		{
			name: "linked worktree",
			wt: tui.Worktree{
				Name:   "feature-x",
				Branch: "feature/ABC-123",
				Path:   "/repo/feature-x",
				IsBare: false,
			},
			isCurrent: false,
			expect: func(t *testing.T, row *WorktreeRow) {
				assert.Equal(t, "feature-x", row.Name)
				assert.Equal(t, "feature/ABC-123", row.Branch)
				assert.Equal(t, "/repo/feature-x", row.Path)
				assert.Equal(t, "linked", row.Kind)
				assert.False(t, row.IsCurrent)
				assert.Nil(t, row.Status)
				assert.False(t, row.Loading)
				assert.Nil(t, row.Error)
			},
		},
		{
			name: "bare worktree current",
			wt: tui.Worktree{
				Name:   "main",
				Branch: "main",
				Path:   "/repo",
				IsBare: true,
			},
			isCurrent: true,
			expect: func(t *testing.T, row *WorktreeRow) {
				assert.Equal(t, "main", row.Name)
				assert.Equal(t, "bare", row.Kind)
				assert.True(t, row.IsCurrent)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			row := NewWorktreeRow(tc.wt, tc.isCurrent)
			tc.expect(t, row)
		})
	}
}

func TestToTableRow(t *testing.T) {
	tests := []struct {
		name      string
		row       *WorktreeRow
		expect    func(t *testing.T, tableRow interface{})
	}{
		{
			name: "current worktree with up-to-date status",
			row: &WorktreeRow{
				Name:      "feature-x",
				Branch:    "feature/ABC-123",
				Path:      "/repo/feature-x",
				Kind:      "linked",
				IsCurrent: true,
				Status: &tui.BranchStatus{
					UpToDate: true,
				},
				Loading: false,
				Error:   nil,
			},
			expect: func(t *testing.T, tableRow interface{}) {
				tr := tableRow.(interface{ Cells() []string })
				cells := tr.Cells()
				assert.Equal(t, "* feature-x", cells[0])
				assert.Equal(t, "feature/ABC-123", cells[1])
				assert.Equal(t, "linked", cells[2])
				assert.Equal(t, "✓", cells[3])
			},
		},
		{
			name: "loading status",
			row: &WorktreeRow{
				Name:      "feature-y",
				Branch:    "feature/XYZ-456",
				Path:      "/repo/feature-y",
				Kind:      "linked",
				IsCurrent: false,
				Status:    nil,
				Loading:   true,
				Error:     nil,
			},
			expect: func(t *testing.T, tableRow interface{}) {
				type rowWithCells interface {
					Cells() []string
				}
				cells := tableRow.(rowWithCells).Cells()
				assert.Equal(t, "feature-y", cells[0])
				assert.Equal(t, "⋯", cells[3])
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tableRow := tc.row.ToTableRow()
			assert.Equal(t, len(tableRow.Cells), 4)
			assert.Equal(t, tc.row, tableRow.Data)
		})
	}
}

func TestFormatStatus(t *testing.T) {
	tests := []struct {
		name     string
		status   *tui.BranchStatus
		loading  bool
		err      error
		expectStr string
	}{
		{
			name:     "loading",
			status:   nil,
			loading:  true,
			err:      nil,
			expectStr: "⋯",
		},
		{
			name:     "error",
			status:   nil,
			loading:  false,
			err:      errors.New("fetch failed"),
			expectStr: "✗",
		},
		{
			name:     "nil status",
			status:   nil,
			loading:  false,
			err:      nil,
			expectStr: "—",
		},
		{
			name: "no remote",
			status: &tui.BranchStatus{
				NoRemote: true,
			},
			loading:   false,
			err:       nil,
			expectStr: "?",
		},
		{
			name: "up to date",
			status: &tui.BranchStatus{
				UpToDate: true,
				Ahead:    0,
				Behind:   0,
			},
			loading:   false,
			err:       nil,
			expectStr: "✓",
		},
		{
			name: "ahead",
			status: &tui.BranchStatus{
				UpToDate: false,
				Ahead:    3,
				Behind:   0,
			},
			loading:   false,
			err:       nil,
			expectStr: "↑ 3",
		},
		{
			name: "behind",
			status: &tui.BranchStatus{
				UpToDate: false,
				Ahead:    0,
				Behind:   2,
			},
			loading:   false,
			err:       nil,
			expectStr: "↓ 2",
		},
		{
			name: "diverged ahead and behind",
			status: &tui.BranchStatus{
				UpToDate: false,
				Ahead:    2,
				Behind:   1,
			},
			loading:   false,
			err:       nil,
			expectStr: "↕ 2↑1↓",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := formatStatus(tc.status, tc.loading, tc.err)
			assert.Equal(t, tc.expectStr, result)
		})
	}
}

func TestToTableRowDataField(t *testing.T) {
	row := &WorktreeRow{
		Name:      "feature-x",
		Branch:    "feature/ABC-123",
		Path:      "/repo/feature-x",
		Kind:      "linked",
		IsCurrent: false,
		Status: &tui.BranchStatus{
			Ahead:    1,
			Behind:   0,
			UpToDate: false,
		},
		Loading: false,
		Error:   nil,
	}

	tableRow := row.ToTableRow()

	// Verify the Data field contains the original row
	assert.Equal(t, row, tableRow.Data)

	// Verify we can retrieve the data back as a WorktreeRow
	retrievedRow := tableRow.Data.(*WorktreeRow)
	assert.Equal(t, row.Name, retrievedRow.Name)
	assert.Equal(t, row.Path, retrievedRow.Path)
}

func TestWorktreeRowCurrentIndicator(t *testing.T) {
	tests := []struct {
		name      string
		isCurrent bool
		expected  string
	}{
		{
			name:      "current worktree",
			isCurrent: true,
			expected:  "* worktree-name",
		},
		{
			name:      "not current",
			isCurrent: false,
			expected:  "worktree-name",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			row := &WorktreeRow{
				Name:      "worktree-name",
				Branch:    "main",
				Path:      "/repo",
				Kind:      "linked",
				IsCurrent: tc.isCurrent,
			}

			tableRow := row.ToTableRow()
			assert.Equal(t, tc.expected, tableRow.Cells[0])
		})
	}
}
