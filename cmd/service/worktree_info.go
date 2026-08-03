package service

import (
	"errors"
	"fmt"
	"gbm/internal/git"
	"os"

	"github.com/spf13/cobra"
)

func newWorktreeInfoCommand(svc *Service) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "info [worktree-name]",
		Short: "Show detailed info about a worktree",
		Long: `Show detailed info about a worktree, including the base branch it was created
from (recorded at 'wt add' time), the upstream tracking branch, divergence
against each, and working-tree status.

Usage:
  gbm wt info                    # Info for the current worktree
  gbm wt info <worktree-name>    # Info for a specific worktree
  gbm wt info --json             # Machine-readable output`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := ""
			if len(args) == 1 && args[0] != "." {
				target = args[0]
			}
			return runWorktreeInfo(svc, target)
		},
	}

	cmd.ValidArgsFunction = func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		completions, err := generateWorktreeCompletions(svc)
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return completions, cobra.ShellCompDirectiveNoFileComp
	}

	return cmd
}

func runWorktreeInfo(svc *Service, target string) error {
	worktrees, err := svc.Git.ListWorktrees(false)
	if err != nil {
		return fmt.Errorf("failed to list worktrees: %w", err)
	}

	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get working directory: %w", err)
	}
	_, currentName, err := svc.Git.IsInWorktree(wd)
	if err != nil {
		return fmt.Errorf("failed to determine current worktree: %w", err)
	}

	name := target
	if name == "" {
		name = currentName
	}
	if name == "" {
		return errors.New("not currently in a worktree; pass a worktree name")
	}

	var wt *git.Worktree
	for i := range worktrees {
		if worktrees[i].Name == name {
			wt = &worktrees[i]
			break
		}
	}
	if wt == nil {
		return fmt.Errorf("worktree '%s' not found", name)
	}
	if wt.IsBare {
		return errors.New("cannot show info for bare repository")
	}

	info, err := buildWorktreeInfo(svc, wt, currentName)
	if err != nil {
		return err
	}

	if ShouldUseJSON() {
		return OutputJSON(info)
	}
	printWorktreeInfo(info)
	return nil
}

func buildWorktreeInfo(svc *Service, wt *git.Worktree, currentName string) (*WorktreeInfoResponse, error) {
	branch, err := svc.Git.GetWorktreeBranch(wt.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to get branch: %w", err)
	}

	head, err := svc.Git.GetHeadCommit(wt.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to get HEAD: %w", err)
	}

	upstream, err := svc.Git.GetUpstreamBranch(wt.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to get upstream: %w", err)
	}

	base, baseSHA, baseSource := resolveBase(svc.GetConfig(), wt.Name, branch, wt.Path, svc.Git)

	clean, err := svc.Git.IsWorktreeClean(wt.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to check status: %w", err)
	}

	info := &WorktreeInfoResponse{
		Name:       wt.Name,
		Path:       wt.Path,
		Branch:     branch,
		Head:       head,
		Base:       base,
		BaseSource: baseSource,
		BaseSHA:    baseSHA,
		Upstream:   upstream,
		Clean:      clean,
		Current:    wt.Name == currentName,
	}

	info.BaseStatus = divergenceAgainst(svc, wt.Path, base)
	info.UpstreamStatus = divergenceAgainst(svc, wt.Path, upstream)

	remoteCandidate := "origin/" + branch
	if exists, err := svc.Git.BranchExistsInPath(wt.Path, remoteCandidate); err == nil && exists {
		info.RemoteBranch = remoteCandidate
	}

	return info, nil
}

// baseLookup reads what the repository knows about where a branch was cut from.
type baseLookup interface {
	BranchBaseFromConfig(worktreePath, branchName string) (*git.BranchBase, error)
	BranchBaseFromReflog(worktreePath, branchName string) (*git.BranchBase, error)
}

// resolveBase answers "what should a pull request from this worktree target", and
// reports how firm that answer is.
//
// Config comes first because a tracked worktree's merge_into is a deliberate
// declaration. Otherwise fall back to what the repository remembers about the
// branch: the base gbm recorded at creation, then the base git recorded in the
// reflog, which is the only source that works for branches created before gbm
// started recording. default_branch is last and is only ever a guess.
func resolveBase(config *Config, name, branch, worktreePath string, lookup baseLookup) (base, sha, source string) {
	if wtConfig, ok := configEntryFor(config, name, branch); ok && wtConfig.MergeInto != "" {
		return wtConfig.MergeInto, "", BaseSourceConfig
	}

	if lookup != nil && branch != "" {
		if recorded, err := lookup.BranchBaseFromConfig(worktreePath, branch); err == nil && recorded != nil && recorded.Ref != "" {
			return recorded.Ref, recorded.SHA, BaseSourceRecorded
		}
		if fromReflog, err := lookup.BranchBaseFromReflog(worktreePath, branch); err == nil && fromReflog != nil && fromReflog.Ref != "" {
			return fromReflog.Ref, fromReflog.SHA, BaseSourceReflog
		}
	}

	return config.DefaultBranch, "", BaseSourceDefault
}

// configEntryFor finds the config entry governing a worktree: the entry declared
// under the same name, or failing that any entry claiming its branch.
func configEntryFor(config *Config, name, branch string) (WorktreeConfig, bool) {
	if wtConfig, ok := config.Worktrees[name]; ok {
		return wtConfig, true
	}
	for _, candidate := range config.Worktrees {
		if candidate.Branch != "" && candidate.Branch == branch {
			return candidate, true
		}
	}
	return WorktreeConfig{}, false
}

// divergenceAgainst returns ahead/behind counts of HEAD vs `against`, or nil if
// `against` is empty, doesn't exist, or git can't be queried (best-effort).
func divergenceAgainst(svc *Service, worktreePath, against string) *Divergence {
	if against == "" {
		return nil
	}
	exists, err := svc.Git.BranchExistsInPath(worktreePath, against)
	if err != nil || !exists {
		return nil
	}
	ahead, behind, err := svc.Git.CountAheadBehind(worktreePath, against)
	if err != nil {
		return nil
	}
	return &Divergence{Ahead: ahead, Behind: behind}
}

func printWorktreeInfo(info *WorktreeInfoResponse) {
	fmt.Printf("worktree: %s\n", info.Name)
	fmt.Printf("path:     %s\n", info.Path)
	fmt.Printf("branch:   %s\n", info.Branch)
	fmt.Printf("head:     %s\n", info.Head)

	if info.Base != "" {
		fmt.Printf("base:     %s%s%s\n", info.Base, formatBaseSource(info.BaseSource), formatDivergence(info.BaseStatus))
	} else {
		fmt.Println("base:     (not recorded)")
	}

	if info.Upstream != "" {
		fmt.Printf("upstream: %s%s\n", info.Upstream, formatDivergence(info.UpstreamStatus))
	} else {
		fmt.Println("upstream: (not set)")
	}

	if info.RemoteBranch != "" {
		fmt.Printf("remote:   %s\n", info.RemoteBranch)
	} else {
		fmt.Println("remote:   (not pushed)")
	}

	status := "clean"
	if !info.Clean {
		status = "dirty"
	}
	if info.Current {
		status += " (current)"
	}
	fmt.Printf("status:   %s\n", status)
}

// formatBaseSource labels where the base came from, so a fallback does not read
// like a fact. A recorded base is the expected case and needs no label.
func formatBaseSource(source string) string {
	switch source {
	case "", BaseSourceRecorded:
		return ""
	case BaseSourceDefault:
		return "  (assumed: default_branch)"
	default:
		return "  (" + source + ")"
	}
}

func formatDivergence(d *Divergence) string {
	if d == nil {
		return ""
	}
	if d.Ahead == 0 && d.Behind == 0 {
		return " (up to date)"
	}
	return fmt.Sprintf(" (%d ahead, %d behind)", d.Ahead, d.Behind)
}
