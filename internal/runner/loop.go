package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/cezaraf/sdd-template/internal/config"
	"github.com/cezaraf/sdd-template/internal/increment"
)

type EventKind string

const (
	EventQueueReady    EventKind = "queue_ready"
	EventTaskStarted   EventKind = "task_started"
	EventTaskOutput    EventKind = "task_output"
	EventTaskCompleted EventKind = "task_completed"
	EventTaskDryRun    EventKind = "task_dry_run"
	EventTaskFailed    EventKind = "task_failed"
	EventPaused        EventKind = "paused"
	EventRunFinished   EventKind = "run_finished"
)

type Event struct {
	Kind           EventKind
	Timestamp      time.Time
	Tasks          []increment.Task
	TaskID         string
	TaskTitle      string
	Attempt        int
	MaxAttempts    int
	LogPath        string
	CommandPreview string
	Line           string
	Duration       time.Duration
	WillRetry      bool
	Completed      int
	Failed         int
	Skipped        int
	Paused         bool
	Err            error
}

type RunOptions struct {
	WorkspaceRoot string
	Feature       string
	Config        config.Config
	Agent         AgentSpec
	MaxRetries    int
	Timeout       time.Duration
	RetryBackoff  time.Duration
	OnlyTask      string
	DryRun        bool
	SkipAuditGate bool
}

type Loop struct {
	opts           RunOptions
	pauseRequested atomic.Bool
	emitMu         sync.Mutex
}

func NewLoop(opts RunOptions) *Loop {
	if opts.Timeout <= 0 {
		opts.Timeout = 30 * time.Minute
	}
	if opts.MaxRetries < 0 {
		opts.MaxRetries = 0
	}
	return &Loop{opts: opts}
}

// RequestPause asks the loop to stop cleanly after the current task finishes.
func (l *Loop) RequestPause() {
	l.pauseRequested.Store(true)
}

func (l *Loop) PauseRequested() bool {
	return l.pauseRequested.Load()
}

type RunSummary struct {
	Completed int
	Failed    int
	Skipped   int
	Paused    bool
	Canceled  bool
	Duration  time.Duration
	Err       error
}

// Run executes the Ralph Loop synchronously. Calls to emit are serialized safely.
func (l *Loop) Run(ctx context.Context, emit func(Event)) RunSummary {
	start := time.Now()
	send := func(ev Event) {
		if emit == nil {
			return
		}
		if ev.Timestamp.IsZero() {
			ev.Timestamp = time.Now()
		}
		l.emitMu.Lock()
		emit(ev)
		l.emitMu.Unlock()
	}

	incDir := increment.IncrementDir(l.opts.WorkspaceRoot, l.opts.Feature)

	// 1. Pre-flight validation (with concrete issues in the error message).
	rep, err := increment.Validate(l.opts.WorkspaceRoot, l.opts.Feature, l.opts.Config, increment.ValidateOptions{})
	if err != nil {
		return l.finish(send, start, 0, 0, 0, false, false, err)
	}
	if !rep.OK {
		return l.finish(send, start, 0, 0, 0, false, false, formatValidationErr(rep))
	}

	// 2. Check incremento.yaml lifecycle status.
	incYAMLPath := filepath.Join(incDir, "incremento.yaml")
	meta, err := increment.ParseIncrementoYAML(incYAMLPath)
	if err != nil {
		return l.finish(send, start, 0, 0, 0, false, false, err)
	}
	if meta.Status != "especificado" && meta.Status != "em_execucao" {
		if !(l.opts.SkipAuditGate && meta.Status == "proposto") {
			return l.finish(send, start, 0, 0, 0, false, false,
				fmt.Errorf("incremento %q tem status %q (exige \"especificado\" ou \"em_execucao\")", l.opts.Feature, meta.Status))
		}
	}

	// 3. Audit gate (unless explicitly skipped).
	if !l.opts.SkipAuditGate {
		auditPath := filepath.Join(incDir, "auditoria-especificacao.md")
		st, err := increment.ParseStatusField(auditPath)
		if err != nil {
			return l.finish(send, start, 0, 0, 0, false, false,
				errors.New("auditoria-especificacao.md ausente (execute a etapa 04 antes do sdd run)"))
		}
		if st != "PRONTO" {
			return l.finish(send, start, 0, 0, 0, false, false,
				fmt.Errorf("auditoria-especificacao.md tem Status: %q (exige linha única '- Status: PRONTO' em maiúsculas)", st))
		}
	}

	// 4. Load tasks & topological ordering.
	tasks, err := increment.LoadTasks(incDir)
	if err != nil {
		return l.finish(send, start, 0, 0, 0, false, false, err)
	}
	ordered, err := increment.TopologicalOrder(tasks)
	if err != nil {
		return l.finish(send, start, 0, 0, 0, false, false, err)
	}

	// Attach external prompt dirs (e.g. ~/.sdd/prompts) to agent spec if missing.
	agentSpec := l.opts.Agent
	if len(agentSpec.ExtraDirs) == 0 {
		agentSpec.ExtraDirs = ExternalPromptDirs(l.opts.WorkspaceRoot)
	}
	if _, err := BuildCommand(agentSpec, l.opts.WorkspaceRoot, "preflight"); err != nil {
		return l.finish(send, start, 0, 0, 0, false, false, err)
	}

	if l.opts.OnlyTask != "" {
		statusByID := make(map[string]string, len(ordered))
		for _, t := range ordered {
			statusByID[t.ID] = t.Status
		}
		found := false
		for _, t := range ordered {
			if t.ID == l.opts.OnlyTask {
				found = true
				if t.Status == "completed" {
					return l.finish(send, start, 0, 0, 0, false, false,
						fmt.Errorf("task %s já está com status \"completed\"", t.ID))
				}
				if t.Status == "blocked" {
					return l.finish(send, start, 0, 0, 1, false, false,
						fmt.Errorf("task %s está com status \"blocked\"", t.ID))
				}
				var missingDeps []string
				for _, dep := range t.Dependencies {
					if statusByID[dep] != "completed" {
						missingDeps = append(missingDeps, dep)
					}
				}
				if len(missingDeps) > 0 {
					return l.finish(send, start, 0, 0, 1, false, false,
						fmt.Errorf("task %s (%s) tem dependências ainda não concluídas: %s",
							t.ID, t.Status, strings.Join(missingDeps, ", ")))
				}
				break
			}
		}
		if !found {
			return l.finish(send, start, 0, 0, 0, false, false,
				fmt.Errorf("task %q não encontrada em %s", l.opts.OnlyTask, l.opts.Feature))
		}
	}

	send(Event{Kind: EventQueueReady, Tasks: ordered})

	if l.opts.DryRun {
		for _, t := range ordered {
			if t.Status != "pending" && t.Status != "in_progress" {
				continue
			}
			if l.opts.OnlyTask != "" && t.ID != l.opts.OnlyTask {
				continue
			}
			prompt := BuildTaskPrompt(l.opts.WorkspaceRoot, l.opts.Feature, t, 1, "")
			cmdSpec, _ := BuildCommand(agentSpec, l.opts.WorkspaceRoot, prompt)
			send(Event{
				Kind:           EventTaskDryRun,
				TaskID:         t.ID,
				TaskTitle:      t.Title,
				CommandPreview: cmdSpec.Display(),
				Line:           fmt.Sprintf("[dry-run] executaria: %s", cmdSpec.Display()),
			})
		}
		return l.finish(send, start, 0, 0, 0, false, false, nil)
	}

	// Transition incremento.yaml status especificado -> em_execucao.
	if meta.Status == "especificado" {
		if err := increment.UpdateIncrementoStatus(incYAMLPath, "em_execucao"); err != nil {
			return l.finish(send, start, 0, 0, 0, false, false, fmt.Errorf("atualizar incremento.yaml: %w", err))
		}
	}

	// Store logs outside sdd/incrementos/ (in .sdd-logs/<feature>/<run-ts>/) with an internal
	// .gitignore so logs never leak into git even on global installs.
	runStamp := time.Now().Format("20060102-150405")
	logsBase := filepath.Join(l.opts.WorkspaceRoot, ".sdd-logs")
	logsDir := filepath.Join(logsBase, l.opts.Feature, runStamp)
	if err := os.MkdirAll(logsDir, 0o700); err != nil {
		return l.finish(send, start, 0, 0, 0, false, false, fmt.Errorf("criar diretório de logs: %w", err))
	}
	logsGitignore := filepath.Join(logsBase, ".gitignore")
	if _, err := os.Stat(logsGitignore); os.IsNotExist(err) {
		_ = os.WriteFile(logsGitignore, []byte("*\n"), 0o644)
	}

	var completed, failed int
	for {
		if ctx.Err() != nil {
			return l.finish(send, start, completed, failed, countUnfinished(incDir), false, true, ctx.Err())
		}
		if l.pauseRequested.Load() {
			send(Event{Kind: EventPaused})
			return l.finish(send, start, completed, failed, countUnfinished(incDir), true, false, nil)
		}

		currentTasks, err := increment.LoadTasks(incDir)
		if err != nil {
			return l.finish(send, start, completed, failed, 0, false, false, err)
		}
		currentOrdered, err := increment.TopologicalOrder(currentTasks)
		if err != nil {
			return l.finish(send, start, completed, failed, 0, false, false, err)
		}

		nextTask, ok := selectNextTask(currentOrdered, l.opts.OnlyTask)
		if !ok {
			if l.opts.OnlyTask != "" && completed == 0 {
				for _, t := range currentOrdered {
					if t.ID == l.opts.OnlyTask {
						return l.finish(send, start, completed, failed, 1, false, false,
							fmt.Errorf("task %s (%s) tem dependências ainda não concluídas: %s",
								t.ID, t.Status, strings.Join(t.Dependencies, ", ")))
					}
				}
			}
			// Only declare success when ALL tasks in scope are completed.
			if l.opts.OnlyTask == "" {
				var blockedIDs, remainingIDs []string
				for _, t := range currentOrdered {
					switch t.Status {
					case "completed":
					case "blocked":
						blockedIDs = append(blockedIDs, t.ID)
					default:
						remainingIDs = append(remainingIDs, t.ID)
					}
				}
				if len(blockedIDs) > 0 || len(remainingIDs) > 0 {
					return l.finish(send, start, completed, failed, len(blockedIDs)+len(remainingIDs), false, false,
						fmt.Errorf("execução incompleta — bloqueadas: [%s], pendentes sem dependências concluídas: [%s]",
							strings.Join(blockedIDs, ", "), strings.Join(remainingIDs, ", ")))
				}
			}
			return l.finish(send, start, completed, failed, 0, false, false, nil)
		}

		if err := l.executeTaskWithRetries(ctx, logsDir, agentSpec, *nextTask, send); err != nil {
			failed++
			canceled := errors.Is(err, context.Canceled) || ctx.Err() != nil
			return l.finish(send, start, completed, failed, countUnfinished(incDir), false, canceled, err)
		}
		completed++

		if l.opts.OnlyTask != "" {
			return l.finish(send, start, completed, failed, countUnfinished(incDir), false, false, nil)
		}
	}
}

func formatValidationErr(rep increment.Report) error {
	var b strings.Builder
	fmt.Fprintf(&b, "sdd validate falhou com %d problema(s):", len(rep.Issues))
	limit := min(5, len(rep.Issues))
	for i := 0; i < limit; i++ {
		iss := rep.Issues[i]
		fmt.Fprintf(&b, "\n  - %s [%s]: %s", iss.Path, iss.Field, iss.Message)
	}
	if len(rep.Issues) > limit {
		fmt.Fprintf(&b, "\n  ... e mais %d problema(s)", len(rep.Issues)-limit)
	}
	return errors.New(b.String())
}

func selectNextTask(ordered []increment.Task, onlyTask string) (*increment.Task, bool) {
	if onlyTask == "" {
		return increment.NextEligible(ordered)
	}
	statusByID := make(map[string]string, len(ordered))
	for _, t := range ordered {
		statusByID[t.ID] = t.Status
	}
	for i := range ordered {
		t := &ordered[i]
		if t.ID != onlyTask || (t.Status != "pending" && t.Status != "in_progress") {
			continue
		}
		for _, dep := range t.Dependencies {
			if statusByID[dep] != "completed" {
				return nil, false
			}
		}
		return t, true
	}
	return nil, false
}

func (l *Loop) executeTaskWithRetries(ctx context.Context, logsDir string, agentSpec AgentSpec, task increment.Task, send func(Event)) error {
	maxAttempts := l.opts.MaxRetries + 1
	var lastErr string

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		taskStart := time.Now()
		prompt := BuildTaskPrompt(l.opts.WorkspaceRoot, l.opts.Feature, task, attempt, lastErr)
		cmdSpec, err := BuildCommand(agentSpec, l.opts.WorkspaceRoot, prompt)
		if err != nil {
			return err
		}

		logPath := filepath.Join(logsDir, fmt.Sprintf("%s-attempt-%d.log", task.ID, attempt))
		send(Event{
			Kind:           EventTaskStarted,
			TaskID:         task.ID,
			TaskTitle:      task.Title,
			Attempt:        attempt,
			MaxAttempts:    maxAttempts,
			LogPath:        logPath,
			CommandPreview: cmdSpec.Display(),
		})

		runErr, tail := l.runSingleAttempt(ctx, cmdSpec, prompt, task.ID, logPath, send)
		if runErr == nil {
			updated, parseErr := increment.ParseTaskFile(task.Path)
			if parseErr != nil {
				runErr = fmt.Errorf("erro ao reler %s: %w", task.ID, parseErr)
			} else if updated.Status != "completed" {
				runErr = fmt.Errorf("agente terminou com exit 0 mas %s continua com status %q (esperado: completed)", task.ID, updated.Status)
			} else {
				rep, valErr := increment.Validate(l.opts.WorkspaceRoot, l.opts.Feature, l.opts.Config, increment.ValidateOptions{})
				if valErr != nil {
					runErr = fmt.Errorf("erro no sdd validate pós-task: %w", valErr)
				} else if !rep.OK {
					runErr = formatValidationErr(rep)
				}
			}
		}

		if runErr == nil {
			send(Event{
				Kind:      EventTaskCompleted,
				TaskID:    task.ID,
				TaskTitle: task.Title,
				Attempt:   attempt,
				Duration:  time.Since(taskStart),
			})
			return nil
		}

		willRetry := attempt < maxAttempts && ctx.Err() == nil
		send(Event{
			Kind:      EventTaskFailed,
			TaskID:    task.ID,
			TaskTitle: task.Title,
			Attempt:   attempt,
			Duration:  time.Since(taskStart),
			WillRetry: willRetry,
			Err:       runErr,
		})

		if !willRetry {
			return fmt.Errorf("task %s falhou após %d tentativa(s): %w", task.ID, attempt, runErr)
		}

		lastErr = runErr.Error()
		if tail != "" {
			lastErr += "\n\nÚltimas linhas do log:\n" + tail
		}

		if l.opts.RetryBackoff > 0 {
			timer := time.NewTimer(l.opts.RetryBackoff)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
	}
	return errors.New("unreachable")
}

// lineWriter is a thread-safe io.Writer with no line-length limit that logs all bytes,
// emits lines to a callback, and retains a bounded UTF-8 tail for retry prompts.
type lineWriter struct {
	mu      sync.Mutex
	logFile io.Writer
	onLine  func(string)
	partial bytes.Buffer
	tail    []string
	tailLen int
}

const (
	maxTailLines      = 25
	maxTailLineBytes  = 500
	maxTailTotalBytes = 8 * 1024
	maxEmitLineBytes  = 16 * 1024
)

func (w *lineWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.logFile != nil {
		_, _ = w.logFile.Write(p)
	}

	remaining := p
	for len(remaining) > 0 {
		idx := bytes.IndexByte(remaining, '\n')
		if idx < 0 {
			// Cap in-memory partial buffer so an unbounded line without \n never OOMs.
			if w.partial.Len() < maxEmitLineBytes {
				take := min(len(remaining), maxEmitLineBytes-w.partial.Len())
				w.partial.Write(remaining[:take])
			}
			break
		}
		chunk := remaining[:idx]
		if w.partial.Len() < maxEmitLineBytes {
			take := min(len(chunk), maxEmitLineBytes-w.partial.Len())
			w.partial.Write(chunk[:take])
		}
		line := strings.TrimSuffix(w.partial.String(), "\r")
		w.partial.Reset()
		w.recordLineLocked(line)
		remaining = remaining[idx+1:]
	}
	return len(p), nil
}

func (w *lineWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.partial.Len() > 0 {
		line := strings.TrimSuffix(w.partial.String(), "\r")
		w.partial.Reset()
		w.recordLineLocked(line)
	}
}

func (w *lineWriter) recordLineLocked(line string) {
	if w.onLine != nil {
		w.onLine(line)
	}
	clipped := truncateUTF8(line, maxTailLineBytes)
	w.tail = append(w.tail, clipped)
	w.tailLen += len(clipped) + 1
	for len(w.tail) > maxTailLines || w.tailLen > maxTailTotalBytes {
		if len(w.tail) == 0 {
			break
		}
		w.tailLen -= len(w.tail[0]) + 1
		w.tail = w.tail[1:]
	}
}

func (w *lineWriter) Tail() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return strings.Join(w.tail, "\n")
}

func truncateUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	n := maxBytes
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "…"
}

func (l *Loop) runSingleAttempt(
	parentCtx context.Context,
	cmdSpec CommandSpec,
	prompt string,
	taskID string,
	logPath string,
	send func(Event),
) (error, string) {
	ctx, cancel := context.WithTimeout(parentCtx, l.opts.Timeout)
	defer cancel()

	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("criar log %s: %w", logPath, err), ""
	}
	defer logFile.Close()

	lw := &lineWriter{
		logFile: logFile,
		onLine: func(line string) {
			send(Event{Kind: EventTaskOutput, TaskID: taskID, Line: line})
		},
	}

	cmd := exec.CommandContext(ctx, cmdSpec.Bin, cmdSpec.Args...)
	cmd.Dir = l.opts.WorkspaceRoot
	cmd.Env = append(os.Environ(),
		"SDD_FEATURE="+l.opts.Feature,
		"SDD_TASK="+taskID,
		"SDD_WORKSPACE="+l.opts.WorkspaceRoot,
	)
	configureProcessGroup(cmd)
	cmd.Cancel = func() error {
		return terminateProcessGroup(cmd, 3*time.Second)
	}
	cmd.WaitDelay = 5 * time.Second
	cmd.Stdout = lw
	cmd.Stderr = lw

	if cmdSpec.UseStdin {
		cmd.Stdin = strings.NewReader(prompt)
	}

	waitErr := cmd.Run()
	lw.Flush()

	tail := lw.Tail()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("timeout de %s atingido", l.opts.Timeout), tail
	}
	if parentCtx.Err() != nil {
		return parentCtx.Err(), tail
	}
	if waitErr != nil {
		if errors.Is(waitErr, exec.ErrWaitDelay) && cmd.ProcessState != nil && cmd.ProcessState.Success() {
			msg := "aviso: processo filho encerrou com exit 0 mas descendente manteve stdout/stderr aberto; encerrando grupo de processos"
			_, _ = lw.Write([]byte(msg + "\n"))
			lw.Flush()
			_ = terminateProcessGroup(cmd, 2*time.Second)
			return nil, lw.Tail()
		}
		return fmt.Errorf("processo encerrou com erro: %w", waitErr), tail
	}
	return nil, tail
}

func (l *Loop) finish(send func(Event), start time.Time, completed, failed, skipped int, paused, canceled bool, err error) RunSummary {
	dur := time.Since(start)
	send(Event{
		Kind:      EventRunFinished,
		Completed: completed,
		Failed:    failed,
		Skipped:   skipped,
		Paused:    paused,
		Duration:  dur,
		Err:       err,
	})
	return RunSummary{
		Completed: completed,
		Failed:    failed,
		Skipped:   skipped,
		Paused:    paused,
		Canceled:  canceled,
		Duration:  dur,
		Err:       err,
	}
}

func countUnfinished(incDir string) int {
	tasks, err := increment.LoadTasks(incDir)
	if err != nil {
		return 0
	}
	n := 0
	for _, t := range tasks {
		if t.Status != "completed" {
			n++
		}
	}
	return n
}
