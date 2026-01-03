package section

import (
	tuicontext "gbm/internal/tui/context"

	tea "github.com/charmbracelet/bubbletea"
)

// Identifier is an interface for types that can be identified.
// Used to identify sections by ID and type.
type Identifier interface {
	GetId() int
	GetType() string
}

// Component is the Bubble Tea component interface.
// Standard interface for interactive terminal components.
type Component interface {
	Update(msg tea.Msg) tea.Cmd
	View() string
}

// Table is an interface for section types that support table navigation.
// Enables row selection and cursor movement.
type Table interface {
	NumRows() int
	CurrRow() int
	NextRow()
	PrevRow()
	SelectRow(index int)
	CurrRowData() interface{}
}

// Searchable is an interface for section types that support search/filtering.
// Enables user to filter rows by search text.
type Searchable interface {
	SetIsSearching(bool)
	GetFilters() string
	SetFilters(string)
}

// ContextAware is an interface for types that need program context updates.
// Called when terminal resizes or global context changes.
type ContextAware interface {
	UpdateProgramContext(ctx *tuicontext.ProgramContext)
}

// Section is the interface that all section types must implement.
// This provides a contract for sections that display content (worktrees, branches, etc.)
// and allows the root model to treat different section types polymorphically.
//
// Design Pattern: Based on gh-dash's Section interface, which enables:
// - Multiple section types with common behavior (table, search, navigation)
// - Polymorphic handling in the root model (no need for type switches)
// - Easy addition of new section types without modifying core TUI code
//
// A Section combines identification, component behavior, table navigation,
// search/filtering, and context awareness.
//
// Example implementations:
//   - WorktreesSection: displays list of git worktrees
//   - BranchesSection: displays list of git branches
//   - TagsSection: displays list of git tags
//   - RemotesSection: displays list of git remotes
type Section interface {
	Identifier
	Component
	Table
	Searchable
	ContextAware
}
