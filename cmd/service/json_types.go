package service

// WorktreeResponse represents a single worktree in JSON response format.
type WorktreeResponse struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Branch string `json:"branch"`
}

// WorktreeListItemResponse represents a worktree in a list response with additional metadata.
type WorktreeListItemResponse struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Branch  string `json:"branch"`
	Current bool   `json:"current"`
	Tracked bool   `json:"tracked"`
}

// WorktreeAddResponse represents the response when creating a new worktree.
type WorktreeAddResponse struct {
	Worktree WorktreeResponse `json:"worktree"`
	Created  bool             `json:"created"`
}

// WorktreeSwitchResponse represents the response when switching to a worktree.
type WorktreeSwitchResponse struct {
	Worktree WorktreeResponse `json:"worktree"`
	Previous string           `json:"previous,omitempty"`
}

// WorktreeListResponse represents the response for listing worktrees.
type WorktreeListResponse struct {
	Worktrees []WorktreeListItemResponse `json:"worktrees"`
	Count     int                        `json:"count"`
}

// OperationResponse represents a generic operation result.
type OperationResponse struct {
	Operation string `json:"operation"`
	Status    string `json:"status"`
	Message   string `json:"message,omitempty"`
}

// SyncResponse represents the response from a sync operation.
type SyncResponse struct {
	Operation string `json:"operation"`
	Status    string `json:"status"`
	Message   string `json:"message,omitempty"`
	Changed   int    `json:"changed"`
}

// InitResponse represents the response from repository initialization.
type InitResponse struct {
	RepositoryPath string `json:"repository_path"`
	BareRepository string `json:"bare_repository"`
	MainWorktree   string `json:"main_worktree"`
	Created        bool   `json:"created"`
}

// CloneResponse represents the response from a clone operation.
type CloneResponse struct {
	RepositoryPath string `json:"repository_path"`
	BareRepository string `json:"bare_repository"`
	MainWorktree   string `json:"main_worktree"`
	Remote         string `json:"remote"`
	Created        bool   `json:"created"`
}

// Divergence reports how many commits one ref is ahead/behind another.
type Divergence struct {
	Ahead  int `json:"ahead"`
	Behind int `json:"behind"`
}

// WorktreeRebaseResponse represents the response when rebasing a worktree onto
// its base. Commits counts what the base had that the branch did not, so it is
// zero whenever Rebased is false.
type WorktreeRebaseResponse struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	Branch     string `json:"branch"`
	Onto       string `json:"onto"`
	OntoSHA    string `json:"onto_sha,omitempty"`
	BaseSource string `json:"base_source"`
	Commits    int    `json:"commits"`
	Rebased    bool   `json:"rebased"`
}

// Values for WorktreeInfoResponse.BaseSource, in the order they are tried.
const (
	// BaseSourceConfig means base came from merge_into in .gbm/config.yaml.
	BaseSourceConfig = "config"
	// BaseSourceRecorded means gbm saved the base when it created the branch.
	BaseSourceRecorded = "recorded"
	// BaseSourceReflog means base was recovered from the branch's creation entry.
	BaseSourceReflog = "reflog"
	// BaseSourceDefault means nothing was known and base fell back to default_branch.
	BaseSourceDefault = "default"
	// BaseSourceFlag means the caller named the base themselves, as with rebase --onto.
	BaseSourceFlag = "flag"
)

// WorktreeInfoResponse represents detailed info about a single worktree.
//
// Base is the branch the worktree was created from (recorded at `wt add` time
// in `branch.<name>.gbmBase`). It is independent of Upstream — once a branch
// is pushed, Upstream typically points at the same-named remote branch while
// Base still records where to rebase from. BaseSource says how firm that answer
// is, since a default_branch fallback is only ever a guess.
type WorktreeInfoResponse struct {
	Name           string      `json:"name"`
	Path           string      `json:"path"`
	Branch         string      `json:"branch"`
	Head           string      `json:"head"`
	Base           string      `json:"base,omitempty"`
	BaseSource     string      `json:"base_source,omitempty"`
	BaseSHA        string      `json:"base_sha,omitempty"`
	BaseStatus     *Divergence `json:"base_status,omitempty"`
	Upstream       string      `json:"upstream,omitempty"`
	UpstreamStatus *Divergence `json:"upstream_status,omitempty"`
	RemoteBranch   string      `json:"remote_branch,omitempty"`
	Clean          bool        `json:"clean"`
	Current        bool        `json:"current"`
}
