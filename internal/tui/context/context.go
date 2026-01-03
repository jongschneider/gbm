package context

import (
	"gbm/internal/git"
	"gbm/internal/jira"
)

// ProgramContext holds global state and services for the TUI application.
// It is passed to all components and provides access to services, dimensions,
// and application state. Based on gh-dash's context pattern.
type ProgramContext struct {
	// Services
	GitService  *git.Service
	JiraService *jira.Service

	// Dimensions (updated on resize)
	ScreenWidth       int
	ScreenHeight      int
	MainContentWidth  int
	MainContentHeight int

	// State
	RepoRoot string
	Error    error

	// Config - stored as interface{} to avoid import cycles
	// Will be typed as *service.Config when used
	Config interface{}

	// Task management (will be added in Task 2)
	// StartTask func(Task) tea.Cmd
}

// NewProgramContext creates a new ProgramContext with default values.
// Services and config are passed in from the caller.
// Config is accepted as interface{} to avoid import cycles.
//
// Example:
//
//	ctx := context.NewProgramContext(gitSvc, jiraSvc, config, repoRoot)
func NewProgramContext(gitSvc *git.Service, jiraSvc *jira.Service, cfg interface{}, repoRoot string) *ProgramContext {
	return &ProgramContext{
		GitService:  gitSvc,
		JiraService: jiraSvc,
		Config:      cfg,
		RepoRoot:    repoRoot,

		// Default dimensions (will be updated on first WindowSizeMsg)
		ScreenWidth:       80,
		ScreenHeight:      24,
		MainContentWidth:  80,
		MainContentHeight: 21, // Reserve 3 lines for footer/header

		// No error initially
		Error: nil,
	}
}
