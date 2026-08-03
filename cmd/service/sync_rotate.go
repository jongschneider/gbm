package service

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// performWorktreeSwaps swaps two tracked worktrees that hold each other's desired branch.
//
// Executes three git worktree moves through a temp path:
//  1. A → tmp (frees A's slot, A still on BranchA)
//  2. B → A's slot (B still on BranchB)
//  3. tmp → B's slot
//
// Dirty/untracked files in both worktrees are preserved. On partial failure,
// rolls back completed moves so the user is left with the original layout.
func performWorktreeSwaps(svc *Service, swaps []WorktreeSwap, worktreesDir string, dryRun bool, confirmFunc func(string) bool) error {
	for _, swap := range swaps {
		message := fmt.Sprintf(
			"Swap branches between '%s' (%s) and '%s' (%s)? "+
				"After: '%s' will hold '%s', '%s' will hold '%s'. "+
				"Working-tree contents move with the worktree (dirty files preserved).",
			swap.NameA, swap.BranchA, swap.NameB, swap.BranchB,
			swap.NameA, swap.BranchB, swap.NameB, swap.BranchA,
		)

		if !dryRun && confirmFunc != nil && !confirmFunc(message) {
			PrintMessage("Skipped swap between '%s' and '%s'\n", swap.NameA, swap.NameB)
			continue
		}

		tmpName := fmt.Sprintf("__gbm_swap_%d", time.Now().UnixNano())
		tmpPath := filepath.Join(worktreesDir, tmpName)

		if dryRun {
			fmt.Printf("[DRY RUN] git worktree move %s %s\n", swap.PathA, tmpPath)
			fmt.Printf("[DRY RUN] git worktree move %s %s\n", swap.PathB, swap.PathA)
			fmt.Printf("[DRY RUN] git worktree move %s %s\n", tmpPath, swap.PathB)
			continue
		}

		// Step 1: park A at temp.
		if err := svc.Git.MoveWorktreeByPath(swap.PathA, tmpPath, false); err != nil {
			return fmt.Errorf("swap step 1 (park '%s' at tmp): %w", swap.NameA, err)
		}

		// Step 2: move B into A's slot.
		if err := svc.Git.MoveWorktreeByPath(swap.PathB, swap.PathA, false); err != nil {
			// Roll back step 1.
			if rbErr := svc.Git.MoveWorktreeByPath(tmpPath, swap.PathA, false); rbErr != nil {
				return fmt.Errorf("swap step 2 (move '%s' → '%s'): %w; rollback also failed: %w",
					swap.NameB, swap.NameA, err, rbErr)
			}
			return fmt.Errorf("swap step 2 (move '%s' → '%s'): %w (rolled back)", swap.NameB, swap.NameA, err)
		}

		// Step 3: move parked A into B's now-empty slot.
		if err := svc.Git.MoveWorktreeByPath(tmpPath, swap.PathB, false); err != nil {
			// Roll back steps 2 and 1 in reverse order.
			rb1 := svc.Git.MoveWorktreeByPath(swap.PathA, swap.PathB, false)
			rb2 := svc.Git.MoveWorktreeByPath(tmpPath, swap.PathA, false)
			if rb1 != nil || rb2 != nil {
				return fmt.Errorf("swap step 3 (move tmp → '%s'): %w; rollback failed: rb1=%w rb2=%w",
					swap.NameB, err, rb1, rb2)
			}
			return fmt.Errorf("swap step 3 (move tmp → '%s'): %w (rolled back)", swap.NameB, err)
		}

		PrintSuccess(fmt.Sprintf("Swapped '%s' ↔ '%s' (branches: %s ↔ %s, dirty files preserved)",
			swap.NameA, swap.NameB, swap.BranchA, swap.BranchB))
	}
	return nil
}

// performWorktreeShifts performs the lossless rotation: move the tracked worktree
// (with its WIP) into the missing slot, then move the orphan into the slot the
// tracked worktree just vacated. Two git worktree moves, nothing trashed.
//
// Rollback-safe: if step 2 fails, step 1 is reversed so the user is left with the
// original layout.
func performWorktreeShifts(svc *Service, shifts []WorktreeShift, worktreesDir string, dryRun bool, confirmFunc func(string) bool) error {
	for _, s := range shifts {
		message := fmt.Sprintf(
			"Rotate losslessly: move '%s' (on '%s', preserves WIP) -> '%s', then move orphan '%s' (on '%s') -> '%s'? Nothing is trashed.",
			s.FromName, s.HeldBranch, s.ToName, s.OrphanName, s.DesiredBranch, s.FromName,
		)

		if !dryRun && confirmFunc != nil && !confirmFunc(message) {
			PrintMessage("Skipped shift '%s' -> '%s' / '%s' -> '%s'\n", s.FromName, s.ToName, s.OrphanName, s.FromName)
			continue
		}

		toPath := filepath.Join(worktreesDir, s.ToName)
		fromPath := filepath.Join(worktreesDir, s.FromName)

		if dryRun {
			fmt.Printf("[DRY RUN] git worktree move %s %s   # preserve WIP on '%s'\n", s.FromPath, toPath, s.HeldBranch)
			fmt.Printf("[DRY RUN] git worktree move %s %s   # move orphan on '%s' into vacated slot\n", s.OrphanPath, fromPath, s.DesiredBranch)
			continue
		}

		// Step 1: move the tracked worktree into the missing slot (keeps its WIP).
		if err := svc.Git.MoveWorktreeByPath(s.FromPath, toPath, false); err != nil {
			return fmt.Errorf("shift: failed to move '%s' -> '%s': %w", s.FromName, s.ToName, err)
		}

		// Step 2: move the orphan into the now-vacated original slot.
		if err := svc.Git.MoveWorktreeByPath(s.OrphanPath, fromPath, false); err != nil {
			// Roll back step 1 so the user keeps the original layout.
			if rbErr := svc.Git.MoveWorktreeByPath(toPath, s.FromPath, false); rbErr != nil {
				return fmt.Errorf("shift: move orphan '%s' -> '%s' failed: %w; rollback also failed: %w",
					s.OrphanName, s.FromName, err, rbErr)
			}
			return fmt.Errorf("shift: move orphan '%s' -> '%s' failed: %w (rolled back)", s.OrphanName, s.FromName, err)
		}

		PrintSuccess(fmt.Sprintf("Shifted '%s' -> '%s' (preserved WIP on '%s'), '%s' -> '%s' (on '%s')",
			s.FromName, s.ToName, s.HeldBranch, s.OrphanName, s.FromName, s.DesiredBranch))

		if err := svc.CopyFilesToWorktree(s.ToName); err != nil {
			PrintWarning(fmt.Sprintf("File copy failed for worktree '%s': %v", s.ToName, err))
		}
		if err := svc.CopyFilesToWorktree(s.FromName); err != nil {
			PrintWarning(fmt.Sprintf("File copy failed for worktree '%s': %v", s.FromName, err))
		}
	}
	return nil
}

// performWorktreeAdoptions handles branch changes whose desired branch is already
// held by an orphan (ad-hoc) worktree.
//
// Three steps, rollback-safe:
//  1. Park existing tracked worktree at a temp path (git worktree move; preserves
//     its dirty files). If this fails, no state has changed.
//  2. Move orphan into the now-empty slot. On failure, roll back step 1 by
//     moving the parked worktree back to its original path.
//  3. Trash the parked worktree (its branch is being repointed; its working
//     tree goes to macOS Trash). On failure here the adoption is already done;
//     emit a warning so the user knows a stray temp worktree exists.
func performWorktreeAdoptions(svc *Service, adoptions []WorktreeAdoption, worktreesDir string, dryRun bool, confirmFunc func(string) bool) error {
	for _, adopt := range adoptions {
		message := fmt.Sprintf(
			"Worktree '%s' is on '%s' but config wants '%s'. Adopt orphan '%s' (already on '%s') as the new '%s'? "+
				"'%s' (with its dirty files) will be moved to Trash; orphan's dirty files preserved.",
			adopt.Name, adopt.CurrentBranch, adopt.DesiredBranch,
			adopt.OrphanName, adopt.DesiredBranch, adopt.Name, adopt.Name,
		)

		if !dryRun && confirmFunc != nil && !confirmFunc(message) {
			PrintMessage("Skipped adoption of '%s' as '%s'\n", adopt.OrphanName, adopt.Name)
			continue
		}

		oldPath := filepath.Join(worktreesDir, adopt.Name)
		// Include the original worktree name in the tmp slot so the eventual
		// Trash entry (which timestamps this name further) is still discoverable.
		tmpName := fmt.Sprintf("__gbm_adopt_%s_%d", adopt.Name, time.Now().UnixNano())
		tmpPath := filepath.Join(worktreesDir, tmpName)

		if dryRun {
			fmt.Printf("[DRY RUN] git worktree move %s %s   # park existing\n", oldPath, tmpPath)
			fmt.Printf("[DRY RUN] git worktree move %s %s   # adopt orphan\n", adopt.OrphanPath, oldPath)
			fmt.Printf("[DRY RUN] trash worktrees/%s        # discard parked old worktree\n", tmpName)
			continue
		}

		// Step 1: park the existing tracked worktree at tmp.
		if err := svc.Git.MoveWorktreeByPath(oldPath, tmpPath, false); err != nil {
			return fmt.Errorf("adoption: failed to park '%s' at tmp: %w", adopt.Name, err)
		}

		// Step 2: move orphan into the now-empty slot.
		if err := svc.Git.MoveWorktreeByPath(adopt.OrphanPath, oldPath, false); err != nil {
			// Roll back step 1.
			if rbErr := svc.Git.MoveWorktreeByPath(tmpPath, oldPath, false); rbErr != nil {
				return fmt.Errorf("adoption: move orphan '%s' → '%s' failed: %w; rollback also failed: %w (parked at %s)",
					adopt.OrphanName, adopt.Name, err, rbErr, tmpPath)
			}
			return fmt.Errorf("adoption: move orphan '%s' → '%s' failed: %w (rolled back)",
				adopt.OrphanName, adopt.Name, err)
		}

		// Step 3: discard the parked worktree (its dirty files → Trash, branch
		// ref untouched). On failure, roll back steps 2 and 1 so the user is
		// left with the original layout: orphan back at its original path,
		// existing tracked worktree back in its slot.
		if _, err := svc.Git.RemoveWorktree(tmpName, true, false); err != nil {
			if rbErr := rollbackAdoption(svc, adopt.OrphanPath, oldPath, tmpPath); rbErr != nil {
				return fmt.Errorf("adoption: discard of parked '%s' failed: %w; rollback also failed: %w",
					adopt.Name, err, rbErr)
			}
			return fmt.Errorf("adoption: discard of parked '%s' failed: %w (rolled back)", adopt.Name, err)
		}

		PrintSuccess(fmt.Sprintf("Adopted '%s' as '%s' (branch: %s)", adopt.OrphanName, adopt.Name, adopt.DesiredBranch))

		if err := svc.CopyFilesToWorktree(adopt.Name); err != nil {
			PrintWarning(fmt.Sprintf("File copy failed for worktree '%s': %v", adopt.Name, err))
		}
	}
	return nil
}

// rollbackAdoption reverses the two git-worktree-moves performed during adoption
// before the trash step. orphanPath is where the orphan started, oldPath is the
// slot that originally held the tracked worktree, tmpPath is where the tracked
// worktree was parked.
//
// If the parked worktree is no longer at tmpPath (e.g. Trash partially succeeded
// before git metadata cleanup failed), we cannot fully restore — return an error
// describing what couldn't be reversed so the caller can surface it.
func rollbackAdoption(svc *Service, orphanPath, oldPath, tmpPath string) error {
	// Reverse step 2: move orphan back to its original path.
	if err := svc.Git.MoveWorktreeByPath(oldPath, orphanPath, false); err != nil {
		return fmt.Errorf("restore orphan to %s: %w", orphanPath, err)
	}

	// Reverse step 1: move parked worktree back into its original slot.
	// If the parked dir is gone (trashed before metadata cleanup failed), we
	// cannot restore it — leave it to the user to recover from ~/.Trash.
	if _, statErr := os.Stat(tmpPath); statErr != nil {
		return fmt.Errorf("parked worktree at %s no longer exists (likely already in Trash); orphan restored but old slot remains empty: %w", tmpPath, statErr)
	}
	if err := svc.Git.MoveWorktreeByPath(tmpPath, oldPath, false); err != nil {
		return fmt.Errorf("restore parked worktree to %s: %w", oldPath, err)
	}
	return nil
}

// performWorktreeRedirects renames a tracked worktree (sitting on a branch a
// missing slot wants) into that missing slot via git worktree move. This
// preserves dirty/untracked files. The original slot is then queued as a
// fresh Missing so createMissingWorktrees creates a clean worktree on the
// BC's originally desired branch.
//
// On user decline, leaves the BC and Missing entries in place so the
// downstream destructive recreate path can handle them instead (which still
// works thanks to the topo-sorted BC ordering and BC-before-Missing flow).
func performWorktreeRedirects(svc *Service, status *SyncStatus, worktreesDir string, dryRun bool, confirmFunc func(string) bool) error {
	for _, r := range status.WorktreeRedirects {
		message := fmt.Sprintf(
			"Rename worktree '%s' (on '%s', preserves any WIP) -> '%s' to satisfy the missing config slot, then create a fresh '%s' on '%s'?",
			r.FromName, r.HeldBranch, r.ToName, r.FromName, r.FreshBranch,
		)

		if !dryRun && confirmFunc != nil && !confirmFunc(message) {
			PrintMessage("Skipped redirect '%s' -> '%s' (will fall back to destructive recreate)\n", r.FromName, r.ToName)
			continue
		}

		newPath := filepath.Join(worktreesDir, r.ToName)
		if dryRun {
			fmt.Printf("[DRY RUN] git worktree move %s %s   # preserve WIP on '%s'\n", r.FromPath, newPath, r.HeldBranch)
			fmt.Printf("[DRY RUN] create fresh worktree '%s' on '%s'\n", r.FromName, r.FreshBranch)
			continue
		}

		if err := svc.Git.MoveWorktreeByPath(r.FromPath, newPath, false); err != nil {
			return fmt.Errorf("redirect: failed to move '%s' to '%s': %w", r.FromName, r.ToName, err)
		}

		PrintSuccess(fmt.Sprintf("Redirected '%s' -> '%s' (preserved work on '%s')", r.FromName, r.ToName, r.HeldBranch))

		if err := svc.CopyFilesToWorktree(r.ToName); err != nil {
			PrintWarning(fmt.Sprintf("File copy failed for worktree '%s': %v", r.ToName, err))
		}

		// Consume the underlying BC + Missing now that the move succeeded,
		// and queue a fresh Missing for the now-empty original slot.
		delete(status.BranchChanges, r.FromName)
		status.MissingWorktrees = removeStringFromSlice(status.MissingWorktrees, r.ToName)
		status.MissingWorktrees = append(status.MissingWorktrees, r.FromName)
	}
	return nil
}

func removeStringFromSlice(s []string, v string) []string {
	for i, x := range s {
		if x == v {
			return append(s[:i], s[i+1:]...)
		}
	}
	return s
}
