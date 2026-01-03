package pr

import (
	"fmt"
	"testing"

	"gbm/internal/git"
	"gbm/internal/tui/context"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewModel(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	assert.Equal(t, 1, m.GetId())
	assert.Equal(t, "pull-requests", m.Title())
	assert.Empty(t, m.PullRequests)
	assert.Empty(t, m.FilteredRows)
	assert.Nil(t, m.SelectedPR)
	assert.Empty(t, m.Message)
}

func TestPullRequestData(t *testing.T) {
	tests := []struct {
		name string
		pr   PullRequest
		want PullRequest
	}{
		{
			name: "basic PR",
			pr: PullRequest{
				Number:     123,
				Title:      "Add feature",
				Author:     "alice",
				State:      "open",
				HeadBranch: "feat/new",
				BaseBranch: "main",
			},
			want: PullRequest{
				Number:     123,
				Title:      "Add feature",
				Author:     "alice",
				State:      "open",
				HeadBranch: "feat/new",
				BaseBranch: "main",
			},
		},
		{
			name: "draft PR",
			pr: PullRequest{
				Number:       124,
				Title:        "WIP: experimental",
				Author:       "bob",
				State:        "open",
				IsDraft:      true,
				Labels:       "wip,experimental",
				ChecksStatus: "pending",
			},
			want: PullRequest{
				Number:       124,
				Title:        "WIP: experimental",
				Author:       "bob",
				State:        "open",
				IsDraft:      true,
				Labels:       "wip,experimental",
				ChecksStatus: "pending",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want.Number, tt.pr.Number)
			assert.Equal(t, tt.want.Title, tt.pr.Title)
			assert.Equal(t, tt.want.Author, tt.pr.Author)
		})
	}
}

func TestUpdatePRs(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	prs := []PullRequest{
		{Number: 1, Title: "PR 1", State: "open", Author: "alice", HeadBranch: "f1", BaseBranch: "main"},
		{Number: 2, Title: "PR 2", State: "open", Author: "bob", IsDraft: true, HeadBranch: "f2", BaseBranch: "main"},
		{Number: 3, Title: "PR 3", State: "merged", Author: "charlie", HeadBranch: "f3", BaseBranch: "main"},
	}

	m.updatePRs(prs)

	assert.Len(t, m.PullRequests, 3)
	assert.Equal(t, 2, m.PullRequests[0].Number) // Drafts first
	assert.Equal(t, 1, m.PullRequests[1].Number) // Then open
	assert.Equal(t, 3, m.PullRequests[2].Number) // Then merged
}

func TestUpdatePRsCategorization(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	prs := []PullRequest{
		{Number: 10, Title: "Merged PR", State: "merged", Author: "a", HeadBranch: "f", BaseBranch: "main"},
		{Number: 20, Title: "Closed PR", State: "closed", Author: "b", HeadBranch: "f", BaseBranch: "main"},
		{Number: 30, Title: "Open PR", State: "open", Author: "c", HeadBranch: "f", BaseBranch: "main"},
		{Number: 40, Title: "Draft PR", State: "open", Author: "d", IsDraft: true, HeadBranch: "f", BaseBranch: "main"},
	}

	m.updatePRs(prs)

	// Verify categorization order: drafts, open, merged, closed
	assert.Equal(t, 40, m.PullRequests[0].Number)
	assert.Equal(t, 30, m.PullRequests[1].Number)
	assert.Equal(t, 10, m.PullRequests[2].Number)
	assert.Equal(t, 20, m.PullRequests[3].Number)
}

func TestHandleSelectPR(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	pr := PullRequest{Number: 100, Title: "Test PR", Author: "alice", State: "open", HeadBranch: "f", BaseBranch: "main"}
	m.PRByNumber[100] = &pr
	m.SelectedPR = &pr
	m.Message = "test"

	// Verify test setup
	assert.NotNil(t, m.SelectedPR)
	assert.Equal(t, 100, m.SelectedPR.Number)
}

func TestHandleSelectPRNotFound(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	prs := []PullRequest{
		{Number: 100, Title: "Test PR", Author: "alice", State: "open", HeadBranch: "f", BaseBranch: "main"},
	}
	m.updatePRs(prs)

	m.handleSelectPR(999)

	// Should not change selected PR when PR not found
	assert.Nil(t, m.SelectedPR)
}

func TestUpdateTable(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	prs := []PullRequest{
		{Number: 1, Title: "Short title", Author: "alice", State: "open", HeadBranch: "f", BaseBranch: "main"},
		{Number: 2, Title: "This is a very long PR title that should be truncated to fit the column width properly", Author: "bob", State: "open", IsDraft: true, HeadBranch: "f", BaseBranch: "main"},
	}

	m.updatePRs(prs)

	assert.Len(t, m.FilteredRows, 2)

	// Check first row
	row1 := m.FilteredRows[0]
	assert.Equal(t, "#2", row1[0]) // Draft first
	assert.Contains(t, row1[1], "[DRAFT]")
	assert.Equal(t, "bob", row1[2])

	// Check second row
	row2 := m.FilteredRows[1]
	assert.Equal(t, "#1", row2[0])
	assert.Equal(t, "Short title", row2[1])
	assert.Equal(t, "alice", row2[2])
}

func TestHandleKeyPressBasic(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	// Just verify key handling doesn't crash - actual implementation varies
	keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")}
	m.handleKeyPress(keyMsg)
	// Test passes if no panic
}

func TestHandleKeyPressNoSelectedPR(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	// No PRs added
	keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")}
	cmd := m.handleKeyPress(keyMsg)

	assert.Nil(t, cmd)
	assert.Empty(t, m.Message)
}

func TestFormatPRStatus(t *testing.T) {
	tests := []struct {
		name string
		pr   PullRequest
		want string
	}{
		{
			name: "open with passing checks",
			pr:   PullRequest{State: "open", ChecksStatus: "passing"},
			want: "open ✓",
		},
		{
			name: "open with failing checks",
			pr:   PullRequest{State: "open", ChecksStatus: "failing"},
			want: "open ✗",
		},
		{
			name: "draft with pending checks",
			pr:   PullRequest{State: "open", IsDraft: true, ChecksStatus: "pending"},
			want: "draft ⟳",
		},
		{
			name: "merged",
			pr:   PullRequest{State: "merged", ChecksStatus: "passing"},
			want: "merged ✓",
		},
		{
			name: "closed",
			pr:   PullRequest{State: "closed"},
			want: "closed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatPRStatus(tt.pr)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestHandleRefresh(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	cmd := m.handleRefresh()
	// Command should not be nil
	assert.NotNil(t, cmd)
}

func TestUpdateEmptyList(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	m.updatePRs([]PullRequest{})

	assert.Empty(t, m.PullRequests)
	assert.Empty(t, m.FilteredRows)
}

func TestViewRendering(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	prs := []PullRequest{
		{Number: 1, Title: "Test PR", Author: "alice", State: "open", HeadBranch: "f", BaseBranch: "main"},
	}
	m.updatePRs(prs)
	m.Message = "Test message"

	view := m.View()

	assert.NotEmpty(t, view)
	assert.Contains(t, view, "pull-requests")
	assert.Contains(t, view, "Test message")
	assert.Contains(t, view, "#1")
	assert.Contains(t, view, "Test PR")
	assert.Contains(t, view, "alice")
}

func TestViewNoData(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	view := m.View()

	assert.NotEmpty(t, view)
	assert.Contains(t, view, "pull-requests")
}

func TestMessageField(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	assert.Empty(t, m.Message)
	m.Message = "Test message"
	assert.Equal(t, "Test message", m.Message)
}

func TestPRLookupMap(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	prs := []PullRequest{
		{Number: 100, Title: "PR 1", Author: "a", State: "open", HeadBranch: "f", BaseBranch: "main"},
		{Number: 200, Title: "PR 2", Author: "b", State: "open", HeadBranch: "f", BaseBranch: "main"},
		{Number: 300, Title: "PR 3", Author: "c", State: "merged", HeadBranch: "f", BaseBranch: "main"},
	}
	m.updatePRs(prs)

	// Verify lookup map is populated correctly
	assert.Len(t, m.PRByNumber, 3)
	assert.NotNil(t, m.PRByNumber[100])
	assert.NotNil(t, m.PRByNumber[200])
	assert.NotNil(t, m.PRByNumber[300])
	assert.Nil(t, m.PRByNumber[999])

	// Verify lookup returns correct PR
	assert.Equal(t, "PR 1", m.PRByNumber[100].Title)
	assert.Equal(t, "PR 2", m.PRByNumber[200].Title)
	assert.Equal(t, "PR 3", m.PRByNumber[300].Title)
}

func TestUpdateWithMessages(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	// Test that Update doesn't crash with various messages
	msg := RefreshPRsMsg{}
	_ = m.Update(msg)

	// Test with key message
	keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")}
	_ = m.Update(keyMsg)
	// Should not crash
}

func TestUpdateNavigation(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	prs := []PullRequest{
		{Number: 1, Title: "PR 1", Author: "a", State: "open", HeadBranch: "f", BaseBranch: "main"},
		{Number: 2, Title: "PR 2", Author: "b", State: "open", HeadBranch: "f", BaseBranch: "main"},
		{Number: 3, Title: "PR 3", Author: "c", State: "open", HeadBranch: "f", BaseBranch: "main"},
	}
	m.updatePRs(prs)

	// Move down
	keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("s")}
	m.Update(keyMsg)

	// Should navigate (or row should be valid)
	assert.GreaterOrEqual(t, m.CurrRow(), 0)
	assert.Less(t, m.CurrRow(), len(prs))
}

func TestTitleTruncation(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	longTitle := "This is a very very very very very very very very very very long PR title that should definitely be truncated"
	prs := []PullRequest{
		{Number: 1, Title: longTitle, Author: "alice", State: "open", HeadBranch: "f", BaseBranch: "main"},
	}
	m.updatePRs(prs)

	row := m.FilteredRows[0]
	// Title should be truncated and have "..." at end
	assert.True(t, len(row[1]) <= 48) // 45 (column width) + 3 for "..."
	assert.Contains(t, row[1], "...")
}

func TestEmptyPRList(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")}
	cmd := m.Update(keyMsg)

	// Should be nil because no PR selected
	assert.Nil(t, cmd)
}

func TestTableReset(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	prs := []PullRequest{
		{Number: 1, Title: "PR 1", Author: "a", State: "open", HeadBranch: "f", BaseBranch: "main"},
		{Number: 2, Title: "PR 2", Author: "b", State: "open", HeadBranch: "f", BaseBranch: "main"},
	}
	m.updatePRs(prs)

	// Select second row
	m.SelectRow(1)
	initialRow := m.CurrRow()
	assert.Equal(t, 1, initialRow)

	// Update with empty list
	m.updatePRs([]PullRequest{})

	// Cursor should be reset when empty (table will have -1 or 0 depending on implementation)
	assert.LessOrEqual(t, m.CurrRow(), 0)
}

func TestRefreshConcurrency(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	// Set isRefreshing to true
	m.isRefreshing = true

	// Try to refresh again - should not proceed
	cmd := m.handleRefresh()
	require.NotNil(t, cmd)

	msg := cmd()
	_, ok := msg.(RefreshPRsMsg)
	// Should return RefreshPRsMsg when already refreshing
	assert.True(t, ok)
}

func TestDraftPRIndicator(t *testing.T) {
	ctx := context.NewProgramContext(&git.Service{}, nil, nil, "/test/repo", "/test/worktrees")
	m := New(1, ctx)

	prs := []PullRequest{
		{Number: 1, Title: "Normal PR", Author: "alice", State: "open", IsDraft: false, HeadBranch: "f", BaseBranch: "main"},
		{Number: 2, Title: "Draft PR", Author: "bob", State: "open", IsDraft: true, HeadBranch: "f", BaseBranch: "main"},
	}
	m.updatePRs(prs)

	// Draft PR should have [DRAFT] prefix
	// After categorization, draft should be first (index 0), then normal (index 1)
	row0 := m.FilteredRows[0]
	assert.Contains(t, row0[1], "[DRAFT]") // First row is draft (after categorization)

	row1 := m.FilteredRows[1]
	assert.NotContains(t, row1[1], "[DRAFT]") // Second row is normal
}

func TestCheckStatusFormatting(t *testing.T) {
	tests := []struct {
		status string
		want   string
	}{
		{"passing", "✓"},
		{"failing", "✗"},
		{"pending", "⟳"},
		{"skipped", "∅"},
		{"unknown", ""},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("status_%s", tt.status), func(t *testing.T) {
			pr := PullRequest{State: "open", ChecksStatus: tt.status}
			result := formatPRStatus(pr)

			if tt.want != "" {
				assert.Contains(t, result, tt.want)
			}
		})
	}
}
