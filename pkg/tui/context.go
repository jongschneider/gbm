package tui

// Worktree represents a git worktree for display in the TUI.
type Worktree struct {
	Name   string // Worktree name (e.g., "feature-x")
	Branch string // Branch name (e.g., "feature/ABC-123")
	Path   string // Absolute path to the worktree
	IsBare bool   // True if this is the bare repository worktree
}

// BranchStatus represents the sync status of a branch with its remote.
type BranchStatus struct {
	Ahead    int  // Commits ahead of remote
	Behind   int  // Commits behind remote
	UpToDate bool // Both Ahead and Behind are 0
	NoRemote bool // No remote tracking branch configured
}

// GitService defines the interface for git operations needed by the TUI.
type GitService interface {
	BranchExists(branch string) (bool, error)
	ListBranches() ([]string, error)
	ListWorktrees() ([]Worktree, error)
	GetBranchStatus(worktreePath string) (*BranchStatus, error)
	PullWorktree(worktreePath string) error
	PushWorktree(worktreePath string) error
	RemoveWorktree(name string) error
	GetCurrentWorktree() (*Worktree, error)
}

// JiraService defines the interface for JIRA operations needed by the TUI.
type JiraService interface {
	FetchIssues() ([]JiraIssue, error)
}

// WorktreeConfig defines a worktree configuration with optional merge target.
type WorktreeConfig interface {
	GetBranch() string
	GetMergeInto() string
}

// RepoConfig defines the repository configuration needed by the TUI.
type RepoConfig interface {
	GetWorktrees() map[string]WorktreeConfig
}

// JiraIssue represents a JIRA issue for display in the TUI.
type JiraIssue struct {
	Key     string
	Summary string
}

// WorkflowState holds data collected across wizard steps.
type WorkflowState struct {
	WorkflowType string
	WorktreeName string
	BranchName   string
	BaseBranch   string
	JiraIssue    *JiraIssue
}

// Context provides shared state accessible to all TUI components.
type Context struct {
	Width       int
	Height      int
	Theme       *Theme
	State       *WorkflowState
	GitService  GitService
	JiraService JiraService
	Config      RepoConfig
}

// NewContext creates a new Context with default values.
func NewContext() *Context {
	return &Context{
		Theme: DefaultTheme(),
		State: &WorkflowState{},
	}
}

// WithDimensions sets the terminal dimensions and returns the Context.
func (c *Context) WithDimensions(width, height int) *Context {
	c.Width = width
	c.Height = height
	return c
}

// WithTheme sets the theme and returns the Context.
func (c *Context) WithTheme(theme *Theme) *Context {
	c.Theme = theme
	return c
}

// WithGitService sets the git service and returns the Context.
func (c *Context) WithGitService(svc GitService) *Context {
	c.GitService = svc
	return c
}

// WithJiraService sets the JIRA service and returns the Context.
func (c *Context) WithJiraService(svc JiraService) *Context {
	c.JiraService = svc
	return c
}

// WithConfig sets the repository configuration and returns the Context.
func (c *Context) WithConfig(cfg RepoConfig) *Context {
	c.Config = cfg
	return c
}
