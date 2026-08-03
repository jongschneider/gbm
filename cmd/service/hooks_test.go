package service

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestHookCommandUnmarshalYAML(t *testing.T) {
	testCases := []struct {
		assert    func(t *testing.T, c HookCommand)
		assertErr func(t *testing.T, err error)
		name      string
		yaml      string
	}{
		{
			name: "scalar string is a shell command",
			yaml: `run: "git add ."`,
			assert: func(t *testing.T, c HookCommand) {
				t.Helper()
				assert.Equal(t, "git add .", c.Shell)
				assert.Empty(t, c.Argv)
			},
			assertErr: func(t *testing.T, err error) {
				t.Helper()
				assert.NoError(t, err)
			},
		},
		{
			name: "sequence is an argv command",
			yaml: `run: ["git", "add", "."]`,
			assert: func(t *testing.T, c HookCommand) {
				t.Helper()
				assert.Equal(t, []string{"git", "add", "."}, c.Argv)
				assert.Empty(t, c.Shell)
			},
			assertErr: func(t *testing.T, err error) {
				t.Helper()
				assert.NoError(t, err)
			},
		},
		{
			name: "mapping is rejected",
			yaml: "run:\n  cmd: nope",
			assert: func(t *testing.T, c HookCommand) {
				t.Helper()
				assert.True(t, c.isEmpty())
			},
			assertErr: func(t *testing.T, err error) {
				t.Helper()
				assert.Error(t, err)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var wrapper struct {
				Run HookCommand `yaml:"run"`
			}
			err := yaml.Unmarshal([]byte(tc.yaml), &wrapper)
			tc.assertErr(t, err)
			tc.assert(t, wrapper.Run)
		})
	}
}

func TestConfigUnmarshalHooks(t *testing.T) {
	const raw = `
default_branch: main
worktrees_dir: worktrees
hooks:
  worktree.created:
    - name: stage flake
      run: "git add ."
    - run: ["direnv", "allow"]
    - copy_files:
        auto:
          enabled: true
          source_worktree: "{default}"
    - run: "make generate"
      continue_on_error: true
`
	var cfg Config
	require.NoError(t, yaml.Unmarshal([]byte(raw), &cfg))

	actions := cfg.Hooks[EventWorktreeCreated]
	require.Len(t, actions, 4)

	assert.Equal(t, "stage flake", actions[0].Name)
	assert.Equal(t, "git add .", actions[0].Run.Shell)

	assert.Equal(t, []string{"direnv", "allow"}, actions[1].Run.Argv)

	require.NotNil(t, actions[2].CopyFiles)
	assert.True(t, actions[2].CopyFiles.Auto.Enabled)

	assert.False(t, actions[3].Run.isEmpty())
	assert.True(t, actions[3].ContinueOnError)
}

func TestHookActionsForEvent(t *testing.T) {
	userHook := HookAction{Run: HookCommand{Shell: "echo hi"}}

	testCases := []struct {
		cfg    *Config
		assert func(t *testing.T, actions []HookAction)
		name   string
		event  string
	}{
		{
			name: "legacy file_copy is prepended for worktree.created",
			cfg: &Config{
				FileCopy: FileCopyConfig{Auto: AutoFileCopyConfig{Enabled: true}},
				Hooks:    map[string][]HookAction{EventWorktreeCreated: {userHook}},
			},
			event: EventWorktreeCreated,
			assert: func(t *testing.T, actions []HookAction) {
				t.Helper()
				require.Len(t, actions, 2)
				require.NotNil(t, actions[0].CopyFiles, "file_copy runs first")
				assert.Equal(t, "echo hi", actions[1].Run.Shell)
			},
		},
		{
			name: "no file_copy prepend when unconfigured",
			cfg: &Config{
				Hooks: map[string][]HookAction{EventWorktreeCreated: {userHook}},
			},
			event: EventWorktreeCreated,
			assert: func(t *testing.T, actions []HookAction) {
				t.Helper()
				require.Len(t, actions, 1)
				assert.Nil(t, actions[0].CopyFiles)
			},
		},
		{
			name: "file_copy is not prepended for other events",
			cfg: &Config{
				FileCopy: FileCopyConfig{Auto: AutoFileCopyConfig{Enabled: true}},
				Hooks:    map[string][]HookAction{"worktree.removed": {userHook}},
			},
			event: "worktree.removed",
			assert: func(t *testing.T, actions []HookAction) {
				t.Helper()
				require.Len(t, actions, 1)
				assert.Nil(t, actions[0].CopyFiles)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.assert(t, hookActionsForEvent(tc.cfg, tc.event))
		})
	}
}

func TestRunHookActionValidation(t *testing.T) {
	svc := &Service{}
	hctx := HookContext{Event: EventWorktreeCreated, Name: "wt"}

	testCases := []struct {
		assertErr func(t *testing.T, err error)
		name      string
		action    HookAction
	}{
		{
			name:   "both run and copy_files is rejected",
			action: HookAction{Run: HookCommand{Shell: "echo hi"}, CopyFiles: &FileCopyConfig{}},
			assertErr: func(t *testing.T, err error) {
				t.Helper()
				assert.ErrorContains(t, err, "must not set both")
			},
		},
		{
			name:   "neither run nor copy_files is rejected",
			action: HookAction{},
			assertErr: func(t *testing.T, err error) {
				t.Helper()
				assert.ErrorContains(t, err, "must set either")
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// dryRun=true so a valid action would be a no-op; these are all invalid.
			tc.assertErr(t, svc.runHookAction(hctx, tc.action, true))
		})
	}
}

func TestRunHooks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("hook execution test uses a POSIX shell")
	}

	newSvc := func(t *testing.T, actions []HookAction) (*Service, string) {
		t.Helper()
		root := t.TempDir()
		wtPath := filepath.Join(root, "worktrees", "feature")
		require.NoError(t, os.MkdirAll(wtPath, 0o755))
		svc := &Service{
			RepoRoot:    root,
			WorktreeDir: "worktrees",
			config: &Config{
				DefaultBranch: "main",
				WorktreesDir:  "worktrees",
				Hooks:         map[string][]HookAction{EventWorktreeCreated: actions},
			},
		}
		return svc, wtPath
	}

	t.Run("runs commands in the worktree with event env", func(t *testing.T) {
		SetGlobalFlags(&CLIFlags{})
		svc, wtPath := newSvc(t, []HookAction{
			{Run: HookCommand{Shell: `printf '%s' "$GBM_EVENT" > event.txt`}},
		})

		require.NoError(t, svc.RunHooks(svc.buildHookContext(EventWorktreeCreated, "feature", "")))

		got, err := os.ReadFile(filepath.Join(wtPath, "event.txt"))
		require.NoError(t, err)
		assert.Equal(t, EventWorktreeCreated, string(got))
	})

	t.Run("stops on first failure", func(t *testing.T) {
		SetGlobalFlags(&CLIFlags{})
		svc, wtPath := newSvc(t, []HookAction{
			{Run: HookCommand{Shell: "exit 3"}},
			{Run: HookCommand{Shell: "touch after.txt"}},
		})

		err := svc.RunHooks(svc.buildHookContext(EventWorktreeCreated, "feature", ""))
		require.Error(t, err)
		assert.NoFileExists(t, filepath.Join(wtPath, "after.txt"))
	})

	t.Run("continue_on_error keeps going", func(t *testing.T) {
		SetGlobalFlags(&CLIFlags{})
		svc, wtPath := newSvc(t, []HookAction{
			{Run: HookCommand{Shell: "exit 3"}, ContinueOnError: true},
			{Run: HookCommand{Shell: "touch after.txt"}},
		})

		require.NoError(t, svc.RunHooks(svc.buildHookContext(EventWorktreeCreated, "feature", "")))
		assert.FileExists(t, filepath.Join(wtPath, "after.txt"))
	})

	t.Run("dry run does not execute", func(t *testing.T) {
		SetGlobalFlags(&CLIFlags{DryRun: true})
		defer SetGlobalFlags(&CLIFlags{})
		svc, wtPath := newSvc(t, []HookAction{
			{Run: HookCommand{Shell: "touch should-not-exist.txt"}},
		})

		require.NoError(t, svc.RunHooks(svc.buildHookContext(EventWorktreeCreated, "feature", "")))
		assert.NoFileExists(t, filepath.Join(wtPath, "should-not-exist.txt"))
	})

	t.Run("branch is propagated to GBM_WORKTREE_BRANCH", func(t *testing.T) {
		SetGlobalFlags(&CLIFlags{})
		svc, wtPath := newSvc(t, []HookAction{
			{Run: HookCommand{Shell: `printf '%s' "$GBM_WORKTREE_BRANCH" > branch.txt`}},
		})

		require.NoError(t, svc.RunHooks(svc.buildHookContext(EventWorktreeCreated, "feature", "feat/my-branch")))

		got, err := os.ReadFile(filepath.Join(wtPath, "branch.txt"))
		require.NoError(t, err)
		assert.Equal(t, "feat/my-branch", string(got))
	})
}
