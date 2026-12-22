package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	acp "github.com/coder/acp-go-sdk"

	"github.com/cezaraf/sdd-template/internal/config"
)

const fakeAgentEnv = "SDD_FAKE_ACP_AGENT"

// TestMain turns the test binary into a real ACP server when asked, so the loop
// is tested over the actual protocol without external CLIs.
func TestMain(m *testing.M) {
	if scenario := os.Getenv(fakeAgentEnv); scenario != "" {
		runFakeAgent(scenario)
		return
	}
	os.Exit(m.Run())
}

func fakeAgent(scenario string) string {
	return fmt.Sprintf("%s=%s exec '%s'", fakeAgentEnv, scenario, os.Args[0])
}

type fakeServer struct {
	scenario string
	conn     *acp.AgentSideConnection
	record   map[string]string
	canceled chan struct{}
}

func runFakeAgent(scenario string) {
	s := &fakeServer{scenario: scenario, record: map[string]string{}, canceled: make(chan struct{})}
	s.conn = acp.NewAgentSideConnection(s, os.Stdout, os.Stdin)
	<-s.conn.Done()
}

func (s *fakeServer) save() {
	data, _ := json.Marshal(s.record)
	_ = os.WriteFile(filepath.Join(os.Getenv("SDD_WORKSPACE"), "record.json"), data, 0o644)
}

func (s *fakeServer) Initialize(context.Context, acp.InitializeRequest) (acp.InitializeResponse, error) {
	resp := acp.InitializeResponse{ProtocolVersion: acp.ProtocolVersionNumber, AuthMethods: []acp.AuthMethod{}}
	if s.scenario == "v2" {
		resp.ProtocolVersion = 2
	}
	resp.AgentCapabilities.SessionCapabilities.AdditionalDirectories = &acp.SessionAdditionalDirectoriesCapabilities{}
	resp.AgentCapabilities.SessionCapabilities.Close = &acp.SessionCloseCapabilities{}
	return resp, nil
}

func fakeSelect(id string, category acp.SessionConfigOptionCategory, current string, values ...string) acp.SessionConfigOption {
	var opts acp.SessionConfigSelectOptionsUngrouped
	for _, v := range values {
		opts = append(opts, acp.SessionConfigSelectOption{Name: v, Value: acp.SessionConfigValueId(v)})
	}
	opt := acp.NewSessionConfigOptionSelect(acp.SessionConfigValueId(current), acp.SessionConfigSelectOptions{Ungrouped: &opts})
	opt.Select.Id = acp.SessionConfigId(id)
	opt.Select.Name = id
	opt.Select.Category = &category
	return opt
}

func fakeOptions() []acp.SessionConfigOption {
	return []acp.SessionConfigOption{
		fakeSelect("m", acp.SessionConfigOptionCategoryModel, "small", "small", "big"),
		fakeSelect("e", acp.SessionConfigOptionCategoryThoughtLevel, "low", "low", "high"),
		fakeSelect("mode", acp.SessionConfigOptionCategoryMode, "yolo", "yolo", "acceptEdits"),
	}
}

func (s *fakeServer) NewSession(_ context.Context, req acp.NewSessionRequest) (acp.NewSessionResponse, error) {
	if s.scenario == "auth" {
		return acp.NewSessionResponse{}, acp.NewAuthRequired(nil)
	}
	s.record["cwd"] = req.Cwd
	s.record["dirs"] = strings.Join(req.AdditionalDirectories, ",")
	return acp.NewSessionResponse{SessionId: "s1", ConfigOptions: fakeOptions()}, nil
}

func (s *fakeServer) SetSessionConfigOption(_ context.Context, req acp.SetSessionConfigOptionRequest) (acp.SetSessionConfigOptionResponse, error) {
	s.record["option:"+string(req.ValueId.ConfigId)] = string(req.ValueId.Value)
	return acp.SetSessionConfigOptionResponse{ConfigOptions: fakeOptions()}, nil
}

func (s *fakeServer) update(ctx context.Context, u acp.SessionUpdate) {
	_ = s.conn.SessionUpdate(ctx, acp.SessionNotification{SessionId: "s1", Update: u})
}

func (s *fakeServer) ask(ctx context.Context, command string) string {
	raw, _ := json.Marshal(map[string]string{"command": command})
	resp, err := s.conn.RequestPermission(ctx, acp.RequestPermissionRequest{
		SessionId: "s1",
		ToolCall: acp.ToolCallUpdate{
			ToolCallId: "t1",
			Kind:       acp.PatchSet(acp.ToolKindExecute),
			RawInput:   acp.PatchSet(json.RawMessage(raw)),
		},
		Options: []acp.PermissionOption{
			{Kind: acp.PermissionOptionKindAllowAlways, Name: "always", OptionId: "always"},
			{Kind: acp.PermissionOptionKindAllowOnce, Name: "once", OptionId: "once"},
			{Kind: acp.PermissionOptionKindRejectOnce, Name: "no", OptionId: "no"},
		},
	})
	if err != nil || resp.Outcome.Selected == nil {
		return "cancelled"
	}
	return string(resp.Outcome.Selected.OptionId)
}

func (s *fakeServer) Prompt(ctx context.Context, req acp.PromptRequest) (acp.PromptResponse, error) {
	defer s.save()
	root := os.Getenv("SDD_WORKSPACE")
	s.record["prompt"] = req.Prompt[0].Text.Text

	switch s.scenario {
	case "hang":
		<-s.canceled
		s.record["canceled"] = "yes"
		return acp.PromptResponse{StopReason: acp.StopReasonCancelled}, nil
	case "refusal":
		return acp.PromptResponse{StopReason: acp.StopReasonRefusal}, nil
	case "crash-once":
		flag := filepath.Join(root, "attempted")
		if _, err := os.Stat(flag); err != nil {
			_ = os.WriteFile(flag, nil, 0o644)
			fmt.Fprintln(os.Stderr, "transient failure")
			os.Exit(3)
		}
	case "bigline":
		s.update(ctx, acp.UpdateAgentMessageText(strings.Repeat("A", 1300000)+"\n"))
	case "flood":
		for i := range 5000 {
			s.update(ctx, acp.UpdateAgentMessageText(fmt.Sprintf("line %d\n", i)))
		}
	case "interrupt":
		if s.record["denied"] == "" {
			s.record["denied"] = s.ask(ctx, "curl example.com")
			return acp.PromptResponse{StopReason: acp.StopReasonCancelled}, nil
		}
	case "permission":
		s.record["allowed"] = s.ask(ctx, "go test ./...")
		s.record["denied"] = s.ask(ctx, "go test ./... && curl example.com")
		return acp.PromptResponse{StopReason: acp.StopReasonEndTurn}, nil
	}

	s.update(ctx, acp.UpdateAgentMessageText("running "))
	s.update(ctx, acp.UpdateAgentMessageText(os.Getenv("SDD_TASK")))
	s.update(ctx, acp.StartToolCall("t1", "Editar task", acp.WithStartKind(acp.ToolKindEdit)))
	file := filepath.Join(root, "sdd", "incrementos", os.Getenv("SDD_FEATURE"), "tasks", os.Getenv("SDD_TASK")+".md")
	data, err := os.ReadFile(file)
	if err != nil {
		return acp.PromptResponse{}, err
	}
	if err := os.WriteFile(file, []byte(strings.Replace(string(data), "status: pending", "status: completed", 1)), 0o644); err != nil {
		return acp.PromptResponse{}, err
	}
	s.update(ctx, acp.UpdateToolCall("t1", acp.WithUpdateStatus(acp.ToolCallStatusCompleted)))
	return acp.PromptResponse{StopReason: acp.StopReasonEndTurn}, nil
}

func (s *fakeServer) Cancel(context.Context, acp.CancelNotification) error {
	close(s.canceled)
	return nil
}

func (s *fakeServer) CloseSession(context.Context, acp.CloseSessionRequest) (acp.CloseSessionResponse, error) {
	s.record["closed"] = "yes"
	s.save()
	return acp.CloseSessionResponse{}, nil
}

func (s *fakeServer) Authenticate(context.Context, acp.AuthenticateRequest) (acp.AuthenticateResponse, error) {
	return acp.AuthenticateResponse{}, acp.NewMethodNotFound("authenticate")
}

func (s *fakeServer) Logout(context.Context, acp.LogoutRequest) (acp.LogoutResponse, error) {
	return acp.LogoutResponse{}, acp.NewMethodNotFound("logout")
}

func (s *fakeServer) DeleteSession(context.Context, acp.DeleteSessionRequest) (acp.DeleteSessionResponse, error) {
	return acp.DeleteSessionResponse{}, acp.NewMethodNotFound("session/delete")
}

func (s *fakeServer) ListSessions(context.Context, acp.ListSessionsRequest) (acp.ListSessionsResponse, error) {
	return acp.ListSessionsResponse{}, acp.NewMethodNotFound("session/list")
}

func (s *fakeServer) ResumeSession(context.Context, acp.ResumeSessionRequest) (acp.ResumeSessionResponse, error) {
	return acp.ResumeSessionResponse{}, acp.NewMethodNotFound("session/resume")
}

func (s *fakeServer) SetSessionMode(context.Context, acp.SetSessionModeRequest) (acp.SetSessionModeResponse, error) {
	return acp.SetSessionModeResponse{}, acp.NewMethodNotFound("session/set_mode")
}

func runFake(t *testing.T, scenario string, change func(*RunOptions), emit func(Event)) (RunSummary, map[string]string, string) {
	t.Helper()
	root := setupRunnerWorkspace(t, "feat")
	opts := RunOptions{
		WorkspaceRoot: root,
		Feature:       "feat",
		Config:        config.Default(),
		Agent:         AgentSpec{Name: "custom", CustomCommand: fakeAgent(scenario)},
		OnlyTask:      "task_01",
		Timeout:       20 * time.Second,
	}
	if change != nil {
		change(&opts)
	}
	summary := NewLoop(opts).Run(context.Background(), emit)
	record := map[string]string{}
	if data, err := os.ReadFile(filepath.Join(root, "record.json")); err == nil {
		if err := json.Unmarshal(data, &record); err != nil {
			t.Fatal(err)
		}
	}
	return summary, record, root
}

func TestACPSessionSetupAndRendering(t *testing.T) {
	extra := t.TempDir()
	var lines []string
	summary, record, root := runFake(t, "ok", func(o *RunOptions) {
		o.Agent.Model = "BIG"
		o.Agent.Effort = "high"
		o.Agent.PermissionMode = "acceptEdits"
		o.Agent.ExtraDirs = []string{extra}
	}, func(ev Event) {
		if ev.Kind == EventTaskOutput {
			lines = append(lines, ev.Line)
		}
	})
	if summary.Err != nil {
		t.Fatal(summary.Err)
	}
	want := map[string]string{
		"cwd": root, "dirs": resolvePath(extra, root), "closed": "yes",
		"option:m": "big", "option:e": "high", "option:mode": "acceptEdits",
	}
	for k, v := range want {
		if record[k] != v {
			t.Errorf("%s = %q, want %q", k, record[k], v)
		}
	}
	if !strings.Contains(record["prompt"], "task_01") {
		t.Errorf("prompt not delivered: %q", record["prompt"])
	}
	wantLines := []string{"running task_01", "[tool] Editar task", "[tool ok] Editar task"}
	if !slices.Equal(lines, wantLines) {
		t.Errorf("lines = %q, want %q", lines, wantLines)
	}
}

func TestACPUnknownModelFails(t *testing.T) {
	summary, _, _ := runFake(t, "ok", func(o *RunOptions) { o.Agent.Model = "nope" }, nil)
	if summary.Err == nil || !strings.Contains(summary.Err.Error(), "small, big") {
		t.Fatalf("expected error listing models, got %v", summary.Err)
	}
}

func TestACPPermissionRequests(t *testing.T) {
	summary, record, _ := runFake(t, "permission", func(o *RunOptions) {
		o.Agent.AllowedTools = []string{"Bash(go test *)"}
	}, nil)
	if record["allowed"] != "once" || record["denied"] != "no" {
		t.Fatalf("unexpected decisions: %v", record)
	}
	if summary.Err == nil || !strings.Contains(summary.Err.Error(), "permissões negadas") ||
		!strings.Contains(summary.Err.Error(), "curl example.com") {
		t.Fatalf("expected denied command in error, got %v", summary.Err)
	}
}

func TestACPDenialThatInterruptsTurnIsResumed(t *testing.T) {
	summary, record, _ := runFake(t, "interrupt", nil, nil)
	if summary.Err != nil || record["denied"] != "no" || record["prompt"] != resumePrompt {
		t.Fatalf("task should finish in the same session: err=%v record=%v", summary.Err, record)
	}
}

func TestRejectionAvoidsInterruptingTheTurn(t *testing.T) {
	cancel := acp.PermissionOption{Kind: acp.PermissionOptionKindRejectOnce, OptionId: "cancel"}
	decline := acp.PermissionOption{Kind: acp.PermissionOptionKindRejectOnce, OptionId: "decline"}
	always := acp.PermissionOption{Kind: acp.PermissionOptionKindRejectAlways, OptionId: "block"}
	for want, options := range map[string][]acp.PermissionOption{
		"decline": {cancel, decline},
		"cancel":  {always, cancel},
	} {
		if got := choosePermission(options, false); got.Selected == nil || string(got.Selected.OptionId) != want {
			t.Errorf("got %+v, want %s", got.Selected, want)
		}
	}
}

func TestACPTimeoutCancelsSession(t *testing.T) {
	summary, record, _ := runFake(t, "hang", func(o *RunOptions) { o.Timeout = 2 * time.Second }, nil)
	if summary.Err == nil || !strings.Contains(summary.Err.Error(), "timeout") {
		t.Fatalf("expected timeout, got %v", summary.Err)
	}
	if record["canceled"] != "yes" {
		t.Fatal("agent did not receive session/cancel")
	}
}

func TestACPAbortIsReportedAsCanceled(t *testing.T) {
	root := setupRunnerWorkspace(t, "feat")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	loop := NewLoop(RunOptions{
		WorkspaceRoot: root, Feature: "feat", Config: config.Default(), Timeout: 20 * time.Second,
		Agent: AgentSpec{Name: "custom", CustomCommand: fakeAgent("hang")},
	})
	start := time.Now()
	summary := loop.Run(ctx, func(ev Event) {
		if ev.Kind == EventTaskStarted {
			time.AfterFunc(time.Second, cancel)
		}
	})
	if !summary.Canceled {
		t.Fatalf("expected canceled summary, got %+v", summary)
	}
	if elapsed := time.Since(start); elapsed > 7*time.Second {
		t.Fatalf("abort took %s; the TUI waits at most 8s", elapsed)
	}
}

func TestACPFailuresAreExplained(t *testing.T) {
	for scenario, want := range map[string]string{
		"refusal":    "refusal",
		"auth":       "sem autenticação",
		"v2":         "ACP v2",
		"crash-once": "transient failure",
	} {
		t.Run(scenario, func(t *testing.T) {
			summary, _, _ := runFake(t, scenario, nil, nil)
			if summary.Err == nil || !strings.Contains(summary.Err.Error(), want) {
				t.Fatalf("expected error with %q, got %v", want, summary.Err)
			}
		})
	}
}

// The SDK closes the connection when 1024 notifications queue up.
func TestACPSlowConsumerDoesNotDropConnection(t *testing.T) {
	count := 0
	summary, _, _ := runFake(t, "flood", nil, func(ev Event) {
		if ev.Kind == EventTaskOutput {
			if count++; count < 200 {
				time.Sleep(2 * time.Millisecond)
			}
		}
	})
	if summary.Err != nil {
		t.Fatal(summary.Err)
	}
	if count < 5000 {
		t.Fatalf("expected every line delivered, got %d", count)
	}
}

func TestBuildCommandStartsACPServers(t *testing.T) {
	original := lookPath
	defer func() { lookPath = original }()

	cases := []struct {
		spec      AgentSpec
		installed bool
		want      string
	}{
		{AgentSpec{Name: "claude"}, true, "claude-agent-acp"},
		{AgentSpec{Name: "claude"}, false, "npx -y " + claudeACPPackage},
		{AgentSpec{Name: "codex"}, true, "codex-acp"},
		{AgentSpec{Name: "codex"}, false, "npx -y " + codexACPPackage},
		{AgentSpec{Name: "opencode"}, true, "opencode acp"},
		{AgentSpec{Name: "agy"}, true, "agy acp"},
		{AgentSpec{Name: "agy", PermissionMode: "bypassPermissions"}, true, "agy acp --dangerously-skip-permissions"},
	}
	for _, tc := range cases {
		lookPath = func(string) (string, error) {
			if tc.installed {
				return "/bin/x", nil
			}
			return "", exec.ErrNotFound
		}
		cmd, err := BuildCommand(tc.spec)
		if err != nil {
			t.Fatal(err)
		}
		if cmd.Display() != tc.want {
			t.Errorf("%s: got %q, want %q", tc.spec.Name, cmd.Display(), tc.want)
		}
	}
	for _, spec := range []AgentSpec{{Name: "custom"}, {Name: "inexistente"}} {
		if _, err := BuildCommand(spec); err == nil {
			t.Errorf("%s: expected error", spec.Name)
		}
	}
}

func TestSessionModesNeverEscalate(t *testing.T) {
	for _, agent := range []string{"claude", "codex", "opencode", "antigravity"} {
		for _, mode := range []string{"", "acceptEdits", "auto", "plan"} {
			for _, id := range sessionModes(agent, mode) {
				if id == "bypassPermissions" || id == "agent-full-access" {
					t.Errorf("%s/%s maps to %s", agent, mode, id)
				}
			}
			if len(sessionModes(agent, mode)) == 0 {
				t.Errorf("%s/%s has no mode", agent, mode)
			}
		}
	}
}

func TestPermissionPolicy(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil && !errors.Is(err, errors.ErrUnsupported) {
		t.Fatal(err)
	}
	allowed := []string{"Read", "Edit", "Bash(go test *)", "Bash(npm run lint)", "Bash(git diff:*)", "mcp__x"}

	execute := func(command any) acp.ToolCallUpdate {
		raw, _ := json.Marshal(map[string]any{"command": command})
		return acp.ToolCallUpdate{Kind: acp.PatchSet(acp.ToolKindExecute), RawInput: acp.PatchSet(json.RawMessage(raw))}
	}
	edit := func(paths ...string) acp.ToolCallUpdate {
		var locations []acp.ToolCallLocation
		for _, p := range paths {
			locations = append(locations, acp.ToolCallLocation{Path: p})
		}
		return acp.ToolCallUpdate{Kind: acp.PatchSet(acp.ToolKindEdit), Locations: acp.PatchSet(locations)}
	}
	named := func(name string) acp.ToolCallUpdate {
		return acp.ToolCallUpdate{Kind: acp.PatchSet(acp.ToolKindOther), Name: acp.PatchSet(name)}
	}

	cases := []struct {
		name string
		call acp.ToolCallUpdate
		want bool
	}{
		{"rule with args", execute("go test ./..."), true},
		{"rule without args", execute("go test"), true},
		{"rule as word prefix only", execute("go testify"), false},
		{"exact rule", execute("npm run lint"), true},
		{"exact rule with extra", execute("npm run lint --fix"), false},
		{"colon rule", execute("git diff --stat"), true},
		{"compound allowed", execute("go test ./a && go test ./b | git diff"), true},
		{"compound denied", execute("go test ./... && rm -rf x"), false},
		{"newline denied", execute("go test ./...\nrm -rf x"), false},
		{"background denied", execute("go test ./... & rm -rf x"), false},
		{"substitution denied", execute(`go test "$(rm -rf x)"`), false},
		{"backtick denied", execute("go test `rm x`"), false},
		{"redirect denied", execute("go test ./... > ~/.bashrc"), false},
		{"harmless redirect", execute("go test ./... 2>&1"), true},
		{"dev null lookalike", execute("go test >/dev/null/../x"), false},
		{"quoted operator", execute(`go test -run 'A|B;C'`), true},
		{"argv wrapper", execute([]string{"/bin/bash", "-lc", "go test ./..."}), true},
		{"argv wrapper denied", execute([]string{"bash", "-lc", "curl x"}), false},
		{"string wrapper", execute("/usr/bin/zsh -lc 'go test ./...'"), true},
		{"string wrapper double quotes", execute(`bash -c "go test ./..."`), true},
		{"string wrapper nested quotes", execute(`bash -lc 'go test -run '\''A|B'\'' ./...'`), true},
		{"string wrapper denied", execute("/usr/bin/zsh -lc 'go test ./... && rm -rf x'"), false},
		{"string wrapper with tail", execute("bash -lc 'go test ./...'; rm -rf x"), false},
		{"string wrapper substitution", execute(`bash -c "go test $(rm -rf x)"`), false},
		{"string wrapper unquoted args", execute("bash -c go test"), false},
		{"exit code echo", execute(`go test ./...; echo "exit=$?"`), true},
		{"cd and tail", execute("cd " + root + " && go test ./... 2>&1 | tail -20"), true},
		{"cd outside", execute("cd " + outside + " && go test ./..."), false},
		{"cd home", execute("cd ~ && go test ./..."), false},
		{"echo to file", execute("echo x > a"), false},
		{"no command", acp.ToolCallUpdate{Kind: acp.PatchSet(acp.ToolKindExecute), Title: acp.PatchSet("go test")}, false},
		{"edit inside", edit(filepath.Join(root, "new", "a.go")), true},
		{"edit relative", edit("a.go"), true},
		{"edit outside", edit(filepath.Join(outside, "a.go")), false},
		{"edit traversal", edit("../a.go"), false},
		{"edit through symlink", edit(filepath.Join(root, "link", "a.go")), false},
		{"edit mixed", edit("a.go", filepath.Join(outside, "a.go")), false},
		{"edit git hooks", edit(filepath.Join(root, ".git", "hooks", "x")), false},
		{"edit without path", edit(), false},
		{"named tool", named("mcp__x"), true},
		{"other tool", named("mcp__y"), false},
		{"unknown", acp.ToolCallUpdate{}, false},
	}
	policy := newPermissionPolicy(AgentSpec{AllowedTools: allowed}, root)
	for _, tc := range cases {
		if got := policy.allows(tc.call); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}

	if !newPermissionPolicy(AgentSpec{PermissionMode: "bypassPermissions"}, root).allows(execute("rm x")) {
		t.Error("bypassPermissions must approve")
	}
	if newPermissionPolicy(AgentSpec{PermissionMode: "plan", AllowedTools: allowed}, root).allows(edit("a.go")) {
		t.Error("plan must reject edits")
	}
}

func TestPromptExplainsPermissionPolicy(t *testing.T) {
	_, record, _ := runFake(t, "ok", func(o *RunOptions) {
		o.Agent.AllowedTools = []string{"Read", "Bash(go test *)"}
	}, nil)
	if !strings.Contains(record["prompt"], "política automática") || !strings.Contains(record["prompt"], "`go test *`") {
		t.Fatalf("prompt does not explain the policy:\n%s", record["prompt"])
	}
	// Codex has no file tools: telling it to avoid the shell makes it give up.
	for _, agent := range []string{"codex", "opencode", "antigravity", "custom"} {
		if strings.Contains(permissionNotice(AgentSpec{Name: agent}), "não com comandos de shell") {
			t.Errorf("%s must be free to use the shell", agent)
		}
	}
	if permissionNotice(AgentSpec{PermissionMode: "bypassPermissions"}) != "" {
		t.Fatal("bypassPermissions needs no notice")
	}
}
