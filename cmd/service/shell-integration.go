package service

import (
	"os"

	"github.com/spf13/cobra"
)

func newShellIntegrationCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "shell-integration",
		Short: "Generate shell integration for directory changing",
		Long: `Generate shell integration code that allows 'gbm worktree switch' to change your shell's directory.

This outputs shell code that should be evaluated in your shell startup file.

Setup:
  # For Zsh (add to ~/.zshrc)
  eval "$(gbm shell-integration)"

  # For Bash (add to ~/.bashrc)
  eval "$(gbm shell-integration)"

After setup, 'gbm worktree switch <name>' will automatically cd to the worktree directory.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Output the shell wrapper function. Use a raw write rather than
			// fmt.Print so the %s in the script body isn't treated as a
			// formatting directive.
			_, err := os.Stdout.WriteString(shellIntegrationScript)
			return err
		},
	}

	return cmd
}

const shellIntegrationScript = `# gbm shell integration

gbm() {
    # Machine-readable output must never be captured - hand it straight to the caller
    local arg
    for arg in "$@"; do
        if [ "$arg" = "--json" ] || [ "$arg" = "-j" ]; then
            command gbm "$@"
            return $?
        fi
    done

    # All worktree commands that output a path to stdout
    # Handles: switch, sw, s, add, a, list, ls, l (and their worktree/wt forms)
    if [[ ("$1" = "worktree" || "$1" = "wt") && \
          ("$2" = "switch" || "$2" = "sw" || "$2" = "s" || \
           "$2" = "add" || "$2" = "a" || \
           "$2" = "list" || "$2" = "ls" || "$2" = "l") ]]; then

        # Capture stdout (path) while letting stderr through for messages
        local result
        result=$(command gbm "$@" 2>/dev/stderr)
        local exit_code=$?

        # If successful and result is a directory, cd to it. Otherwise pass the
        # output through to stdout unchanged -- e.g. '--json' output, which is not
        # a path, must still reach the caller (agents, pipes) instead of being
        # swallowed by this capture.
        if [ $exit_code -eq 0 ] && [ -n "$result" ] && [ -d "$result" ]; then
            cd "$result"
        elif [ -n "$result" ]; then
            printf '%s\n' "$result"
        fi

        return $exit_code

    # All other commands - pass through unchanged
    else
        command gbm "$@"
    fi
}
`
