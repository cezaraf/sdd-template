package runner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cezaraf/sdd-template/internal/config"
	"github.com/cezaraf/sdd-template/internal/increment"
)

func setupRunnerWorkspace(t *testing.T, feature string) string {
	t.Helper()
	root := t.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	base := "sdd/incrementos/" + feature + "/"
	write(base+"incremento.yaml", "id: "+feature+"\nstatus: especificado\nrigor: small\ncriado_em: 2026-12-07\n")
	write(base+"prd.md", "# PRD\n")
	write(base+"auditoria-especificacao.md", "# Auditoria\n- Status: PRONTO\n")
	write(base+"tasks/task_01.md", `---
status: pending
title: "Task 1.0: Primeira"
type: backend
complexity: low
dependencies: []
---

# Task 1.0: Primeira
`)
	write(base+"tasks/task_02.md", `---
status: pending
title: "Task 2.0: Segunda"
type: frontend
complexity: low
dependencies:
  - task_01
---

# Task 2.0: Segunda
`)
	return root
}

// portableMarkCompleted updates status: pending -> completed without GNU sed -i.
const portableMarkCompleted = `file="$SDD_WORKSPACE/sdd/incrementos/$SDD_FEATURE/tasks/$SDD_TASK.md"
sed 's/^status: pending$/status: completed/' "$file" > "$file.tmp" && mv "$file.tmp" "$file"`

func TestBuildCommandAdapters(t *testing.T) {
	cases := []struct {
		name     string
		spec     AgentSpec
		wantBin  string
		wantArgs []string
	}{
		{
			"claude",
			AgentSpec{
				Name:           "claude",
				Model:          "opus",
				Effort:         "xhigh",
				PermissionMode: "acceptEdits",
				AllowedTools:   []string{"Read", "Bash(sdd validate *)"},
				ExtraDirs:      []string{"/home/u/.sdd/prompts"},
			},
			"claude",
			[]string{"--allowedTools", "--add-dir", "--effort"},
		},
		{
			"codex",
			AgentSpec{Name: "codex", Model: "o3", Effort: "high", ExtraDirs: []string{"/home/u/.sdd/prompts"}},
			"codex",
			[]string{"model_reasoning_effort=high", "--add-dir"},
		},
		{
			"opencode",
			AgentSpec{Name: "opencode", Model: "anthropic/claude"},
			"opencode",
			[]string{"--auto", "--"},
		},
		{
			"antigravity",
			AgentSpec{Name: "agy", Model: "pro", Effort: "high", PermissionMode: "auto", ExtraDirs: []string{"/home/u/.sdd/prompts"}},
			"agy",
			[]string{"--mode", "auto", "--add-dir"},
		},
		{
			"custom",
			AgentSpec{Name: "custom", CustomCommand: "echo hi"},
			"sh",
			[]string{"echo hi"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmd, err := BuildCommand(tc.spec, "/tmp/ws", "do work")
			if err != nil {
				t.Fatalf("BuildCommand error: %v", err)
			}
			if cmd.Bin != tc.wantBin {
				t.Fatalf("expected bin %q, got %q", tc.wantBin, cmd.Bin)
			}
			disp := cmd.Display()
			for _, want := range tc.wantArgs {
				if !strings.Contains(disp, want) {
					t.Fatalf("expected %q in %q", want, disp)
				}
			}
		})
	}
}

func TestLoopExecutesTasksAndStoresLogsOutsideIncrement(t *testing.T) {
	root := setupRunnerWorkspace(t, "feat-loop")

	mockCmd := "cat >/dev/null\necho \"running $SDD_TASK\"\n" + portableMarkCompleted + "\necho \"done $SDD_TASK\""

	loop := NewLoop(RunOptions{
		WorkspaceRoot: root,
		Feature:       "feat-loop",
		Config:        config.Default(),
		Agent:         AgentSpec{Name: "custom", CustomCommand: mockCmd},
		MaxRetries:    0,
		Timeout:       30 * time.Second,
	})

	var started []string
	var logPaths []string
	summary := loop.Run(context.Background(), func(ev Event) {
		if ev.Kind == EventTaskStarted {
			started = append(started, ev.TaskID)
			logPaths = append(logPaths, ev.LogPath)
		}
	})

	if summary.Err != nil {
		t.Fatalf("unexpected run error: %v", summary.Err)
	}
	if summary.Completed != 2 || summary.Failed != 0 {
		t.Fatalf("expected 2 completed, 0 failed; got %+v", summary)
	}
	if strings.Join(started, ",") != "task_01,task_02" {
		t.Fatalf("expected execution order task_01,task_02; got %v", started)
	}
	for _, lp := range logPaths {
		if !strings.Contains(filepath.ToSlash(lp), "/.sdd-logs/feat-loop/") {
			t.Fatalf("expected log under .sdd-logs, got %q", lp)
		}
		if _, err := os.Stat(lp); err != nil {
			t.Fatalf("expected log file to exist at %q: %v", lp, err)
		}
	}

	meta, err := increment.ParseIncrementoYAML(filepath.Join(root, "sdd/incrementos/feat-loop/incremento.yaml"))
	if err != nil || meta.Status != "em_execucao" {
		t.Fatalf("expected incremento status em_execucao, got %q (err=%v)", meta.Status, err)
	}
}

func TestLoopHandlesLinesOver1MiBWithoutDeadlock(t *testing.T) {
	root := setupRunnerWorkspace(t, "feat-bigline")
	// Emit a >1.2 MiB single line without hanging.
	mockCmd := "cat >/dev/null\n" +
		"head -c 1300000 /dev/zero | tr '\\0' 'A'\nprintf '\\n'\n" +
		portableMarkCompleted

	loop := NewLoop(RunOptions{
		WorkspaceRoot: root,
		Feature:       "feat-bigline",
		Config:        config.Default(),
		Agent:         AgentSpec{Name: "custom", CustomCommand: mockCmd},
		OnlyTask:      "task_01",
		Timeout:       15 * time.Second,
	})

	summary := loop.Run(context.Background(), nil)
	if summary.Err != nil {
		t.Fatalf("expected >1MiB line to succeed without hanging, got %v", summary.Err)
	}
}

func TestLoopFailsWhenBlockedTaskRemains(t *testing.T) {
	root := setupRunnerWorkspace(t, "feat-blocked-task")
	p := filepath.Join(root, "sdd/incrementos/feat-blocked-task/tasks/task_02.md")
	content := "---\nstatus: blocked\ntitle: \"Task 2.0: Segunda\"\ntype: frontend\ncomplexity: low\ndependencies:\n  - task_01\n---\n\n# Task 2.0: Segunda\n"
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	mockCmd := "cat >/dev/null\n" + portableMarkCompleted
	loop := NewLoop(RunOptions{
		WorkspaceRoot: root,
		Feature:       "feat-blocked-task",
		Config:        config.Default(),
		Agent:         AgentSpec{Name: "custom", CustomCommand: mockCmd},
		Timeout:       15 * time.Second,
	})

	summary := loop.Run(context.Background(), nil)
	if summary.Err == nil || !strings.Contains(summary.Err.Error(), "bloqueadas") {
		t.Fatalf("expected error due to blocked task, got %+v", summary)
	}
}

func TestLoopRetriesAndBoundsTail(t *testing.T) {
	root := setupRunnerWorkspace(t, "feat-retry")
	flagFile := filepath.Join(root, "attempted")

	mockCmd := "cat >/dev/null\n" +
		"if [ ! -f \"" + flagFile + "\" ]; then\n" +
		"  touch \"" + flagFile + "\"\n" +
		"  echo \"transient failure\" >&2\n" +
		"  exit 1\n" +
		"fi\n" +
		portableMarkCompleted + "\necho recovered"

	loop := NewLoop(RunOptions{
		WorkspaceRoot: root,
		Feature:       "feat-retry",
		Config:        config.Default(),
		Agent:         AgentSpec{Name: "custom", CustomCommand: mockCmd},
		MaxRetries:    1,
		RetryBackoff:  0,
		Timeout:       30 * time.Second,
		OnlyTask:      "task_01",
	})

	attempts := 0
	summary := loop.Run(context.Background(), func(ev Event) {
		if ev.Kind == EventTaskStarted {
			attempts++
		}
	})
	if summary.Err != nil {
		t.Fatalf("expected retry to succeed, got %v", summary.Err)
	}
	if attempts != 2 || summary.Completed != 1 {
		t.Fatalf("expected 2 attempts and 1 completed, got attempts=%d summary=%+v", attempts, summary)
	}
}

func TestLoopBlocksWhenAuditNotPronto(t *testing.T) {
	root := setupRunnerWorkspace(t, "feat-blocked")
	p := filepath.Join(root, "sdd/incrementos/feat-blocked/auditoria-especificacao.md")
	if err := os.WriteFile(p, []byte("- Status: PRECISA_AJUSTES\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	loop := NewLoop(RunOptions{
		WorkspaceRoot: root,
		Feature:       "feat-blocked",
		Config:        config.Default(),
		Agent:         AgentSpec{Name: "custom", CustomCommand: "true"},
	})
	summary := loop.Run(context.Background(), nil)
	if summary.Err == nil || !strings.Contains(summary.Err.Error(), "PRONTO") {
		t.Fatalf("expected PRONTO gate error, got %v", summary.Err)
	}
}
