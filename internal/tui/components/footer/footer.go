package footer

import (
	"fmt"
	"sync"

	tuicontext "gbm/internal/tui/context"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/lipgloss"
)

var (
	errorStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("9")). // Red
		Bold(true)

	taskStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("14")). // Cyan
		Faint(true)

	helpStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("8")). // Dark gray
		Faint(true)

	spinnerStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("14")) // Cyan
)

// Model represents the footer component
type Model struct {
	ctx *tuicontext.ProgramContext

	// Task management
	taskSpinner spinner.Model
	tasks       map[string]tuicontext.Task
	tasksMutex  sync.RWMutex

	width int
}

// New creates a new footer model
func New(ctx *tuicontext.ProgramContext) Model {
	return Model{
		ctx:         ctx,
		taskSpinner: spinner.New(),
		tasks:       make(map[string]tuicontext.Task),
		width:       80,
	}
}

// SetWidth sets the footer width
func (m *Model) SetWidth(width int) {
	m.width = width
}

// AddTask adds an active task to the footer
func (m *Model) AddTask(task tuicontext.Task) {
	m.tasksMutex.Lock()
	defer m.tasksMutex.Unlock()
	m.tasks[task.Id] = task
}

// RemoveTask removes a task from the footer
func (m *Model) RemoveTask(taskId string) {
	m.tasksMutex.Lock()
	defer m.tasksMutex.Unlock()
	delete(m.tasks, taskId)
}

// HasActiveTasks returns whether there are any active tasks
func (m *Model) HasActiveTasks() bool {
	m.tasksMutex.RLock()
	defer m.tasksMutex.RUnlock()
	return len(m.tasks) > 0
}

// View renders the footer
func (m Model) View() string {
	// Show error message with highest priority
	if m.ctx.Error != nil {
		return errorStyle.Render(fmt.Sprintf("❌ Error: %s", m.ctx.Error.Error()))
	}

	// Show active task spinner
	m.tasksMutex.RLock()
	taskCount := len(m.tasks)
	var taskText string
	if taskCount > 0 {
		// Get first task
		for _, task := range m.tasks {
			taskText = task.StartText
			break
		}
	}
	m.tasksMutex.RUnlock()

	if taskCount > 0 && taskText != "" {
		spinner := m.taskSpinner.View()
		taskMsg := fmt.Sprintf("%s %s", spinner, taskText)
		if taskCount > 1 {
			taskMsg = fmt.Sprintf("%s (%d tasks running)", taskMsg, taskCount)
		}
		return taskStyle.Render(taskMsg)
	}

	// Show help text when idle
	return helpStyle.Render("? help  |  / search  |  q quit")
}

// UpdateSpinner updates the spinner state (called on spinner.TickMsg)
func (m *Model) UpdateSpinner() {
	m.taskSpinner.Tick()
}
