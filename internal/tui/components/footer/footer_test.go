package footer

import (
	"errors"
	"fmt"
	"testing"
	"time"

	tuicontext "gbm/internal/tui/context"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	assert.NotNil(t, m.ctx)
	assert.NotNil(t, m.taskSpinner)
	assert.NotNil(t, m.tasks)
	assert.Equal(t, 80, m.width)
	assert.False(t, m.HasActiveTasks())
}

func TestSetWidth(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	m.SetWidth(120)
	assert.Equal(t, 120, m.width)

	m.SetWidth(60)
	assert.Equal(t, 60, m.width)
}

func TestAddTask(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	task := tuicontext.Task{
		Id:        "test-task-1",
		StartText: "Creating worktree",
		State:     tuicontext.TaskStart,
		StartTime: time.Now(),
	}

	m.AddTask(task)
	assert.True(t, m.HasActiveTasks())
}

func TestRemoveTask(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	task := tuicontext.Task{
		Id:        "test-task-1",
		StartText: "Creating worktree",
		State:     tuicontext.TaskStart,
		StartTime: time.Now(),
	}

	m.AddTask(task)
	assert.True(t, m.HasActiveTasks())

	m.RemoveTask(task.Id)
	assert.False(t, m.HasActiveTasks())
}

func TestHasActiveTasks_NoTasks(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	assert.False(t, m.HasActiveTasks())
}

func TestHasActiveTasks_WithTasks(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	m.AddTask(tuicontext.Task{
		Id:        "task-1",
		StartText: "Task 1",
		State:     tuicontext.TaskStart,
		StartTime: time.Now(),
	})

	assert.True(t, m.HasActiveTasks())
}

func TestView_WithError(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	testErr := errors.New("test error")
	ctx.Error = testErr

	view := m.View()
	assert.Contains(t, view, "❌ Error: test error")
}

func TestView_WithActiveTask(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	m.AddTask(tuicontext.Task{
		Id:        "test-task-1",
		StartText: "Creating worktree",
		State:     tuicontext.TaskStart,
		StartTime: time.Now(),
	})

	view := m.View()
	assert.Contains(t, view, "Creating worktree")
}

func TestView_WithMultipleTasks(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	m.AddTask(tuicontext.Task{
		Id:        "task-1",
		StartText: "Task 1",
		State:     tuicontext.TaskStart,
		StartTime: time.Now(),
	})
	m.AddTask(tuicontext.Task{
		Id:        "task-2",
		StartText: "Task 2",
		State:     tuicontext.TaskStart,
		StartTime: time.Now(),
	})

	view := m.View()
	assert.Contains(t, view, "2 tasks running")
}

func TestView_WithoutErrorOrTasks(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	view := m.View()
	assert.Contains(t, view, "help")
	assert.Contains(t, view, "search")
	assert.Contains(t, view, "quit")
}

func TestView_ErrorTakesPriority(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	// Add a task and an error
	m.AddTask(tuicontext.Task{
		Id:        "test-task",
		StartText: "Creating worktree",
		State:     tuicontext.TaskStart,
		StartTime: time.Now(),
	})

	testErr := errors.New("critical error")
	ctx.Error = testErr

	view := m.View()
	// Should show error, not task
	assert.Contains(t, view, "❌ Error: critical error")
	assert.NotContains(t, view, "Creating worktree")
}

func TestUpdateSpinner(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	// Should not panic
	m.UpdateSpinner()
	m.UpdateSpinner()
}

func TestMultipleTasks_AddRemove(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	// Add 3 tasks
	for i := 1; i <= 3; i++ {
		m.AddTask(tuicontext.Task{
			Id:        fmt.Sprintf("task-%d", i),
			StartText: fmt.Sprintf("Task %d", i),
			State:     tuicontext.TaskStart,
			StartTime: time.Now(),
		})
	}

	assert.True(t, m.HasActiveTasks())

	// Remove middle task
	m.RemoveTask("task-2")
	assert.True(t, m.HasActiveTasks())

	// Remove all tasks
	m.RemoveTask("task-1")
	m.RemoveTask("task-3")
	assert.False(t, m.HasActiveTasks())
}

func TestView_ClearErrorShowsHelp(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	// Set error
	ctx.Error = errors.New("test error")
	view := m.View()
	assert.Contains(t, view, "Error")

	// Clear error
	ctx.Error = nil
	view = m.View()
	assert.Contains(t, view, "help")
}

func TestAddTask_WithLongText(t *testing.T) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	longText := "Creating a very long worktree name with a complex branch name that is quite verbose"
	m.AddTask(tuicontext.Task{
		Id:        "long-task",
		StartText: longText,
		State:     tuicontext.TaskStart,
		StartTime: time.Now(),
	})

	view := m.View()
	assert.Contains(t, view, longText)
}

func BenchmarkView_Idle(b *testing.B) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	for i := 0; i < b.N; i++ {
		_ = m.View()
	}
}

func BenchmarkView_WithTask(b *testing.B) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	m.AddTask(tuicontext.Task{
		Id:        "task-1",
		StartText: "Creating worktree",
		State:     tuicontext.TaskStart,
		StartTime: time.Now(),
	})

	for i := 0; i < b.N; i++ {
		_ = m.View()
	}
}

func BenchmarkAddTask(b *testing.B) {
	ctx := tuicontext.NewProgramContext(nil, nil, nil, "/test/repo", "/test/repo/worktrees")
	m := New(ctx)

	for i := 0; i < b.N; i++ {
		m.AddTask(tuicontext.Task{
			Id:        fmt.Sprintf("task-%d", i),
			StartText: "Task",
			State:     tuicontext.TaskStart,
			StartTime: time.Now(),
		})
	}
}
