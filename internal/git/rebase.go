package git

import (
	"bytes"
	"cmp"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// RebaseResult describes what a rebase did, so callers can report it without
// re-querying the repository.
type RebaseResult struct {
	Branch  string
	Onto    string
	OntoSHA string
	Behind  int
	Rebased bool
}

// HasUncommittedChanges reports whether the worktree has staged, unstaged, or
// untracked changes.
func (s *Service) HasUncommittedChanges(worktreePath string) (bool, error) {
	if worktreePath == "" {
		return false, ErrWorktreePathEmpty
	}

	cmd := exec.Command("git", "-C", worktreePath, "status", "--porcelain")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return false, ClassifyError("status", err, string(output))
	}

	return strings.TrimSpace(string(output)) != "", nil
}

// FetchWorktree updates the remote-tracking refs a worktree can see.
func (s *Service) FetchWorktree(worktreePath, remote string, dryRun bool) error {
	if worktreePath == "" {
		return ErrWorktreePathEmpty
	}

	remote = cmp.Or(remote, "origin")
	cmd := exec.Command("git", "-C", worktreePath, "fetch", remote)

	if dryRun {
		printDryRun(cmd)
		return nil
	}

	var stderr bytes.Buffer
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderr)

	if err := cmd.Run(); err != nil {
		return ClassifyError("fetch", err, stderr.String())
	}

	return nil
}

// ResolveRebaseTarget turns a base such as "master", "origin/master", or
// "release/1.0" into the concrete ref to rebase onto.
//
// The remote's copy wins over the local one, because catching up with what
// everyone else has pushed is the whole point of the rebase. A local branch is
// used only when the remote has nothing by that name.
func (s *Service) ResolveRebaseTarget(worktreePath, base string) (string, error) {
	if worktreePath == "" {
		return "", ErrWorktreePathEmpty
	}
	if base == "" {
		return "", ErrBaseRefEmpty
	}

	// Checked in order: the base as an already-qualified remote ref, then the
	// same name under origin, then a purely local branch.
	candidates := []struct {
		ref  string
		full string
	}{
		{base, "refs/remotes/" + base},
		{"origin/" + base, "refs/remotes/origin/" + base},
		{base, "refs/heads/" + base},
	}

	for _, candidate := range candidates {
		if s.refExists(worktreePath, candidate.full) {
			return candidate.ref, nil
		}
	}

	return "", fmt.Errorf("%w: %s", ErrBranchNotFound, base)
}

// RebaseWorktree replays the worktree's branch on top of onto.
//
// It stops short of running git when the branch already contains everything on
// onto, so that "nothing to do" is reported as a result rather than as git
// output the caller has to interpret.
func (s *Service) RebaseWorktree(worktreePath, onto string, dryRun bool) (*RebaseResult, error) {
	if worktreePath == "" {
		return nil, ErrWorktreePathEmpty
	}
	if onto == "" {
		return nil, ErrBaseRefEmpty
	}

	inProgress, err := s.RebaseInProgress(worktreePath)
	if err != nil {
		return nil, err
	}
	if inProgress {
		return nil, ErrRebaseInProgress
	}

	branch, err := s.GetWorktreeBranch(worktreePath)
	if err != nil {
		return nil, err
	}

	result := &RebaseResult{Branch: branch, Onto: onto}

	if !dryRun {
		result.OntoSHA, err = s.refSHA(worktreePath, onto)
		if err != nil {
			return nil, err
		}

		_, result.Behind, err = s.CountAheadBehind(worktreePath, onto)
		if err != nil {
			return nil, err
		}
		if result.Behind == 0 {
			return result, nil
		}
	}

	cmd := exec.Command("git", "-C", worktreePath, "rebase", onto)

	if dryRun {
		printDryRun(cmd)
		return result, nil
	}

	var stderr bytes.Buffer
	cmd.Stdout = os.Stdout
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderr)

	if err := cmd.Run(); err != nil {
		return nil, ClassifyError("rebase", err, stderr.String())
	}

	result.Rebased = true
	return result, nil
}

// RebaseInProgress reports whether the worktree is sitting in a half-finished
// rebase, which git would refuse to start another one on top of.
//
// Worth asking before checking for uncommitted changes: a conflicted rebase
// looks dirty, and telling someone to stash their conflict markers is no help.
func (s *Service) RebaseInProgress(worktreePath string) (bool, error) {
	if worktreePath == "" {
		return false, ErrWorktreePathEmpty
	}
	return s.rebaseInProgress(worktreePath)
}

func (s *Service) rebaseInProgress(worktreePath string) (bool, error) {
	cmd := exec.Command("git", "-C", worktreePath, "rev-parse", "--git-path", "rebase-merge")
	output, err := cmd.Output()
	if err != nil {
		return false, ClassifyError("rev-parse", err, "")
	}

	mergeDir := strings.TrimSpace(string(output))
	if _, err := os.Stat(mergeDir); err == nil {
		return true, nil
	}

	cmd = exec.Command("git", "-C", worktreePath, "rev-parse", "--git-path", "rebase-apply")
	output, err = cmd.Output()
	if err != nil {
		return false, ClassifyError("rev-parse", err, "")
	}

	_, err = os.Stat(strings.TrimSpace(string(output)))
	return err == nil, nil
}

func (s *Service) refExists(worktreePath, fullRef string) bool {
	cmd := exec.Command("git", "-C", worktreePath, "rev-parse", "--verify", "--quiet", fullRef)
	return cmd.Run() == nil
}

func (s *Service) refSHA(worktreePath, ref string) (string, error) {
	cmd := exec.Command("git", "-C", worktreePath, "rev-parse", ref)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", ClassifyError("rev-parse", err, string(output))
	}
	return strings.TrimSpace(string(output)), nil
}
