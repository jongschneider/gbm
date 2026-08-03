package service

import (
	"bufio"
	"fmt"
	"gbm/internal/git"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// SyncStatus represents the synchronization status between config and actual worktrees.
type SyncStatus struct {
	MissingWorktrees  []string                // Worktrees in config but not on disk
	OrphanedWorktrees map[string]string       // Worktrees on disk but not in config (name -> branch)
	BranchChanges     map[string]BranchChange // Worktrees where branch differs from config
	WorktreeMoves     []WorktreeMove          // Orphans adopted to satisfy a missing config entry
	WorktreeSwaps     []WorktreeSwap          // Two tracked worktrees swapping branches
	WorktreeAdoptions []WorktreeAdoption      // Branch change satisfied by adopting an orphan on the desired branch
	WorktreeRedirects []WorktreeRedirect      // Tracked BC worktree renamed into a missing slot whose branch it already holds
	WorktreeShifts    []WorktreeShift         // Lossless rotation: BC worktree fills a missing slot, orphan fills the BC's vacated slot
	InSync            bool                    // True if everything matches
}

// BranchChange represents a worktree where the branch needs to change.
type BranchChange struct {
	WorktreeName  string
	CurrentBranch string
	DesiredBranch string
}

// WorktreeMove represents an orphan worktree being renamed to fill a missing config slot.
type WorktreeMove struct {
	OldName string
	NewName string
	Branch  string
}

// WorktreeSwap represents two tracked worktrees that hold each other's desired branch.
// Resolved by moving both through a temp path so dirty/untracked files are preserved
// in both worktrees.
type WorktreeSwap struct {
	NameA, BranchA string // worktree A currently holds BranchA; config wants BranchB
	PathA          string
	NameB, BranchB string // worktree B currently holds BranchB; config wants BranchA
	PathB          string
}

// WorktreeAdoption represents a branch change whose desired branch is already
// checked out in an orphan (ad-hoc) worktree. Resolved by tearing down the
// existing tracked worktree (its dirty work goes to Trash) and renaming the
// orphan into its slot via git worktree move (preserves orphan's dirty work).
type WorktreeAdoption struct {
	Name          string // tracked worktree being repointed
	CurrentBranch string // branch the tracked worktree is on now (will be torn down)
	OrphanName    string // ad-hoc worktree to adopt
	OrphanPath    string
	DesiredBranch string // == orphan's branch
}

// WorktreeRedirect represents a tracked worktree (with a pending BranchChange)
// whose CurrentBranch happens to match the DesiredBranch of a missing config
// slot. Resolved losslessly by renaming the worktree into the missing slot
// via git worktree move (preserves dirty/untracked files), then creating a
// fresh worktree at the original slot on its config-desired branch.
//
// Without this pass, sync would destructively trash the worktree's WIP and
// then create both slots from scratch.
type WorktreeRedirect struct {
	FromName    string // current slot name (will end up empty + then recreated fresh)
	ToName      string // missing slot name being filled by the rename
	HeldBranch  string // branch being preserved (BC.CurrentBranch == Missing's desired)
	FreshBranch string // branch the fresh worktree at FromName will check out (BC.DesiredBranch)
	FromPath    string // current path of the worktree to move
}

// WorktreeShift represents a fully lossless rotation: a tracked worktree (with a
// pending BranchChange) whose CURRENT branch fills a missing config slot, and
// whose DESIRED branch is already held by an orphan (ad-hoc) worktree. Resolved
// with two git worktree moves and zero data loss:
//
//  1. FromName (on HeldBranch, + WIP) → ToName   — fills the missing slot
//  2. OrphanName (on DesiredBranch)   → FromName — fills the now-vacated slot
//
// This strictly dominates the alternatives: adoption would trash FromName's WIP,
// and a redirect would try to create FromName fresh on DesiredBranch and fail
// because the orphan already has that branch checked out.
type WorktreeShift struct {
	FromName      string // BC slot: vacated by step 1, refilled by the orphan in step 2
	ToName        string // missing slot filled by FromName's dir (preserves its WIP)
	HeldBranch    string // branch preserved by moving FromName → ToName (BC.CurrentBranch)
	OrphanName    string // orphan moved into FromName's vacated slot
	OrphanPath    string // current path of the orphan
	DesiredBranch string // branch the orphan holds (== BC.DesiredBranch)
	FromPath      string // current path of the worktree being moved into ToName
}

func newSyncCommand(svc *Service) *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Synchronize worktrees with config.yaml definitions",
		Long: `Synchronize worktrees with config.yaml definitions.

Creates missing worktrees defined in config.yaml and updates worktrees that
are on the wrong branch. Ad-hoc worktrees (not in config) are left alone.

Destructive operations (removing/recreating worktrees) will prompt for
confirmation unless --force is specified.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Fetch from remote first to ensure we have latest refs
			PrintMessage("Fetching from remote...\n")
			if err := svc.Git.Fetch(ShouldUseDryRun()); err != nil {
				return fmt.Errorf("failed to fetch from remote: %w", err)
			}

			// Get sync status
			status, err := getSyncStatus(svc, ShouldUseDryRun())
			if err != nil {
				return err
			}

			// In dry-run mode, just show what would happen
			if ShouldUseDryRun() {
				return showSyncStatus(svc, status)
			}

			// Check if everything is in sync
			if status.InSync {
				PrintSuccess("All worktrees are in sync with config.yaml")
				return nil
			}

			// Create confirmation function
			var confirmFunc func(string) bool
			if force {
				confirmFunc = func(message string) bool {
					PrintMessage("%s [forced: yes]\n", message)
					return true
				}
			} else {
				confirmFunc = func(message string) bool {
					fmt.Print(message + " (y/N): ")
					reader := bufio.NewReader(os.Stdin)
					response, err := reader.ReadString('\n')
					if err != nil {
						return false
					}
					response = strings.TrimSpace(strings.ToLower(response))
					return response == "y" || response == "yes"
				}
			}

			// Perform sync
			return performSync(svc, status, ShouldUseDryRun(), confirmFunc)
		},
	}

	cmd.Flags().BoolVarP(&force, "force", "f", false, "Skip confirmation prompts for destructive operations")

	return cmd
}

// getSyncStatus compares configured worktrees with actual worktrees and returns the differences.
func getSyncStatus(svc *Service, _ bool) (*SyncStatus, error) {
	config := svc.GetConfig()

	// Get actual worktrees from git (always read real state, even in dry-run)
	actualWorktrees, err := svc.Git.ListWorktrees(false)
	if err != nil {
		return nil, fmt.Errorf("failed to list worktrees: %w", err)
	}

	// Build maps for easier comparison
	actualMap := make(map[string]git.Worktree)
	for _, wt := range actualWorktrees {
		if !wt.IsBare {
			actualMap[wt.Name] = wt
		}
	}

	status := &SyncStatus{
		MissingWorktrees:  []string{},
		OrphanedWorktrees: make(map[string]string),
		BranchChanges:     make(map[string]BranchChange),
		WorktreeMoves:     []WorktreeMove{},
		WorktreeSwaps:     []WorktreeSwap{},
		WorktreeAdoptions: []WorktreeAdoption{},
		WorktreeRedirects: []WorktreeRedirect{},
		WorktreeShifts:    []WorktreeShift{},
		InSync:            true,
	}

	// Temporary maps for missing and orphaned before move detection
	missingMap := make(map[string]string)  // name -> branch
	orphanedMap := make(map[string]string) // name -> branch

	// Find missing worktrees (in config but not on disk)
	for name, configEntry := range config.Worktrees {
		actual, exists := actualMap[name]
		if !exists {
			missingMap[name] = configEntry.Branch
			status.InSync = false
			continue
		}

		// Check if branch matches
		if actual.Branch != configEntry.Branch {
			status.BranchChanges[name] = BranchChange{
				WorktreeName:  name,
				CurrentBranch: actual.Branch,
				DesiredBranch: configEntry.Branch,
			}
			status.InSync = false
		}
	}

	// Find orphaned worktrees (on disk but not in config)
	// Note: Orphaned worktrees are OK - they're ad-hoc worktrees created manually
	// They don't affect InSync status, but we track them for:
	// - Move detection (can be renamed to match config)
	// - Display to user for informational purposes
	for name, wt := range actualMap {
		if _, exists := config.Worktrees[name]; !exists {
			orphanedMap[name] = wt.Branch
			// Don't set InSync = false - orphaned worktrees are intentional
		}
	}

	orphanedByBranch := make(map[string][]string)
	for name, branch := range orphanedMap {
		orphanedByBranch[branch] = append(orphanedByBranch[branch], name)
	}

	detectMoves(status, missingMap, orphanedMap, orphanedByBranch)
	detectSwaps(status, actualMap)
	detectShifts(status, actualMap, missingMap, orphanedMap, orphanedByBranch)
	detectAdoptions(status, actualMap, orphanedMap, orphanedByBranch)
	detectRedirects(status, actualMap, missingMap)

	for name := range missingMap {
		status.MissingWorktrees = append(status.MissingWorktrees, name)
	}
	status.OrphanedWorktrees = orphanedMap

	return status, nil
}

// performSync synchronizes actual worktrees with configured worktrees.
//
// Order is intentional: lossless passes first, then destructive ones.
// Branch changes run before Missings because a branch change can RELEASE
// a branch that a missing worktree needs to take. (See orderBranchChanges
// for the intra-BC ordering — chains like A releases X that B needs.)
//  1. Moves          — orphan renamed into missing slot (lossless)
//  2. Swaps          — two tracked worktrees exchange branches via temp (lossless)
//  3. Shifts         — BC worktree fills a missing slot, orphan fills the BC's
//     vacated slot (two moves, fully lossless; runs before Adoptions so the
//     no-trash rotation wins over the lossy adoption for the same BC)
//  4. Adoptions      — orphan adopted to satisfy a branch change (orphan lossless,
//     old tracked worktree's dirty work trashed)
//  5. Redirects      — tracked BC worktree renamed into a missing slot whose
//     branch it already holds (lossless; on decline, falls through to step 6+7)
//  6. Branch changes — destructive remove-and-recreate, ordered so releasers run
//     before takers
//  7. Missing        — fresh worktrees created from config (now safe to take
//     branches released by step 5 or 6)
func performSync(
	svc *Service,
	status *SyncStatus,
	dryRun bool,
	confirmFunc func(message string) bool,
) error {
	worktreesDir, err := svc.GetWorktreesPath()
	if err != nil {
		return err
	}

	if err := performWorktreeMoves(svc, status.WorktreeMoves, dryRun, confirmFunc); err != nil {
		return err
	}

	if err := performWorktreeSwaps(svc, status.WorktreeSwaps, worktreesDir, dryRun, confirmFunc); err != nil {
		return err
	}

	if err := performWorktreeShifts(svc, status.WorktreeShifts, worktreesDir, dryRun, confirmFunc); err != nil {
		return err
	}

	if err := performWorktreeAdoptions(svc, status.WorktreeAdoptions, worktreesDir, dryRun, confirmFunc); err != nil {
		return err
	}

	if err := performWorktreeRedirects(svc, status, worktreesDir, dryRun, confirmFunc); err != nil {
		return err
	}

	if err := handleBranchChanges(svc, status.BranchChanges, worktreesDir, dryRun, confirmFunc); err != nil {
		return err
	}

	if err := createMissingWorktrees(svc, status.MissingWorktrees, worktreesDir, dryRun); err != nil {
		return err
	}

	return nil
}

// performWorktreeMoves handles moving/renaming worktrees.
func performWorktreeMoves(svc *Service, moves []WorktreeMove, dryRun bool, confirmFunc func(string) bool) error {
	for _, move := range moves {
		message := fmt.Sprintf("Move worktree '%s' to '%s' (branch: %s)?", move.OldName, move.NewName, move.Branch)

		if !dryRun && confirmFunc != nil && !confirmFunc(message) {
			PrintMessage("Skipped moving worktree '%s'\n", move.OldName)
			PrintInfo(fmt.Sprintf("The ad-hoc worktree '%s' will remain, and '%s' will not be created", move.OldName, move.NewName))
			continue
		}

		if dryRun {
			fmt.Printf("[DRY RUN] Would move worktree '%s' to '%s' (branch: %s)\n", move.OldName, move.NewName, move.Branch)
			continue
		}

		err := svc.Git.MoveWorktree(move.OldName, move.NewName, dryRun)
		if err != nil {
			return fmt.Errorf("failed to move worktree '%s' to '%s': %w", move.OldName, move.NewName, err)
		}

		PrintSuccess(fmt.Sprintf("Moved worktree '%s' → '%s' (branch: %s)", move.OldName, move.NewName, move.Branch))
	}
	return nil
}

// createMissingWorktrees creates worktrees that are defined in config but don't exist on disk.
func createMissingWorktrees(svc *Service, missing []string, worktreesDir string, dryRun bool) error {
	config := svc.GetConfig()

	// A branch can be checked out in at most one worktree. If a desired branch is
	// already held by another worktree (e.g. the user declined the redirect/shift/
	// branch-change that would have freed it), creating here would fail with a
	// confusing "branch already used by worktree" git error. Detect that up front
	// and skip with a clear message instead.
	branchHolder, err := checkedOutBranches(svc)
	if err != nil {
		return err
	}

	for _, name := range missing {
		configEntry := config.Worktrees[name]

		if dryRun {
			fmt.Printf("[DRY RUN] Would create worktree '%s' for branch '%s'\n", name, configEntry.Branch)
			continue
		}

		if holder, taken := branchHolder[configEntry.Branch]; taken && holder != name {
			PrintWarning(fmt.Sprintf(
				"Skipped creating '%s': branch '%s' is already checked out in worktree '%s' "+
					"(an earlier branch change/redirect was likely declined). "+
					"Free that branch and re-run sync.",
				name, configEntry.Branch, holder))
			continue
		}

		// Try to adopt an existing branch first (createBranch=false, empty base).
		// This lets git's DWIM check out a local branch, or create a local branch
		// tracking a remote branch of the same name, so a slot pointing at a
		// remote-only release branch lands on the real remote tip. BranchExists
		// cannot answer this: it only resolves refs/heads/, so a remote-only
		// branch reads as missing and would be cut fresh from default_branch.
		// Only when no such branch exists anywhere do we branch off the default.
		if _, err := svc.Git.AddWorktree(worktreesDir, name, configEntry.Branch, false, "", dryRun); err != nil {
			if _, err := svc.Git.AddWorktree(worktreesDir, name, configEntry.Branch, true, config.DefaultBranch, dryRun); err != nil {
				return fmt.Errorf("failed to create worktree '%s': %w", name, err)
			}
		}
		branchHolder[configEntry.Branch] = name

		PrintSuccess(fmt.Sprintf("Created worktree '%s' for branch '%s'", name, configEntry.Branch))

		if err := svc.runPostCreateTasks(name, configEntry.Branch); err != nil {
			return err
		}
	}
	return nil
}

// checkedOutBranches maps each branch currently checked out in a worktree to the
// name of the worktree holding it. Used to avoid attempting to create a worktree
// on a branch git already considers occupied.
func checkedOutBranches(svc *Service) (map[string]string, error) {
	worktrees, err := svc.Git.ListWorktrees(false)
	if err != nil {
		return nil, fmt.Errorf("failed to list worktrees: %w", err)
	}
	holder := make(map[string]string, len(worktrees))
	for _, wt := range worktrees {
		if wt.IsBare || wt.Branch == "" {
			continue
		}
		holder[wt.Branch] = wt.Name
	}
	return holder, nil
}

// handleBranchChanges handles worktrees that need to be recreated with a different branch.
func handleBranchChanges(svc *Service, changes map[string]BranchChange, worktreesDir string, dryRun bool, confirmFunc func(string) bool) error {
	config := svc.GetConfig()

	order, err := orderBranchChanges(changes)
	if err != nil {
		return err
	}

	for _, name := range order {
		change := changes[name]
		message := fmt.Sprintf("Worktree '%s' is on branch '%s' but config specifies '%s'. Remove and recreate?",
			name, change.CurrentBranch, change.DesiredBranch)

		if !dryRun && confirmFunc != nil && !confirmFunc(message) {
			PrintMessage("Skipped updating worktree '%s'\n", name)
			continue
		}

		if dryRun {
			fmt.Printf("[DRY RUN] Would remove worktree '%s' (branch '%s') and recreate with branch '%s'\n",
				name, change.CurrentBranch, change.DesiredBranch)
			continue
		}

		configEntry := config.Worktrees[name]

		branchExists, err := svc.Git.BranchExists(configEntry.Branch)
		if err != nil {
			return fmt.Errorf("failed to check if branch '%s' exists: %w", configEntry.Branch, err)
		}

		if _, err := svc.Git.RemoveWorktree(name, true, dryRun); err != nil {
			return fmt.Errorf("failed to remove worktree '%s': %w", name, err)
		}

		createBranch := !branchExists
		baseBranch := ""
		if createBranch {
			baseBranch = config.DefaultBranch
		}
		if _, err := svc.Git.AddWorktree(worktreesDir, name, configEntry.Branch, createBranch, baseBranch, dryRun); err != nil {
			return fmt.Errorf("failed to recreate worktree '%s': %w", name, err)
		}

		PrintSuccess(fmt.Sprintf("Updated worktree '%s' to branch '%s'", name, configEntry.Branch))

		if err := svc.runPostCreateTasks(name, configEntry.Branch); err != nil {
			return err
		}
	}
	return nil
}

func showSyncStatus(svc *Service, status *SyncStatus) error {
	PrintInfo("[DRY RUN] Showing what would be changed")

	config := svc.GetConfig()

	printSyncSection(len(status.WorktreeMoves), "Worktree renames/moves (will prompt for confirmation):", func() {
		for _, move := range status.WorktreeMoves {
			fmt.Printf("  → %s → %s (branch: %s)\n", move.OldName, move.NewName, move.Branch)
		}
	})
	printSyncSection(len(status.WorktreeSwaps), "Worktree swaps (will prompt for confirmation):", func() {
		for _, swap := range status.WorktreeSwaps {
			fmt.Printf("  ↔ %s (%s) ↔ %s (%s) — dirty files preserved in both\n",
				swap.NameA, swap.BranchA, swap.NameB, swap.BranchB)
		}
	})
	printSyncSection(len(status.WorktreeShifts), "Lossless rotations (two moves, nothing trashed; will prompt for confirmation):", func() {
		for _, s := range status.WorktreeShifts {
			fmt.Printf("  ⮌ %s (on %s) → %s; orphan %s (on %s) → %s\n",
				s.FromName, s.HeldBranch, s.ToName, s.OrphanName, s.DesiredBranch, s.FromName)
		}
	})
	printSyncSection(len(status.WorktreeAdoptions), "Orphan adoptions (will prompt for confirmation):", func() {
		for _, adopt := range status.WorktreeAdoptions {
			fmt.Printf("  ⇐ %s ← orphan %s (branch: %s → %s); '%s' work goes to Trash\n",
				adopt.Name, adopt.OrphanName, adopt.CurrentBranch, adopt.DesiredBranch, adopt.Name)
		}
	})
	printSyncSection(len(status.WorktreeRedirects), "Worktree redirects (lossless rename; will prompt for confirmation):", func() {
		for _, r := range status.WorktreeRedirects {
			fmt.Printf("  → %s (on %s) renames to %s; fresh %s created on %s\n",
				r.FromName, r.HeldBranch, r.ToName, r.FromName, r.FreshBranch)
		}
	})
	printSyncSection(len(status.MissingWorktrees), "Missing worktrees (will be created):", func() {
		for _, name := range status.MissingWorktrees {
			fmt.Printf("  + %s (branch: %s)\n", name, config.Worktrees[name].Branch)
		}
	})
	printSyncSection(len(status.BranchChanges), "Branch changes needed (will remove and recreate):", func() {
		for name, change := range status.BranchChanges {
			fmt.Printf("  ~ %s: %s → %s\n", name, change.CurrentBranch, change.DesiredBranch)
		}
	})
	printSyncSection(len(status.OrphanedWorktrees), "Ad-hoc worktrees (not tracked in config):", func() {
		for name, branch := range status.OrphanedWorktrees {
			fmt.Printf("  • %s (branch: %s)\n", name, branch)
		}
	})

	if status.InSync {
		PrintSuccess("All tracked worktrees are in sync with config")
	}
	return nil
}

func printSyncSection(count int, header string, body func()) {
	if count == 0 {
		return
	}
	PrintInfo(header)
	body()
	fmt.Println()
}
