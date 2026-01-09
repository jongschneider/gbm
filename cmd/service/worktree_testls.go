package service

import (
	"fmt"
	"os"
	"time"

	"gbm/internal/testing"
	"gbm/pkg/tui"
	worktreesec "gbm/pkg/tui/sections/worktree"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

// testlsWrapperModel wraps a tui.Section to make it compatible with tea.Model.
type testlsWrapperModel struct {
	section tui.Section
}

// newTestlsWrapperModel creates a new wrapper model.
func newTestlsWrapperModel(section tui.Section) *testlsWrapperModel {
	return &testlsWrapperModel{section: section}
}

// Init delegates to the wrapped section.
func (m *testlsWrapperModel) Init() tea.Cmd {
	return m.section.Init()
}

// Update delegates to the wrapped section and converts return type.
func (m *testlsWrapperModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle section completion (Enter key selection)
	if _, ok := msg.(tui.SectionCompleteMsg); ok {
		return m, tea.Quit
	}

	// Handle section cancellation (q key exit)
	if _, ok := msg.(tui.SectionCancelMsg); ok {
		return m, tea.Quit
	}

	updatedSection, cmd := m.section.Update(msg)
	m.section = updatedSection
	return m, cmd
}

// View delegates to the wrapped section.
func (m *testlsWrapperModel) View() string {
	return m.section.View()
}

func newWorktreeTestlsCommand(svc *Service) *cobra.Command {
	var delayMs int

	cmd := &cobra.Command{
		Use:   "testls",
		Short: "Test the worktree list section TUI",
		Long: `Launch the interactive TUI worktree list with mock data.

This command is useful for testing and developing the worktree list UI without
affecting real repositories or making actual git operations.

The TUI displays:
- Worktree name with current indicator (*)
- Branch name for each worktree
- Kind (worktree or bare)
- Sync status with remote (up-to-date, ahead, behind, diverged, no remote)

Navigation:
- Arrow keys or j/k to navigate
- Enter/space to select a worktree
- l to pull the selected worktree
- p to push the selected worktree
- d to delete the selected worktree
- q or esc to quit

With --delay flag, status loading is delayed to simulate network latency.
This allows testing the loading spinner and async status updates.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runWorktreeTestlsCommand(cmd, delayMs)
		},
	}

	cmd.Flags().IntVar(&delayMs, "delay", 0, "simulate network latency in milliseconds (0-5000)")

	return cmd
}

// runWorktreeTestlsCommand runs the worktree list section with mock data.
func runWorktreeTestlsCommand(cmd *cobra.Command, delayMs int) error {
	// Validate delay flag
	if delayMs < 0 || delayMs > 5000 {
		return fmt.Errorf("delay must be between 0 and 5000 milliseconds")
	}

	// Create mock worktrees with various statuses
	mockWorktrees := []tui.Worktree{
		{Name: "main-feature", Branch: "feature/auth", Path: "/tmp/worktrees/main-feature", IsBare: false},
		{Name: "api-refactor", Branch: "refactor/api", Path: "/tmp/worktrees/api-refactor", IsBare: false},
		{Name: "bugfix-cache", Branch: "bugfix/cache", Path: "/tmp/worktrees/bugfix-cache", IsBare: false},
		{Name: "experiment", Branch: "experimental/new-algo", Path: "/tmp/worktrees/experiment", IsBare: false},
		{Name: "docs-update", Branch: "docs/readme", Path: "/tmp/worktrees/docs-update", IsBare: false},
		{Name: "release-prep", Branch: "release/v2.0", Path: "/tmp/worktrees/release-prep", IsBare: false},
	}

	// Create branch statuses for various scenarios
	branchStatuses := map[string]*tui.BranchStatus{
		"/tmp/worktrees/main-feature": {UpToDate: true},      // Up to date
		"/tmp/worktrees/api-refactor": {Ahead: 3},            // Ahead of remote
		"/tmp/worktrees/bugfix-cache": {Behind: 2},           // Behind remote
		"/tmp/worktrees/experiment":   {Ahead: 5, Behind: 1}, // Diverged
		"/tmp/worktrees/docs-update":  {NoRemote: true},      // No remote tracking
		"/tmp/worktrees/release-prep": {UpToDate: true},      // Up to date
	}

	// Create mock git service with sample data
	mockGit := testing.NewMockGitService().
		WithWorktrees(mockWorktrees).
		WithBranchStatuses(branchStatuses).
		WithCurrentWorktree(&mockWorktrees[0]).  // Set first as current
		WithTrackedBranches("main", "release/*") // Configure protected branches

	// Apply delay if specified
	if delayMs > 0 {
		mockGit = mockGit.WithDelay(time.Duration(delayMs) * time.Millisecond)
	}

	// Create TUI context with mock service
	ctx := tui.NewContext().
		WithDimensions(120, 30).
		WithTheme(tui.DefaultTheme()).
		WithGitService(mockGit)

	// Open input for TUI
	input, err := os.Open("/dev/tty")
	if err != nil {
		return fmt.Errorf("failed to open /dev/tty: %w", err)
	}
	defer func() {
		_ = input.Close()
	}()

	// Create and run the worktree section with wrapper
	section := worktreesec.New(cmd.Context(), ctx)
	wrapper := newTestlsWrapperModel(section)
	p := tea.NewProgram(wrapper, tea.WithInput(input), tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		return fmt.Errorf("testls error: %w", err)
	}

	// Check the final state and output result
	if w, ok := finalModel.(*testlsWrapperModel); ok {
		if section, ok := w.section.(*worktreesec.Model); ok {
			if selectedPath := section.SelectedPath(); selectedPath != "" {
				// User selected a worktree - print the path
				fmt.Println(selectedPath)
				fmt.Fprintf(os.Stderr, "Selected: %s\n", selectedPath)
				return nil
			}
		}
	}

	// User cancelled without selection
	return nil
}
