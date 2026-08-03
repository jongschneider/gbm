package service

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"gopkg.in/yaml.v3"
)

// EventWorktreeCreated fires after a new worktree has been created, from both
// the CLI and the interactive wizard.
const EventWorktreeCreated = "worktree.created"

// HookCommand is a hook command declared in config as either a shell string
// (run through the platform shell) or a list of argv strings (executed
// directly, without a shell).
type HookCommand struct {
	Shell string
	Argv  []string
}

// UnmarshalYAML lets a hook `run` be written as a scalar string or a sequence
// of argv strings.
func (c *HookCommand) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		c.Shell = value.Value
		return nil
	case yaml.SequenceNode:
		var argv []string
		if err := value.Decode(&argv); err != nil {
			return err
		}
		c.Argv = argv
		return nil
	default:
		return errors.New("hook 'run' must be a string or a list of strings")
	}
}

func (c *HookCommand) isEmpty() bool {
	return c.Shell == "" && len(c.Argv) == 0
}

func (c *HookCommand) display() string {
	if len(c.Argv) > 0 {
		return strings.Join(c.Argv, " ")
	}
	return c.Shell
}

// HookAction is one step in an event's hook pipeline. Exactly one of Run or
// CopyFiles must be set.
type HookAction struct {
	CopyFiles       *FileCopyConfig `yaml:"copy_files,omitempty"`
	Name            string          `yaml:"name,omitempty"`
	Run             HookCommand     `yaml:"run,omitempty"`
	ContinueOnError bool            `yaml:"continue_on_error,omitempty"`
}

func (a HookAction) label(index int) string {
	if a.Name != "" {
		return a.Name
	}
	if !a.Run.isEmpty() {
		return a.Run.display()
	}
	return fmt.Sprintf("action %d", index+1)
}

// HookContext carries the per-invocation facts a hook needs: which event fired
// and where the affected worktree lives.
type HookContext struct {
	Event  string
	Name   string
	Path   string
	Branch string
	Root   string
}

func (h HookContext) env() []string {
	return []string{
		"GBM_EVENT=" + h.Event,
		"GBM_WORKTREE_NAME=" + h.Name,
		"GBM_WORKTREE_PATH=" + h.Path,
		"GBM_WORKTREE_BRANCH=" + h.Branch,
		"GBM_REPO_ROOT=" + h.Root,
	}
}

// runPostCreateTasks runs the built-in and user-declared reactions to a newly
// created worktree. JIRA markdown generation stays a core, non-fatal step; the
// hook pipeline (including file copying) is fail-stop unless a hook opts out.
func (s *Service) runPostCreateTasks(worktreeName, branch string) error {
	if !ShouldUseDryRun() {
		if err := s.CreateJiraMarkdownFile(worktreeName); err != nil {
			PrintWarning(fmt.Sprintf("failed to create JIRA markdown: %v", err))
		}
	}
	return s.RunHooks(s.buildHookContext(EventWorktreeCreated, worktreeName, branch))
}

// runPostCreateTasksBestEffort runs the same reactions but reports a failure as
// a warning instead of returning it. Sync's rotations use this: they have
// already moved worktrees on disk, so a failing hook must not abort the run and
// leave the layout half finished.
func (s *Service) runPostCreateTasksBestEffort(worktreeName, branch string) {
	if err := s.runPostCreateTasks(worktreeName, branch); err != nil {
		PrintWarning(fmt.Sprintf("post-create tasks failed for worktree '%s': %v", worktreeName, err))
	}
}

// RunHooks runs every action registered for the given event in declared order.
// A failing action stops the pipeline unless it sets continue_on_error.
func (s *Service) RunHooks(hctx HookContext) error {
	actions := hookActionsForEvent(s.GetConfig(), hctx.Event)
	if len(actions) == 0 {
		return nil
	}

	dryRun := ShouldUseDryRun()
	for i, action := range actions {
		if err := s.runHookAction(hctx, action, dryRun); err != nil {
			label := action.label(i)
			if action.ContinueOnError {
				PrintWarning(fmt.Sprintf("hook '%s' failed (continuing): %v", label, err))
				continue
			}
			return fmt.Errorf("hook '%s' failed: %w", label, err)
		}
	}
	return nil
}

// hookActionsForEvent returns the actions for an event: the legacy compat
// actions (derived from top-level config blocks) followed by the declared hooks.
func hookActionsForEvent(cfg *Config, event string) []HookAction {
	return append(legacyActionsForEvent(cfg, event), cfg.Hooks[event]...)
}

// legacyActionsForEvent synthesizes implicit hook actions from top-level config
// blocks that predate the hooks system. Currently only worktree.created has a
// legacy equivalent: the file_copy block, which is injected as the first action
// so existing configs keep working without change.
func legacyActionsForEvent(cfg *Config, event string) []HookAction {
	if event == EventWorktreeCreated && fileCopyConfigured(cfg.FileCopy) {
		fc := cfg.FileCopy
		return []HookAction{{Name: "file_copy", CopyFiles: &fc}}
	}
	return nil
}

func fileCopyConfigured(fc FileCopyConfig) bool {
	return len(fc.Rules) > 0 || fc.Auto.Enabled
}

func (s *Service) runHookAction(hctx HookContext, action HookAction, dryRun bool) error {
	hasRun := !action.Run.isEmpty()
	hasCopy := action.CopyFiles != nil

	switch {
	case hasRun && hasCopy:
		return errors.New("hook action must not set both 'run' and 'copy_files'")
	case hasCopy:
		if dryRun {
			PrintMessage("would copy files into worktree '%s'\n", hctx.Name)
			return nil
		}
		return s.copyFilesWithConfig(hctx.Name, *action.CopyFiles)
	case hasRun:
		return runHookCommand(hctx, action.Run, dryRun)
	default:
		return errors.New("hook action must set either 'run' or 'copy_files'")
	}
}

func runHookCommand(hctx HookContext, command HookCommand, dryRun bool) error {
	if dryRun {
		PrintMessage("would run: %s\n", command.display())
		return nil
	}

	cmd := hookExecCommand(command)
	cmd.Dir = hctx.Path
	cmd.Env = append(os.Environ(), hctx.env()...)
	// Hook output is a message, not data: keep gbm's stdout clean so shell
	// integration still captures only the worktree path.
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr

	PrintMessage("running: %s\n", command.display())
	return cmd.Run()
}

func hookExecCommand(command HookCommand) *exec.Cmd {
	if len(command.Argv) > 0 {
		return exec.Command(command.Argv[0], command.Argv[1:]...)
	}
	if runtime.GOOS == "windows" {
		return exec.Command("cmd", "/c", command.Shell)
	}
	return exec.Command("sh", "-c", command.Shell)
}

// buildHookContext constructs the per-invocation facts a hook needs. The
// caller supplies the branch because it is always known at the point of
// worktree creation, avoiding a redundant git worktree-list scan.
func (s *Service) buildHookContext(event, name, branch string) HookContext {
	return HookContext{
		Event:  event,
		Name:   name,
		Path:   filepath.Join(s.RepoRoot, s.WorktreeDir, name),
		Branch: branch,
		Root:   s.RepoRoot,
	}
}
