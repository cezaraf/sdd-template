package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/cezaraf/sdd-template/internal/runner"
)

type focusPane int

const (
	focusLogs focusPane = iota
	focusQueue
)

type taskState struct {
	ID          string
	Title       string
	Type        string
	Complexity  string
	Status      string // pending | in_progress | running | completed | dry-run | failed | blocked
	Attempt     int
	MaxAttempts int
	StartedAt   time.Time
	Duration    time.Duration
	LogPath     string
	Lines       []string
	ErrMsg      string
}

type runnerEventMsg runner.Event
type tickMsg time.Time

type Model struct {
	feature     string
	agentLabel  string
	dryRun      bool
	loop        *runner.Loop
	cancel      context.CancelFunc
	events      <-chan runner.Event
	startedAt   time.Time
	finishedAt  time.Time
	done        bool
	paused      bool
	confirmQuit bool
	runErr      error
	summary     runner.Event

	tasks       []*taskState
	taskIdx     map[string]int
	activeTask  string
	selectedIdx int
	queueOffset int
	focus       focusPane
	follow      bool
	logsDirty   bool
	width       int
	height      int
	ready       bool

	spinner  spinner.Model
	viewport viewport.Model
}

func NewModel(feature, agentLabel string, dryRun bool, loop *runner.Loop, cancel context.CancelFunc, events <-chan runner.Event) Model {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("86"))

	return Model{
		feature:    feature,
		agentLabel: agentLabel,
		dryRun:     dryRun,
		loop:       loop,
		cancel:     cancel,
		events:     events,
		startedAt:  time.Now(),
		taskIdx:    map[string]int{},
		focus:      focusLogs,
		follow:     true,
		spinner:    sp,
	}
}

func waitEvent(ch <-chan runner.Event) tea.Cmd {
	return func() tea.Msg {
		ev, ok := <-ch
		if !ok {
			return nil
		}
		return runnerEventMsg(ev)
	}
}

func tickEvery() tea.Cmd {
	return tea.Tick(150*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, tickEvery(), waitEvent(m.events))
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizeViewport()
		m.adjustQueueOffset()
		m.refreshViewportContent()

	case tea.KeyMsg:
		key := msg.String()
		if m.confirmQuit {
			switch key {
			case "q", "ctrl+c":
				if !m.done && m.cancel != nil {
					m.cancel()
				}
				return m, tea.Quit
			default:
				m.confirmQuit = false
				return m, nil
			}
		}

		switch key {
		case "ctrl+c":
			if !m.done && m.cancel != nil {
				m.cancel()
			}
			return m, tea.Quit
		case "q":
			if m.done {
				return m, tea.Quit
			}
			m.confirmQuit = true
			return m, nil
		case "enter":
			if m.done {
				return m, tea.Quit
			}
		case "p":
			if !m.done && m.loop != nil {
				m.loop.RequestPause()
			}
		case "f":
			m.follow = !m.follow
			if m.follow {
				m.selectActiveTask()
				m.refreshViewportContent()
				m.viewport.GotoBottom()
			}
		case "tab":
			if m.focus == focusLogs {
				m.focus = focusQueue
			} else {
				m.focus = focusLogs
			}
		case "up", "k":
			if m.focus == focusQueue {
				if m.selectedIdx > 0 {
					m.selectedIdx--
					m.adjustQueueOffset()
					m.follow = false
					m.refreshViewportContent()
				}
			} else {
				m.follow = false
				m.viewport.ScrollUp(1)
			}
		case "down", "j":
			if m.focus == focusQueue {
				if m.selectedIdx < len(m.tasks)-1 {
					m.selectedIdx++
					m.adjustQueueOffset()
					m.follow = false
					m.refreshViewportContent()
				}
			} else {
				m.viewport.ScrollDown(1)
			}
		case "pgup":
			m.follow = false
			m.viewport.HalfPageUp()
		case "pgdown":
			m.viewport.HalfPageDown()
		case "G":
			m.viewport.GotoBottom()
		}

	case tickMsg:
		if m.logsDirty {
			m.logsDirty = false
			m.refreshViewportContent()
			if m.follow {
				m.viewport.GotoBottom()
			}
		}
		if !m.done {
			cmds = append(cmds, tickEvery())
		}

	case spinner.TickMsg:
		if !m.done {
			var spCmd tea.Cmd
			m.spinner, spCmd = m.spinner.Update(msg)
			cmds = append(cmds, spCmd)
		}

	case runnerEventMsg:
		ev := runner.Event(msg)
		m.applyRunnerEvent(ev)
		if ev.Kind != runner.EventRunFinished {
			cmds = append(cmds, waitEvent(m.events))
		}
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) applyRunnerEvent(ev runner.Event) {
	switch ev.Kind {
	case runner.EventQueueReady:
		m.tasks = make([]*taskState, 0, len(ev.Tasks))
		m.taskIdx = make(map[string]int, len(ev.Tasks))
		for i, t := range ev.Tasks {
			st := t.Status
			if st == "" {
				st = "pending"
			}
			m.tasks = append(m.tasks, &taskState{
				ID:         t.ID,
				Title:      t.Title,
				Type:       t.Type,
				Complexity: t.Complexity,
				Status:     st,
			})
			m.taskIdx[t.ID] = i
		}
		if len(m.tasks) > 0 {
			m.selectedIdx = 0
			m.queueOffset = 0
		}
		m.refreshViewportContent()

	case runner.EventTaskStarted:
		ts := m.ensureTask(ev.TaskID, ev.TaskTitle)
		ts.Status = "running"
		ts.Attempt = ev.Attempt
		ts.MaxAttempts = ev.MaxAttempts
		ts.StartedAt = ev.Timestamp
		ts.LogPath = ev.LogPath
		ts.ErrMsg = ""
		if ev.Attempt > 1 {
			ts.Lines = append(ts.Lines, fmt.Sprintf("--- tentativa %d/%d ---", ev.Attempt, ev.MaxAttempts))
		}
		if ev.CommandPreview != "" {
			ts.Lines = append(ts.Lines, "$ "+ev.CommandPreview)
		}
		m.activeTask = ev.TaskID
		if m.follow {
			m.selectActiveTask()
		}
		m.refreshViewportContent()
		if m.follow {
			m.viewport.GotoBottom()
		}

	case runner.EventTaskDryRun:
		ts := m.ensureTask(ev.TaskID, ev.TaskTitle)
		ts.Status = "dry-run"
		if ev.Line != "" {
			ts.Lines = append(ts.Lines, ev.Line)
		}
		m.activeTask = ev.TaskID
		if m.follow {
			m.selectActiveTask()
		}
		m.refreshViewportContent()

	case runner.EventTaskOutput:
		ts := m.ensureTask(ev.TaskID, "")
		ts.Lines = append(ts.Lines, ev.Line)
		if len(ts.Lines) > 4000 {
			ts.Lines = ts.Lines[len(ts.Lines)-4000:]
		}
		if m.selectedTaskID() == ev.TaskID {
			// Coalesce viewport rebuilds onto tickMsg to avoid O(N^2) rendering pressure.
			m.logsDirty = true
		}

	case runner.EventTaskCompleted:
		ts := m.ensureTask(ev.TaskID, ev.TaskTitle)
		ts.Status = "completed"
		ts.Duration = ev.Duration
		ts.Lines = append(ts.Lines, fmt.Sprintf("✓ %s concluída em %s", ev.TaskID, formatDuration(ev.Duration)))
		if m.selectedTaskID() == ev.TaskID {
			m.logsDirty = false
			m.refreshViewportContent()
			if m.follow {
				m.viewport.GotoBottom()
			}
		}

	case runner.EventTaskFailed:
		ts := m.ensureTask(ev.TaskID, ev.TaskTitle)
		ts.Duration = ev.Duration
		if ev.Err != nil {
			ts.ErrMsg = ev.Err.Error()
		}
		if ev.WillRetry {
			ts.Status = "running"
			ts.Lines = append(ts.Lines, fmt.Sprintf("⚠ tentativa %d falhou (%s) — tentando novamente...", ev.Attempt, ts.ErrMsg))
		} else {
			ts.Status = "failed"
			ts.Lines = append(ts.Lines, fmt.Sprintf("✗ %s falhou: %s", ev.TaskID, ts.ErrMsg))
		}
		if m.selectedTaskID() == ev.TaskID {
			m.logsDirty = false
			m.refreshViewportContent()
			if m.follow {
				m.viewport.GotoBottom()
			}
		}

	case runner.EventPaused:
		m.paused = true

	case runner.EventRunFinished:
		m.done = true
		m.confirmQuit = false
		m.finishedAt = time.Now()
		m.runErr = ev.Err
		m.summary = ev
		m.logsDirty = false
		m.refreshViewportContent()
	}
}

func (m *Model) ensureTask(id, title string) *taskState {
	if idx, ok := m.taskIdx[id]; ok {
		return m.tasks[idx]
	}
	ts := &taskState{ID: id, Title: title, Status: "pending"}
	m.taskIdx[id] = len(m.tasks)
	m.tasks = append(m.tasks, ts)
	return ts
}

func (m *Model) selectActiveTask() {
	if m.activeTask == "" {
		return
	}
	if idx, ok := m.taskIdx[m.activeTask]; ok {
		m.selectedIdx = idx
		m.adjustQueueOffset()
	}
}

func (m *Model) selectedTaskID() string {
	if m.selectedIdx >= 0 && m.selectedIdx < len(m.tasks) {
		return m.tasks[m.selectedIdx].ID
	}
	return ""
}

func (m Model) isCompact() bool {
	return m.width > 0 && m.width < 64
}

func (m Model) layoutDims() (leftW, rightW, bodyH int) {
	w := m.width
	if w <= 0 {
		w = 80
	}
	h := m.height
	if h <= 0 {
		h = 24
	}
	bodyH = max(5, h-5)
	if m.isCompact() {
		return max(20, w), max(20, w), bodyH
	}
	leftW = max(26, min(42, w/3))
	rightW = max(24, w-leftW-1)
	return leftW, rightW, bodyH
}

func (m Model) visibleQueueItems() int {
	_, _, bodyH := m.layoutDims()
	// 2 lines header + 2 lines border/padding; each item takes 2 lines.
	return max(1, (bodyH-4)/2)
}

func (m *Model) adjustQueueOffset() {
	visible := m.visibleQueueItems()
	if m.selectedIdx < m.queueOffset {
		m.queueOffset = m.selectedIdx
	}
	if m.selectedIdx >= m.queueOffset+visible {
		m.queueOffset = m.selectedIdx - visible + 1
	}
	if m.queueOffset < 0 {
		m.queueOffset = 0
	}
}

func (m *Model) resizeViewport() {
	_, rightW, bodyH := m.layoutDims()
	vpW := max(16, rightW-4)
	vpH := max(3, bodyH-4)
	if !m.ready {
		m.viewport = viewport.New(vpW, vpH)
		m.ready = true
	} else {
		m.viewport.Width = vpW
		m.viewport.Height = vpH
	}
}

func (m *Model) refreshViewportContent() {
	if !m.ready {
		return
	}
	if m.selectedIdx < 0 || m.selectedIdx >= len(m.tasks) {
		if m.runErr != nil {
			m.viewport.SetContent("Erro: " + m.runErr.Error())
		} else {
			m.viewport.SetContent("Aguardando fila de tasks...")
		}
		return
	}
	ts := m.tasks[m.selectedIdx]
	if len(ts.Lines) == 0 {
		m.viewport.SetContent(fmt.Sprintf("Sem saída registrada ainda para %s (%s).", ts.ID, ts.Status))
		return
	}
	m.viewport.SetContent(strings.Join(ts.Lines, "\n"))
}

func (m Model) SummaryErr() error {
	return m.runErr
}

func (m Model) Done() bool {
	return m.done
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	mins := int(d / time.Minute)
	secs := int((d % time.Minute) / time.Second)
	if mins >= 60 {
		hrs := mins / 60
		mins = mins % 60
		return fmt.Sprintf("%02d:%02d:%02d", hrs, mins, secs)
	}
	return fmt.Sprintf("%02d:%02d", mins, secs)
}
