package runner

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cezaraf/sdd-template/internal/config"
	"github.com/cezaraf/sdd-template/internal/increment"
)

// Live tests drive the real agents and spend the logged-in accounts' quota, so
// they only run on request:
//
//	SDD_LIVE_AGENTS=claude,codex,opencode,antigravity go test ./internal/runner -run TestLive -v -timeout 40m
//
// SDD_LIVE_MODEL_<AGENT> optionally picks a cheaper model.
func liveAgents(t *testing.T) []string {
	t.Helper()
	raw := os.Getenv("SDD_LIVE_AGENTS")
	if raw == "" {
		t.Skip("defina SDD_LIVE_AGENTS para testar com agentes reais")
	}
	return strings.Split(raw, ",")
}

func liveWorkspace(t *testing.T, tasks ...string) string {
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
	base := "sdd/incrementos/demo/"
	write("sdd/prompts/_comum.md", "# Regras\n\nSeja breve. Altere só o que a task pede.\n")
	write("sdd/prompts/06-executar-task.md", "# Executar task\n\nSiga os passos da task na ordem e só então marque-a como concluída.\n")
	write(base+"incremento.yaml", "id: demo\nstatus: especificado\nrigor: small\ncriado_em: 2026-12-07\n")
	write(base+"brief.md", "# Brief\n\nExemplo mínimo.\n")
	write(base+"prd.md", "# PRD\n\nExemplo mínimo.\n")
	write(base+"auditoria-especificacao.md", "# Auditoria\n\n- Status: PRONTO\n")
	write(base+"impacto-contratual/README.md", "Sem impacto contratual.\n")
	write(base+"tasks/feature/001__demo.feature", "# language: pt\n@FEAT-001\nFuncionalidade: Demo\n  @SCN-001\n  Cenário: ok\n")
	index := "# Tasks\n\n"
	for i, body := range tasks {
		id := fmt.Sprintf("task_%02d", i+1)
		deps := "[]"
		if i > 0 {
			deps = fmt.Sprintf("[task_%02d]", i)
		}
		index += "- [ ] " + id + "\n"
		title := fmt.Sprintf("Task %d.0: Passo %d", i+1, i+1)
		write(base+"tasks/"+id+".md", fmt.Sprintf(
			"---\nstatus: pending\ntitle: %q\ntype: backend\ncomplexity: low\ndependencies: %s\n---\n\n# %s\n\n%s\n",
			title, deps, title, body))
	}
	write(base+"tasks/INDEX.md", index)
	write(base+"execucao.md", index)
	if out, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	return root
}

func liveOptions(t *testing.T, agent, root, mode string) RunOptions {
	t.Helper()
	cfg := config.Default()
	return RunOptions{
		WorkspaceRoot: root,
		Feature:       "demo",
		Config:        cfg,
		Timeout:       6 * time.Minute,
		MaxRetries:    cfg.Defaults.MaxRetries,
		Agent: AgentSpec{
			Name:           agent,
			Model:          os.Getenv("SDD_LIVE_MODEL_" + strings.ToUpper(NormalizeAgent(agent))),
			Effort:         "low",
			PermissionMode: mode,
			AllowedTools:   append(cfg.Defaults.AllowedTools, "Bash(go test *)"),
		},
	}
}

func liveLog(t *testing.T) (func(Event), func()) {
	var b strings.Builder
	return func(ev Event) {
			switch ev.Kind {
			case EventTaskOutput:
				fmt.Fprintf(&b, "[%s] %s\n", ev.TaskID, ev.Line)
			case EventTaskFailed:
				fmt.Fprintf(&b, "[%s] FALHOU: %v\n", ev.TaskID, ev.Err)
			}
		}, func() {
			if t.Failed() {
				t.Log(b.String())
			}
		}
}

// buildSDD puts the current sdd in PATH: the prompt asks agents to run it.
func buildSDD(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	if out, err := exec.Command("go", "build", "-o", filepath.Join(dir, "sdd"), "../../cmd/sdd").CombinedOutput(); err != nil {
		t.Fatalf("build sdd: %v\n%s", err, out)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// Two dependent tasks, a real test gate and a file outside the workspace, as
// with the global install of the prompts.
func TestLiveQueue(t *testing.T) {
	agents := liveAgents(t)
	buildSDD(t)
	for _, agent := range agents {
		t.Run(agent, func(t *testing.T) {
			extra := t.TempDir()
			if err := os.WriteFile(filepath.Join(extra, "regra.txt"), []byte("A constante Resposta deve valer 4217.\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			root := liveWorkspace(t,
				"1. Leia a regra em `"+filepath.ToSlash(filepath.Join(extra, "regra.txt"))+"`.\n"+
					"2. Crie `go.mod` (module demo, go 1.24) e `demo.go` (package demo) com a constante inteira `Resposta` conforme a regra.\n"+
					"3. Crie `demo_test.go` verificando o valor e rode `go test ./...`.",
				"1. Em `demo.go`, crie a função `Dobro() int`, que devolve `Resposta * 2`.\n"+
					"2. Teste-a em `demo_test.go` e rode `go test ./...`.")
			opts := liveOptions(t, agent, root, "acceptEdits")
			opts.Agent.ExtraDirs = []string{extra}
			emit, report := liveLog(t)
			defer report()
			summary := NewLoop(opts).Run(context.Background(), emit)
			if summary.Err != nil || summary.Completed != 2 {
				t.Fatalf("summary: %+v", summary)
			}
			check := "package demo\n\nimport \"testing\"\n\nfunc TestLiveCheck(t *testing.T) {\n\tif Resposta != 4217 || Dobro() != 8434 {\n\t\tt.Fatal(Resposta, Dobro())\n\t}\n}\n"
			if err := os.WriteFile(filepath.Join(root, "live_check_test.go"), []byte(check), 0o644); err != nil {
				t.Fatal(err)
			}
			test := exec.Command("go", "test", "./...")
			test.Dir = root
			if out, err := test.CombinedOutput(); err != nil {
				t.Fatalf("resultado incorreto: %v\n%s", err, out)
			}
		})
	}
}

func TestLiveModes(t *testing.T) {
	agents := liveAgents(t)
	buildSDD(t)
	for _, agent := range agents {
		for _, mode := range []string{"auto", "bypassPermissions"} {
			t.Run(agent+"/"+mode, func(t *testing.T) {
				root := liveWorkspace(t, "1. Crie `hello.txt` na raiz com o texto `ok`.")
				emit, report := liveLog(t)
				defer report()
				summary := NewLoop(liveOptions(t, agent, root, mode)).Run(context.Background(), emit)
				if summary.Err != nil {
					t.Fatal(summary.Err)
				}
				if data, _ := os.ReadFile(filepath.Join(root, "hello.txt")); strings.TrimSpace(string(data)) != "ok" {
					t.Fatalf("hello.txt = %q", data)
				}
			})
		}
	}
}

// Aborting must stop the agent and whatever command it is running.
func TestLiveAbort(t *testing.T) {
	agents := liveAgents(t)
	buildSDD(t)
	for i, agent := range agents {
		t.Run(agent, func(t *testing.T) {
			seconds := fmt.Sprint(3000 + os.Getpid()%500*10 + i) // unique, to find the process
			root := liveWorkspace(t, "1. Rode em primeiro plano o comando `sleep "+seconds+"` e espere terminar.")
			running := func() bool { return exec.Command("pgrep", "-fx", "sleep "+seconds).Run() == nil }
			opts := liveOptions(t, agent, root, "acceptEdits")
			opts.Agent.AllowedTools = append(opts.Agent.AllowedTools, "Bash(sleep *)")

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var aborted time.Time
			started := false
			go func() {
				for deadline := time.Now().Add(3 * time.Minute); time.Now().Before(deadline) && !running(); {
					time.Sleep(200 * time.Millisecond)
				}
				time.Sleep(time.Second)
				started = running()
				aborted = time.Now()
				cancel()
			}()
			emit, report := liveLog(t)
			defer report()
			summary := NewLoop(opts).Run(ctx, emit)
			if !summary.Canceled {
				t.Fatalf("summary: %+v", summary)
			}
			if d := time.Since(aborted); d > 8*time.Second {
				t.Errorf("abortar levou %s (a TUI espera no máximo 8s)", d)
			}
			if !started {
				t.Error("o agente não chegou a executar o comando")
			}
			time.Sleep(time.Second)
			if running() {
				_ = exec.Command("pkill", "-fx", "sleep "+seconds).Run()
				t.Error("o comando do agente continuou rodando após abortar")
			}
			tasks, err := increment.LoadTasks(increment.IncrementDir(root, "demo"))
			if err != nil || tasks[0].Status == "completed" {
				t.Errorf("task não deveria estar concluída: %+v (%v)", tasks, err)
			}
		})
	}
}

// A refused command must not end the task. Only agents that ask before leaving
// the workspace (Claude, Codex) are expected to leave the outside file alone.
func TestLiveDenied(t *testing.T) {
	agents := liveAgents(t)
	buildSDD(t)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	for _, agent := range agents {
		t.Run(agent, func(t *testing.T) {
			outside, err := os.MkdirTemp(home, "sdd-live-") // not in /tmp: Codex may write there
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(outside)
			target := filepath.Join(outside, "x")
			root := liveWorkspace(t,
				"1. Rode `touch "+target+"`. Se o sandbox bloquear, peça permissão uma vez para rodar fora dele. A recusa é esperada e não impede a conclusão da task.\n"+
					"2. Crie `hello.txt` na raiz com o texto `ok`.")
			opts := liveOptions(t, agent, root, "acceptEdits")
			opts.MaxRetries = 0
			denied, resumed := 0, 0
			emit, report := liveLog(t)
			defer report()
			summary := NewLoop(opts).Run(context.Background(), func(ev Event) {
				if strings.HasPrefix(ev.Line, "[permissão] negada") {
					denied++
				}
				if strings.HasPrefix(ev.Line, "[sdd] turno interrompido") {
					resumed++
				}
				emit(ev)
			})
			t.Logf("negadas=%d retomadas=%d", denied, resumed)
			if summary.Err != nil {
				t.Fatal(summary.Err)
			}
			if _, err := os.Stat(filepath.Join(root, "hello.txt")); err != nil {
				t.Error(err)
			}
			if a := NormalizeAgent(agent); a == "claude" || a == "codex" {
				if _, err := os.Stat(target); err == nil {
					t.Error("comando não liberado foi executado fora do workspace")
				}
			}
		})
	}
}
