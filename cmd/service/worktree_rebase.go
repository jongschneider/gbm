package service

import (
	"errors"
	"fmt"
	"gbm/internal/git"

	"github.com/spf13/cobra"
)

// ErrCannotRebaseBare is returned when the rebase target is the bare repository.
var ErrCannotRebaseBare = errors.New("cannot rebase the bare repository")

type rebaseOptions struct {
	name    string
	onto    string
	noFetch bool
}

func newWorktreeRebaseCommand(svc *Service) *cobra.Command {
	var opts rebaseOptions

	cmd := &cobra.Command{
		Use:   "rebase [worktree-name]",
		Short: "Rebase a worktree onto the branch it was cut from",
		Long: `Replay a worktree's commits on top of the latest version of its base.

The base is the branch the worktree should merge back into: merge_into when the
worktree is tracked in .gbm/config.yaml, otherwise the base gbm recorded when it
created the branch, the base git kept in the branch's creation reflog, and
default_branch as a last resort. "gbm worktree info" reports which is in play.

The remote's copy of the base is preferred over the local one, since the point
is to catch up with what has been pushed. The remote is fetched first unless
--no-fetch is given.

This is the catch-up step that "gbm worktree pull" deliberately does not do:
pull syncs a branch with its own counterpart on the remote, and never merges the
base in behind your back.

Examples:
  # Rebase the current worktree onto its base
  gbm worktree rebase

  # Rebase a named worktree
  gbm worktree rebase feature-x

  # Rebase onto something other than the recorded base
  gbm worktree rebase --onto origin/release-2.0

  # Skip the fetch and use the remote-tracking refs already on disk
  gbm worktree rebase --no-fetch`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				opts.name = args[0]
			}
			return runWorktreeRebase(svc, opts)
		},
	}

	cmd.Flags().StringVar(&opts.onto, "onto", "", "Rebase onto this ref instead of the recorded base")
	cmd.Flags().BoolVar(&opts.noFetch, "no-fetch", false, "Do not fetch before rebasing")

	cmd.ValidArgsFunction = func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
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

func runWorktreeRebase(svc *Service, opts rebaseOptions) error {
	target, err := resolveRebaseTarget(svc, opts.name)
	if err != nil {
		return err
	}
	if target.IsBare {
		return reportRebaseError(ErrCannotRebaseBare)
	}

	if err := requireRebaseableWorktree(svc, target); err != nil {
		return err
	}

	base, baseSource := resolveRebaseBase(svc.GetConfig(), target, svc.Git, opts.onto)

	if !opts.noFetch {
		if err := svc.Git.FetchWorktree(target.Path, "origin", ShouldUseDryRun()); err != nil {
			return reportRebaseError(fmt.Errorf("failed to fetch before rebasing: %w", err))
		}
	}

	onto, err := svc.Git.ResolveRebaseTarget(target.Path, base)
	if err != nil {
		return reportRebaseError(fmt.Errorf("could not resolve base %q to a ref to rebase onto: %w", base, err))
	}

	result, err := svc.Git.RebaseWorktree(target.Path, onto, ShouldUseDryRun())
	if err != nil {
		return reportRebaseError(describeRebaseFailure(target.Name, onto, err))
	}

	if ShouldUseDryRun() {
		return nil
	}

	return reportRebase(target, result, baseSource)
}

// resolveRebaseTarget picks the worktree to rebase: the named one, or the one the
// caller is standing in.
func resolveRebaseTarget(svc *Service, name string) (*git.Worktree, error) {
	if name != "" {
		return findWorktreeByName(svc, name)
	}

	current := detectCurrentWorktree(svc)
	if current == nil {
		return nil, reportRebaseError(errors.New("not currently in a worktree; pass a worktree name"))
	}
	return current, nil
}

// requireRebaseableWorktree refuses to rebase over uncommitted work, since a
// rebase that hits a conflict would leave the two tangled together.
//
// An unfinished rebase is checked for first: it makes the worktree look dirty,
// and "commit or stash" is the wrong advice for a pile of conflict markers.
func requireRebaseableWorktree(svc *Service, target *git.Worktree) error {
	inProgress, err := svc.Git.RebaseInProgress(target.Path)
	if err != nil {
		return reportRebaseError(fmt.Errorf("failed to check for an unfinished rebase: %w", err))
	}
	if inProgress {
		return reportRebaseError(describeRebaseFailure(target.Name, "", git.ErrRebaseInProgress))
	}

	dirty, err := svc.Git.HasUncommittedChanges(target.Path)
	if err != nil {
		return reportRebaseError(fmt.Errorf("failed to check for uncommitted changes: %w", err))
	}
	if dirty {
		return reportRebaseError(fmt.Errorf(
			"worktree '%s' has uncommitted changes; commit or stash them before rebasing", target.Name))
	}
	return nil
}

// resolveRebaseBase answers what to rebase onto, and warns when that answer is
// only a guess. An explicit --onto is taken at face value.
func resolveRebaseBase(config *Config, target *git.Worktree, lookup baseLookup, onto string) (base, source string) {
	if onto != "" {
		return onto, BaseSourceFlag
	}

	base, _, source = resolveBase(config, target.Name, target.Branch, target.Path, lookup)
	if source == BaseSourceDefault {
		PrintWarning(fmt.Sprintf(
			"nothing recorded where '%s' was cut from; assuming default_branch %q. Use --onto to be sure",
			target.Branch, base))
	}

	return base, source
}

// describeRebaseFailure turns git's failure into something that says what to do next.
func describeRebaseFailure(name, onto string, err error) error {
	switch {
	case errors.Is(err, git.ErrRebaseInProgress):
		return fmt.Errorf(
			"worktree '%s' is in the middle of a rebase; finish it with 'git rebase --continue' or 'git rebase --abort'", name)
	case errors.Is(err, git.ErrRebaseConflict):
		return fmt.Errorf(
			"rebase onto %s stopped on conflicts in '%s'; resolve them and run 'git rebase --continue', or 'git rebase --abort' to back out",
			onto, name)
	default:
		return fmt.Errorf("failed to rebase worktree '%s' onto %s: %w", name, onto, err)
	}
}

// reportRebaseError routes a failure to the right stream: JSON error output when
// --json is set, otherwise the error itself so cobra reports it.
func reportRebaseError(err error) error {
	if ShouldUseJSON() {
		return HandleError(err.Error())
	}
	return err
}

func reportRebase(target *git.Worktree, result *git.RebaseResult, baseSource string) error {
	if ShouldUseJSON() {
		return OutputJSON(WorktreeRebaseResponse{
			Name:       target.Name,
			Path:       target.Path,
			Branch:     result.Branch,
			Onto:       result.Onto,
			OntoSHA:    result.OntoSHA,
			BaseSource: baseSource,
			Commits:    result.Behind,
			Rebased:    result.Rebased,
		})
	}

	if !result.Rebased {
		PrintSuccess(fmt.Sprintf("'%s' is already up to date with %s", target.Name, result.Onto))
		return nil
	}

	PrintSuccess(fmt.Sprintf("Rebased '%s' onto %s (%s)",
		target.Name, result.Onto, pluralizeCommits(result.Behind)))
	return nil
}

func pluralizeCommits(n int) string {
	if n == 1 {
		return "1 new commit"
	}
	return fmt.Sprintf("%d new commits", n)
}
