package git

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// ErrBaseRefEmpty is returned when a base ref is required but was not supplied.
var ErrBaseRefEmpty = errors.New("base ref cannot be empty")

// ErrNoRecordedBase is returned when nothing is known about where a branch was cut from.
var ErrNoRecordedBase = errors.New("no recorded base for branch")

// baseSHAConfigKey holds the commit the base pointed at when the branch was cut.
// It sits beside the ref SetGbmBase writes, inside the branch's own config
// section, so git discards both when the branch is deleted.
const baseSHAConfigKey = "gbmbasesha"

// reflogCreatedPrefix is what git writes as the reflog subject when a branch is
// created from a named ref, including by "git worktree add -b".
const reflogCreatedPrefix = "branch: Created from "

// BranchBase records the ref a branch was cut from, and the commit that ref
// pointed at when the cut was made. The SHA is worth keeping because the base
// branch moves on afterwards, and "your base advanced" is a different problem
// from "you branched off the wrong thing".
type BranchBase struct {
	Ref string
	SHA string
}

// RecordBranchBase saves the base a branch was created from, both the ref and the
// commit it pointed at. It is best effort by design: callers have already created
// the worktree by the time this runs, so a failure here should not fail their
// command.
func (s *Service) RecordBranchBase(worktreePath, branchName, baseRef string, dryRun bool) error {
	if worktreePath == "" {
		return ErrWorktreePathEmpty
	}
	if branchName == "" {
		return ErrBranchNameEmpty
	}
	if baseRef == "" {
		return ErrBaseRefEmpty
	}

	// Resolve before writing so the recorded SHA is the base as it stood at
	// creation time, not whatever it points at when someone later reads it.
	baseSHA, err := s.resolveRef(worktreePath, baseRef, dryRun)
	if err != nil {
		return fmt.Errorf("failed to resolve base ref %q: %w", baseRef, err)
	}

	if err := s.SetGbmBase(worktreePath, branchName, baseRef, dryRun); err != nil {
		return err
	}
	return s.setBranchConfig(worktreePath, branchName, baseSHAConfigKey, baseSHA, dryRun)
}

// BranchBaseFromConfig returns the base recorded by RecordBranchBase or
// SetGbmBase, and ErrNoRecordedBase when the branch has none.
func (s *Service) BranchBaseFromConfig(worktreePath, branchName string) (*BranchBase, error) {
	ref, err := s.GetGbmBase(worktreePath, branchName)
	if err != nil {
		return nil, err
	}
	if ref == "" {
		return nil, ErrNoRecordedBase
	}

	// A missing SHA is not fatal: bases written by SetGbmBase alone have no SHA,
	// and the ref by itself still answers "what do I target".
	sha, _ := s.branchConfig(worktreePath, branchName, baseSHAConfigKey) //nolint:errcheck // Optional detail

	return &BranchBase{Ref: ref, SHA: sha}, nil
}

// BranchBaseFromReflog recovers the base from the branch's oldest reflog entry,
// which git writes as "branch: Created from <ref>". This is how branches created
// before gbm started recording bases can still report one.
//
// It returns ErrNoRecordedBase when the branch was not created from a named ref,
// or when the reflog has already expired (gc.reflogExpire, 90 days by default).
func (s *Service) BranchBaseFromReflog(worktreePath, branchName string) (*BranchBase, error) {
	if worktreePath == "" {
		return nil, ErrWorktreePathEmpty
	}
	if branchName == "" {
		return nil, ErrBranchNameEmpty
	}

	cmd := exec.Command("git", "-C", worktreePath, "reflog", "show", "--format=%H%x09%gs", branchName)
	output, err := cmd.Output()
	if err != nil {
		return nil, ErrNoRecordedBase
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	oldest := lines[len(lines)-1]

	sha, subject, found := strings.Cut(oldest, "\t")
	if !found {
		return nil, ErrNoRecordedBase
	}

	ref, isCreation := strings.CutPrefix(subject, reflogCreatedPrefix)
	if !isCreation {
		return nil, ErrNoRecordedBase
	}

	// "Created from HEAD" names nothing a caller can target.
	if ref == "" || ref == "HEAD" {
		return nil, ErrNoRecordedBase
	}

	return &BranchBase{Ref: ref, SHA: sha}, nil
}

// resolveRef returns the commit a ref points at.
func (s *Service) resolveRef(worktreePath, ref string, dryRun bool) (string, error) {
	cmd := exec.Command("git", "-C", worktreePath, "rev-parse", ref)

	if dryRun {
		printDryRun(cmd)
		return "", nil
	}

	output, err := cmd.Output()
	if err != nil {
		return "", ClassifyError("rev-parse", err, string(output))
	}
	return strings.TrimSpace(string(output)), nil
}

func (s *Service) setBranchConfig(worktreePath, branchName, key, value string, dryRun bool) error {
	if value == "" {
		return nil
	}

	cmd := exec.Command("git", "-C", worktreePath, "config", "--local", branchConfigKey(branchName, key), value)

	if dryRun {
		printDryRun(cmd)
		return nil
	}

	if output, err := cmd.CombinedOutput(); err != nil {
		return ClassifyError("config", err, string(output))
	}
	return nil
}

func (s *Service) branchConfig(worktreePath, branchName, key string) (string, error) {
	cmd := exec.Command("git", "-C", worktreePath, "config", "--local", "--get", branchConfigKey(branchName, key))
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

func branchConfigKey(branchName, key string) string {
	return fmt.Sprintf("branch.%s.%s", branchName, key)
}
