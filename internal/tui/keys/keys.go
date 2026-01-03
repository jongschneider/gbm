// Package keys defines keybindings for the TUI components.
// Centralizing key definitions makes them easier to customize and document.
package keys

import "github.com/charmbracelet/bubbles/key"

// UniversalKeyMap contains keybindings that work everywhere in the TUI.
type UniversalKeyMap struct {
	Quit       key.Binding
	ForceQuit  key.Binding
	Help       key.Binding
	Search     key.Binding
	CancelSearch key.Binding
	Refresh    key.Binding
}

// DefaultUniversalKeyMap returns the default universal keybindings.
func DefaultUniversalKeyMap() UniversalKeyMap {
	return UniversalKeyMap{
		Quit: key.NewBinding(
			key.WithKeys("q", "esc"),
			key.WithHelp("q/esc", "quit"),
		),
		ForceQuit: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "force quit"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "help"),
		),
		Search: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "search"),
		),
		CancelSearch: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "cancel search"),
		),
		Refresh: key.NewBinding(
			key.WithKeys("R"),
			key.WithHelp("R", "refresh"),
		),
	}
}

// NavigationKeyMap contains keybindings for table navigation.
type NavigationKeyMap struct {
	Up       key.Binding
	Down     key.Binding
	PageUp   key.Binding
	PageDown key.Binding
	Home     key.Binding
	End      key.Binding
	Select   key.Binding
}

// DefaultNavigationKeyMap returns the default navigation keybindings.
func DefaultNavigationKeyMap() NavigationKeyMap {
	return NavigationKeyMap{
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "up"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "down"),
		),
		PageUp: key.NewBinding(
			key.WithKeys("pgup", "ctrl+u"),
			key.WithHelp("pgup", "page up"),
		),
		PageDown: key.NewBinding(
			key.WithKeys("pgdown", "ctrl+d"),
			key.WithHelp("pgdn", "page down"),
		),
		Home: key.NewBinding(
			key.WithKeys("home", "g"),
			key.WithHelp("home/g", "first"),
		),
		End: key.NewBinding(
			key.WithKeys("end", "G"),
			key.WithHelp("end/G", "last"),
		),
		Select: key.NewBinding(
			key.WithKeys("enter", " "),
			key.WithHelp("enter/space", "select"),
		),
	}
}

// WorktreeKeyMap contains keybindings specific to worktree operations.
type WorktreeKeyMap struct {
	Add      key.Binding
	Delete   key.Binding
	Pull     key.Binding
	Push     key.Binding
	Switch   key.Binding
	ConfirmYes key.Binding
	ConfirmNo  key.Binding
}

// DefaultWorktreeKeyMap returns the default worktree keybindings.
func DefaultWorktreeKeyMap() WorktreeKeyMap {
	return WorktreeKeyMap{
		Add: key.NewBinding(
			key.WithKeys("a"),
			key.WithHelp("a", "add worktree"),
		),
		Delete: key.NewBinding(
			key.WithKeys("d"),
			key.WithHelp("d", "delete"),
		),
		Pull: key.NewBinding(
			key.WithKeys("l"),
			key.WithHelp("l", "pull"),
		),
		Push: key.NewBinding(
			key.WithKeys("p"),
			key.WithHelp("p", "push"),
		),
		Switch: key.NewBinding(
			key.WithKeys("enter", " "),
			key.WithHelp("enter/space", "switch"),
		),
		ConfirmYes: key.NewBinding(
			key.WithKeys("y", "Y"),
			key.WithHelp("y", "yes"),
		),
		ConfirmNo: key.NewBinding(
			key.WithKeys("n", "N", "esc"),
			key.WithHelp("n/esc", "no"),
		),
	}
}

// Matches checks if the given key matches the binding.
func Matches(k key.Binding, keyStr string) bool {
	for _, matchKey := range k.Keys() {
		if keyStr == matchKey {
			return true
		}
	}
	return false
}
