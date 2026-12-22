package runner

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	acp "github.com/coder/acp-go-sdk"
)

const (
	acpCancelGrace    = 2 * time.Second // session/cancel -> kill
	acpCloseGrace     = 2 * time.Second // session/close + stdin EOF -> kill
	acpAuthRequired   = -32000
	maxToolOutputSize = 4 * 1024

	maxDenialResumes    = 5
	maxInflightMessages = 512 // must stay below the SDK's queue of 1024
)

type acpRun struct {
	Agent         AgentSpec
	Command       CommandSpec
	WorkspaceRoot string
	Prompt        string
	ClientVersion string
	Env           []string
}

// runACPSession starts the agent as an ACP server on stdio and drives one
// fresh session: initialize, session/new, session config, one prompt, close.
// out receives the rendered session; diag receives stderr and tool output,
// which only go to the log file. denied lists the permission requests rejected.
func runACPSession(ctx context.Context, run acpRun, out *lineWriter, diag io.Writer) (denied []string, err error) {
	root, err := filepath.Abs(run.WorkspaceRoot)
	if err != nil {
		return nil, fmt.Errorf("resolver workspace: %w", err)
	}

	cmd := exec.Command(run.Command.Bin, run.Command.Args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), run.Env...)
	configureProcessGroup(cmd)
	cmd.WaitDelay = 2 * time.Second

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("abrir stdin do agente: %w", err)
	}
	stdoutR, stdoutW := io.Pipe()
	stderr := &lineWriter{logFile: diag}
	cmd.Stdout = stdoutW
	cmd.Stderr = stderr

	if err := cmd.Start(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, fmt.Errorf("servidor ACP não encontrado (%s): %w", run.Command.Display(), err)
		}
		return nil, fmt.Errorf("iniciar servidor ACP (%s): %w", run.Command.Display(), err)
	}

	var waitErr error
	exited := make(chan struct{})
	go func() {
		waitErr = cmd.Wait()
		_ = stdoutW.Close()
		close(exited)
	}()

	client := &acpClient{
		policy: newPermissionPolicy(run.Agent, root),
		out:    out,
		diag:   diag,
		titles: map[acp.ToolCallId]string{},
	}
	flow := newFlowReader(stdoutR)
	conn := acp.NewConnection(func(_ context.Context, method string, params json.RawMessage) (any, *acp.RequestError) {
		defer flow.release()
		return client.handle(method, params)
	}, stdin, flow)
	// The SDK logs raw messages on protocol errors; they do not belong in the TUI.
	conn.SetLogger(slog.New(slog.NewTextHandler(diag, &slog.HandlerOptions{Level: slog.LevelWarn})))

	runErr := driveSession(ctx, conn, client, run, root)

	// EOF on stdin asks the server to leave; the process group is reaped anyway.
	_ = stdin.Close()
	died := false
	if ctx.Err() == nil {
		select {
		case <-exited:
			died = runErr != nil
		case <-time.After(acpCloseGrace):
		}
	}
	_ = terminateProcessGroup(cmd, acpCloseGrace)
	_ = stdoutR.Close()
	<-exited
	stderr.Flush()

	denied = client.finish()
	if runErr == nil {
		return denied, nil
	}
	if died && waitErr != nil {
		runErr = fmt.Errorf("%w (servidor ACP encerrou: %v)", runErr, waitErr)
	}
	if tail := stderr.Tail(); tail != "" && ctx.Err() == nil {
		runErr = fmt.Errorf("%w\nstderr do agente:\n%s", runErr, tail)
	}
	return denied, runErr
}

func driveSession(ctx context.Context, conn *acp.Connection, client *acpClient, run acpRun, root string) error {
	version := run.ClientVersion
	if version == "" {
		version = "dev"
	}
	// No fs/terminal capabilities: agents use their own tools and sandbox.
	initResp, err := acp.SendRequest[acp.InitializeResponse](conn, ctx, acp.AgentMethodInitialize, acp.InitializeRequest{
		ProtocolVersion: acp.ProtocolVersionNumber,
		ClientInfo:      &acp.Implementation{Name: "sdd", Version: version},
	})
	if err != nil {
		return fmt.Errorf("ACP initialize: %w", err)
	}
	if initResp.ProtocolVersion != acp.ProtocolVersionNumber {
		return fmt.Errorf("agente negociou ACP v%d, mas o sdd suporta v%d", initResp.ProtocolVersion, acp.ProtocolVersionNumber)
	}
	caps := initResp.AgentCapabilities.SessionCapabilities

	newReq := acp.NewSessionRequest{Cwd: root, McpServers: []acp.McpServer{}}
	if caps.AdditionalDirectories != nil {
		for _, dir := range run.Agent.ExtraDirs {
			if strings.TrimSpace(dir) != "" {
				newReq.AdditionalDirectories = append(newReq.AdditionalDirectories, resolvePath(dir, root))
			}
		}
	}
	if err := setSessionMeta(&newReq, run.Agent); err != nil {
		return err
	}
	session, err := acp.SendRequest[acp.NewSessionResponse](conn, ctx, acp.AgentMethodSessionNew, newReq)
	if err != nil {
		var reqErr *acp.RequestError
		if errors.As(err, &reqErr) && reqErr.Code == acpAuthRequired {
			return fmt.Errorf("agente %s sem autenticação (%s): %w", run.Agent.Name, authHint(run.Agent.Name), err)
		}
		return fmt.Errorf("ACP session/new: %w", err)
	}
	if err := configureSession(ctx, conn, client, run.Agent, session); err != nil {
		return err
	}

	// The prompt outlives ctx briefly: on timeout or abort the agent first gets
	// session/cancel, which also stops work held by a background server.
	promptCtx, stopPrompt := context.WithCancel(context.WithoutCancel(ctx))
	defer stopPrompt()
	prompt := run.Prompt
	var stop acp.StopReason
	for resumes := 0; ; resumes++ {
		before := client.denials()
		stop, err = sendPrompt(ctx, promptCtx, conn, client, session.SessionId, prompt)
		if err != nil {
			return err
		}
		// In some agents (Codex) a rejection interrupts the turn. The policy only
		// refused one call, so the task goes on in the same session.
		if stop != acp.StopReasonCancelled || client.denials() == before || resumes == maxDenialResumes {
			break
		}
		client.note("[sdd] turno interrompido pela recusa; retomando a sessão")
		prompt = resumePrompt
	}

	if caps.Close != nil {
		closeCtx, cancel := context.WithTimeout(ctx, acpCloseGrace)
		_, _ = acp.SendRequest[acp.CloseSessionResponse](conn, closeCtx, acp.AgentMethodSessionClose, acp.CloseSessionRequest{SessionId: session.SessionId})
		cancel()
	}
	if stop != acp.StopReasonEndTurn {
		return fmt.Errorf("agente parou antes de concluir (stopReason: %s)", stop)
	}
	return nil
}

// sendPrompt runs one turn. When ctx ends it cancels the turn and gives the
// agent a moment to stop by itself.
func sendPrompt(ctx, promptCtx context.Context, conn *acp.Connection, client *acpClient, id acp.SessionId, prompt string) (acp.StopReason, error) {
	type result struct {
		resp acp.PromptResponse
		err  error
	}
	done := make(chan result, 1)
	go func() {
		resp, err := acp.SendRequest[acp.PromptResponse](conn, promptCtx, acp.AgentMethodSessionPrompt, acp.PromptRequest{
			SessionId: id,
			Prompt:    []acp.ContentBlock{acp.TextBlock(prompt)},
		})
		done <- result{resp, err}
	}()

	select {
	case res := <-done:
		if res.err != nil {
			return "", fmt.Errorf("ACP session/prompt: %w", res.err)
		}
		return res.resp.StopReason, nil
	case <-ctx.Done():
		client.cancel()
		_ = conn.SendNotification(promptCtx, acp.AgentMethodSessionCancel, acp.CancelNotification{SessionId: id})
		select {
		case <-done:
		case <-time.After(acpCancelGrace):
		}
		return "", ctx.Err()
	}
}

// setSessionMeta sends the adapter-specific options that ACP does not cover:
// sessions kept out of the user's history and Claude's native allowed_tools.
func setSessionMeta(req *acp.NewSessionRequest, agent AgentSpec) error {
	switch NormalizeAgent(agent.Name) {
	case "claude":
		options := map[string]any{"persistSession": false}
		if normalizePermissionMode(agent.PermissionMode) != permBypass && len(agent.AllowedTools) > 0 {
			options["allowedTools"] = agent.AllowedTools
		}
		return req.Meta.Set("claudeCode", map[string]any{"options": options})
	case "codex":
		return req.Meta.Set("codex", map[string]any{"ephemeral": true})
	}
	return nil
}

func configureSession(ctx context.Context, conn *acp.Connection, client *acpClient, agent AgentSpec, session acp.NewSessionResponse) error {
	options := session.ConfigOptions
	set := func(opt *acp.SessionConfigOptionSelect, value string) error {
		if string(opt.CurrentValue) == value {
			return nil
		}
		resp, err := acp.SendRequest[acp.SetSessionConfigOptionResponse](conn, ctx, acp.AgentMethodSessionSetConfigOption, acp.SetSessionConfigOptionRequest{
			ValueId: &acp.SetSessionConfigOptionValueId{
				SessionId: session.SessionId,
				ConfigId:  opt.Id,
				Value:     acp.SessionConfigValueId(value),
			},
		})
		if err != nil {
			return fmt.Errorf("ACP session/set_config_option %s=%s: %w", opt.Id, value, err)
		}
		// Options depend on each other (e.g. effort levels per model).
		options = resp.ConfigOptions
		return nil
	}

	if agent.Model != "" {
		opt := findSelect(options, acp.SessionConfigOptionCategoryModel)
		if opt == nil {
			return fmt.Errorf("agente %s não permite escolher modelo via ACP; remova model/--model", agent.Name)
		}
		value, ok := matchValue(opt, agent.Model)
		if !ok {
			return fmt.Errorf("modelo %q não disponível em %s; opções: %s", agent.Model, agent.Name, strings.Join(selectValues(opt), ", "))
		}
		if err := set(opt, value); err != nil {
			return err
		}
	}

	if agent.Effort != "" {
		opt := findSelect(options, acp.SessionConfigOptionCategoryThoughtLevel)
		if opt == nil {
			client.note("[sdd] aviso: agente/modelo sem seletor de esforço; effort ignorado")
		} else if value, ok := matchValue(opt, agent.Effort); !ok {
			client.note(fmt.Sprintf("[sdd] aviso: effort %q não suportado (opções: %s); mantido %q",
				agent.Effort, strings.Join(selectValues(opt), ", "), opt.CurrentValue))
		} else if err := set(opt, value); err != nil {
			return err
		}
	}

	wanted := sessionModes(agent.Name, agent.PermissionMode)
	if len(wanted) == 0 { // custom agent: only an exact match makes sense
		wanted = []string{agent.PermissionMode}
	}
	if opt := findSelect(options, acp.SessionConfigOptionCategoryMode); opt != nil {
		for _, mode := range wanted {
			if value, ok := matchValue(opt, mode); ok {
				return set(opt, value)
			}
		}
		return modeUnavailable(client, agent, wanted, selectValues(opt))
	}
	if session.Modes != nil {
		var available []string
		for _, mode := range session.Modes.AvailableModes {
			available = append(available, string(mode.Id))
		}
		for _, mode := range wanted {
			if !slices.Contains(available, mode) {
				continue
			}
			if _, err := acp.SendRequest[acp.SetSessionModeResponse](conn, ctx, acp.AgentMethodSessionSetMode, acp.SetSessionModeRequest{SessionId: session.SessionId, ModeId: acp.SessionModeId(mode)}); err != nil {
				return fmt.Errorf("ACP session/set_mode %s: %w", mode, err)
			}
			return nil
		}
		return modeUnavailable(client, agent, wanted, available)
	}
	return nil
}

// modeUnavailable fails for known agents: running in whatever mode the user's
// agent defaults to could be more permissive than permission_mode.
func modeUnavailable(client *acpClient, agent AgentSpec, wanted, available []string) error {
	msg := fmt.Sprintf("modo %s não disponível em %s (opções: %s)",
		strings.Join(wanted, "/"), agent.Name, strings.Join(available, ", "))
	if NormalizeAgent(agent.Name) != "custom" {
		return errors.New(msg)
	}
	client.note("[sdd] aviso: " + msg + "; mantido o padrão do agente")
	return nil
}

func findSelect(options []acp.SessionConfigOption, category acp.SessionConfigOptionCategory) *acp.SessionConfigOptionSelect {
	for _, opt := range options {
		if opt.Select != nil && opt.Select.Category != nil && *opt.Select.Category == category {
			return opt.Select
		}
	}
	return nil
}

func selectValues(opt *acp.SessionConfigOptionSelect) []string {
	var values []string
	if opt.Options.Ungrouped != nil {
		for _, o := range *opt.Options.Ungrouped {
			values = append(values, string(o.Value))
		}
	}
	if opt.Options.Grouped != nil {
		for _, group := range *opt.Options.Grouped {
			for _, o := range group.Options {
				values = append(values, string(o.Value))
			}
		}
	}
	return values
}

func matchValue(opt *acp.SessionConfigOptionSelect, want string) (string, bool) {
	for _, value := range selectValues(opt) {
		if strings.EqualFold(value, want) {
			return value, true
		}
	}
	return "", false
}

// acpClient renders session updates as log lines and answers permissions.
type acpClient struct {
	policy permissionPolicy
	out    *lineWriter
	diag   io.Writer

	mu        sync.Mutex
	streaming string // kind of the text chunk being streamed, "" at line start
	titles    map[acp.ToolCallId]string
	denied    []string
	rejected  int
	canceled  bool
	finished  bool
}

// handle dispatches agent -> client messages. The sdd advertises no optional
// capability, so everything else is refused (requests) or ignored (notifications).
func (c *acpClient) handle(method string, params json.RawMessage) (any, *acp.RequestError) {
	switch method {
	case acp.ClientMethodSessionUpdate:
		var update acp.SessionNotification
		if err := json.Unmarshal(params, &update); err != nil {
			// Newer agents may send update kinds this version does not know.
			_, _ = fmt.Fprintf(c.diag, "[sdd] session/update ignorado: %v\n", err)
			return nil, nil
		}
		c.sessionUpdate(update)
		return nil, nil
	case acp.ClientMethodSessionRequestPermission:
		var req acp.RequestPermissionRequest
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, acp.NewInvalidParams(map[string]any{"error": err.Error()})
		}
		return c.requestPermission(req), nil
	default:
		return nil, acp.NewMethodNotFound(method)
	}
}

func (c *acpClient) cancel() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.canceled = true
}

// finish silences late handlers: once it returns, nothing is emitted for this
// attempt anymore. It returns the permission requests that were rejected.
func (c *acpClient) finish() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.finished = true
	return c.denied
}

func (c *acpClient) denials() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.rejected
}

func (c *acpClient) note(line string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.noteLocked(line)
}

func (c *acpClient) noteLocked(line string) {
	c.endStreamLocked()
	_, _ = io.WriteString(c.out, line+"\n")
}

func (c *acpClient) endStreamLocked() {
	if c.streaming != "" {
		_, _ = io.WriteString(c.out, "\n")
		c.streaming = ""
	}
}

func (c *acpClient) streamLocked(kind, prefix string, block acp.ContentBlock) {
	if block.Text == nil || block.Text.Text == "" {
		return
	}
	if c.streaming != kind {
		c.endStreamLocked()
		_, _ = io.WriteString(c.out, prefix)
		c.streaming = kind
	}
	_, _ = io.WriteString(c.out, block.Text.Text)
}

func (c *acpClient) sessionUpdate(params acp.SessionNotification) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.finished {
		return
	}

	u := params.Update
	switch {
	case u.AgentMessageChunk != nil:
		c.streamLocked("message", "", u.AgentMessageChunk.Content)
	case u.AgentThoughtChunk != nil:
		c.streamLocked("thought", "[raciocínio] ", u.AgentThoughtChunk.Content)
	case u.ToolCall != nil:
		call := u.ToolCall
		c.titles[call.ToolCallId] = call.Title
		c.noteLocked("[tool] " + oneLine(call.Title))
		c.toolFinishedLocked(call.ToolCallId, call.Status, call.Content)
	case u.ToolCallUpdate != nil:
		call := u.ToolCallUpdate
		if title, ok := call.Title.Value(); ok && title != "" {
			c.titles[call.ToolCallId] = title
		}
		status, _ := call.Status.Value()
		content, _ := call.Content.Value()
		c.toolFinishedLocked(call.ToolCallId, status, content)
	case u.Plan != nil:
		done, current := 0, ""
		for _, entry := range u.Plan.Entries {
			switch entry.Status {
			case acp.PlanEntryStatusCompleted:
				done++
			case acp.PlanEntryStatusInProgress:
				if current == "" {
					current = " — " + oneLine(entry.Content)
				}
			}
		}
		c.noteLocked(fmt.Sprintf("[plano] %d/%d%s", done, len(u.Plan.Entries), current))
	}
}

func (c *acpClient) toolFinishedLocked(id acp.ToolCallId, status acp.ToolCallStatus, content []acp.ToolCallContent) {
	mark := ""
	switch status {
	case acp.ToolCallStatusCompleted:
		mark = "ok"
	case acp.ToolCallStatusFailed:
		mark = "falhou"
	default:
		return
	}
	c.noteLocked(fmt.Sprintf("[tool %s] %s", mark, oneLine(c.titles[id])))
	for _, block := range content {
		if block.Content == nil || block.Content.Content.Text == nil {
			continue
		}
		text := truncateUTF8(strings.TrimRight(block.Content.Content.Text.Text, "\n"), maxToolOutputSize)
		if status == acp.ToolCallStatusFailed {
			c.noteLocked(text)
		} else if text != "" {
			_, _ = io.WriteString(c.diag, text+"\n")
		}
	}
}

func (c *acpClient) requestPermission(params acp.RequestPermissionRequest) acp.RequestPermissionResponse {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.canceled || c.finished {
		return acp.RequestPermissionResponse{Outcome: acp.NewRequestPermissionOutcomeCancelled()}
	}

	allow := c.policy.allows(params.ToolCall)
	what, _ := params.ToolCall.Title.Value()
	if what == "" {
		what = c.titles[params.ToolCall.ToolCallId]
	}
	if command := toolCallCommand(params.ToolCall); command != "" {
		what = command
	}
	what = oneLine(what)
	if allow {
		c.noteLocked("[permissão] aprovada: " + what)
	} else {
		c.rejected++
		c.noteLocked("[permissão] negada: " + what)
		if raw, err := json.Marshal(params.ToolCall); err == nil {
			_, _ = io.WriteString(c.diag, truncateUTF8(string(raw), maxToolOutputSize)+"\n")
		}
		if len(c.denied) < 10 && !slices.Contains(c.denied, what) {
			c.denied = append(c.denied, what)
		}
	}
	return acp.RequestPermissionResponse{Outcome: choosePermission(params.Options, allow)}
}

func oneLine(s string) string {
	return truncateUTF8(strings.Join(strings.Fields(s), " "), 300)
}

// syncWriter serializes the log file between the session and stderr.
type syncWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}

// flowReader applies backpressure to the agent. The SDK queues inbound messages
// and closes the connection when 1024 notifications are waiting, so each message
// takes a slot here and gives it back once its handler returned.
type flowReader struct {
	r     *bufio.Reader
	slots chan struct{}
	line  []byte
	err   error
}

func newFlowReader(r io.Reader) *flowReader {
	return &flowReader{r: bufio.NewReader(r), slots: make(chan struct{}, maxInflightMessages)}
}

func (f *flowReader) Read(p []byte) (int, error) {
	for len(f.line) == 0 {
		if f.err != nil {
			return 0, f.err
		}
		f.line, f.err = f.r.ReadBytes('\n')
		var msg struct {
			Method string `json:"method"`
		}
		if json.Unmarshal(f.line, &msg) == nil && msg.Method != "" && msg.Method != "$/cancel_request" {
			f.slots <- struct{}{}
		}
	}
	n := copy(p, f.line)
	f.line = f.line[n:]
	return n, nil
}

func (f *flowReader) release() { <-f.slots }
