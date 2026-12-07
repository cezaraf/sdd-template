package tui

import (
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/cezaraf/sdd-template/internal/increment"
	"github.com/cezaraf/sdd-template/internal/runner"
)

func TestTUIModelProcessesLifecycleEventsAndUTF8Truncation(t *testing.T) {
	ch := make(chan runner.Event, 8)
	m := NewModel("demo-feat", "codex/high", false, nil, nil, ch)

	updated, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	m = updated.(Model)

	updated, _ = m.Update(runnerEventMsg(runner.Event{
		Kind: runner.EventQueueReady,
		Tasks: []increment.Task{
			{ID: "task_01", Title: "Task 1.0: Validação de autorização e autenticação completa", Type: "backend", Status: "pending"},
			{ID: "task_02", Title: "Task 2.0: Exibição de notificações", Type: "frontend", Status: "pending"},
		},
	}))
	m = updated.(Model)

	updated, _ = m.Update(runnerEventMsg(runner.Event{
		Kind:        runner.EventTaskStarted,
		TaskID:      "task_01",
		TaskTitle:   "Task 1.0: Validação de autorização e autenticação completa",
		Attempt:     1,
		MaxAttempts: 2,
		Timestamp:   time.Now(),
	}))
	m = updated.(Model)

	updated, _ = m.Update(runnerEventMsg(runner.Event{
		Kind:   runner.EventTaskOutput,
		TaskID: "task_01",
		Line:   "building endpoints...",
	}))
	m = updated.(Model)

	// Flush throttled viewport via tickMsg
	updated, _ = m.Update(tickMsg(time.Now()))
	m = updated.(Model)

	updated, _ = m.Update(runnerEventMsg(runner.Event{
		Kind:     runner.EventTaskCompleted,
		TaskID:   "task_01",
		Duration: 3 * time.Second,
	}))
	m = updated.(Model)

	view := m.View()
	if !utf8.ValidString(view) {
		t.Fatal("rendered view contains invalid UTF-8 bytes")
	}
	if !strings.Contains(view, "demo-feat") || !strings.Contains(view, "task_01") || !strings.Contains(view, "building endpoints...") {
		t.Fatalf("unexpected rendered view:\n%s", view)
	}

	// Single 'q' while running triggers confirmation instead of instant quit
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	m = updated.(Model)
	if !m.confirmQuit || cmd != nil {
		t.Fatalf("expected confirmQuit=true without immediate quit, got confirm=%v cmd=%v", m.confirmQuit, cmd)
	}

	// Escape cancels confirmation
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)
	if m.confirmQuit {
		t.Fatal("expected Esc to clear confirmQuit")
	}

	updated, _ = m.Update(runnerEventMsg(runner.Event{
		Kind:      runner.EventRunFinished,
		Completed: 1,
		Err:       errors.New("boom"),
	}))
	m = updated.(Model)
	if !m.Done() || m.SummaryErr() == nil {
		t.Fatalf("expected done with error, got done=%v err=%v", m.Done(), m.SummaryErr())
	}
}
