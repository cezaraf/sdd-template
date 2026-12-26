package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-isatty"

	"github.com/cezaraf/sdd-template/internal/config"
	"github.com/cezaraf/sdd-template/internal/increment"
	"github.com/cezaraf/sdd-template/internal/runner"
	"github.com/cezaraf/sdd-template/internal/tui"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		printUsage()
		return 2
	}

	switch args[0] {
	case "validate":
		return cmdValidate(args[1:])
	case "status":
		return cmdStatus(args[1:])
	case "run":
		return cmdRun(args[1:])
	case "version", "-v", "--version":
		fmt.Printf("sdd %s\n", version)
		return 0
	case "help", "-h", "--help":
		printUsage()
		return 0
	default:
		fmt.Fprintf(os.Stderr, "erro: subcomando desconhecido %q\n\n", args[0])
		printUsage()
		return 2
	}
}

func printUsage() {
	fmt.Print(`sdd — Validador SDD e Ralph Loop (TUI Bubble Tea)

Uso:
  sdd validate <feature> [--format text|json] [--pre-consolidate] [--dir <path>]
  sdd status [feature] [--format text|json] [--dir <path>]
  sdd run <feature> [flags]
  sdd version

Subcomandos:
  validate   Valida incremento.yaml, frontmatter/H1 das tasks, referências cc-*,
             DAG sem ciclos, cenários @SCN-* únicos e (com --pre-consolidate)
             gates obrigatórios do passo 10.
  status     Mostra progresso, próxima task elegível e estado dos gates.
  run        Executa tasks pendentes em sessões frescas (Ralph Loop) com TUI
             interativa ou --stream, conduzindo claude, codex, opencode ou
             antigravity via ACP (Agent Client Protocol).
`)
}

// reorderArgs moves flags before positional arguments while preserving "--"
// so both "sdd run feat --stream" and "sdd run --stream feat" work seamlessly.
func reorderArgs(args []string, boolFlags map[string]bool) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i:]...)
			break
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
			if strings.Contains(a, "=") {
				continue
			}
			name := strings.TrimLeft(a, "-")
			if !boolFlags[name] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}

func handleParseErr(err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	return 2
}

func cmdValidate(args []string) int {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	format := fs.String("format", "text", "Formato de saída: text ou json")
	preConsolidate := fs.Bool("pre-consolidate", false, "Verifica também gates obrigatórios do fechamento (passo 10)")
	dir := fs.String("dir", "", "Diretório raiz do workspace (default: detecta automaticamente)")
	nameFlag := fs.String("name", "", "Slug do incremento (alternativa ao argumento posicional)")

	if err := fs.Parse(reorderArgs(args, map[string]bool{"pre-consolidate": true, "h": true, "help": true})); err != nil {
		return handleParseErr(err)
	}

	feature := strings.TrimSpace(*nameFlag)
	extraPos := fs.Args()
	if feature == "" && len(extraPos) > 0 {
		feature = strings.TrimSpace(extraPos[0])
		extraPos = extraPos[1:]
	}
	if len(extraPos) > 0 {
		fmt.Fprintf(os.Stderr, "erro: argumentos posicionais extras não esperados: %s\n", strings.Join(extraPos, " "))
		return 2
	}
	if feature == "" {
		fmt.Fprintln(os.Stderr, "erro: informe o slug do incremento: sdd validate <feature>")
		return 2
	}
	if *format != "text" && *format != "json" {
		fmt.Fprintf(os.Stderr, "erro: --format deve ser text ou json (recebido: %q)\n", *format)
		return 2
	}

	root, err := config.FindWorkspaceRoot(*dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao resolver workspace: %v\n", err)
		return 2
	}
	cfg, err := config.Load(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao carregar sdd/config.toml: %v\n", err)
		return 2
	}

	rep, err := increment.Validate(root, feature, cfg, increment.ValidateOptions{
		PreConsolidate: *preConsolidate,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro: %v\n", err)
		return 2
	}

	if *format == "json" {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rep)
	} else if rep.OK {
		mode := ""
		if *preConsolidate {
			mode = " [pre-consolidate]"
		}
		fmt.Printf("all tasks valid (%d tasks, %d features)%s\n", rep.ScannedTasks, rep.ScannedFeatures, mode)
	} else {
		fmt.Printf("validation failed: %d issue(s) found in %s\n", len(rep.Issues), feature)
		for _, iss := range rep.Issues {
			fmt.Printf("  - %s [%s]: %s\n", iss.Path, iss.Field, iss.Message)
		}
	}

	if rep.OK {
		return 0
	}
	return 1
}

type statusFeatureView struct {
	Feature   string                `json:"feature"`
	Status    string                `json:"status"`
	Rigor     string                `json:"rigor"`
	Completed int                   `json:"completed"`
	Total     int                   `json:"total"`
	NextTask  string                `json:"next_task,omitempty"`
	Gates     increment.GateSummary `json:"gates"`
	Tasks     []increment.Task      `json:"tasks,omitempty"`
	Warning   string                `json:"warning,omitempty"`
}

func cmdStatus(args []string) int {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	format := fs.String("format", "text", "Formato de saída: text ou json")
	dir := fs.String("dir", "", "Diretório raiz do workspace")

	if err := fs.Parse(reorderArgs(args, map[string]bool{"h": true, "help": true})); err != nil {
		return handleParseErr(err)
	}
	if *format != "text" && *format != "json" {
		fmt.Fprintf(os.Stderr, "erro: --format deve ser text ou json (recebido: %q)\n", *format)
		return 2
	}
	if fs.NArg() > 1 {
		fmt.Fprintf(os.Stderr, "erro: argumentos posicionais extras não esperados: %s\n", strings.Join(fs.Args()[1:], " "))
		return 2
	}

	root, err := config.FindWorkspaceRoot(*dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro: %v\n", err)
		return 2
	}

	if fs.NArg() == 1 {
		feature := strings.TrimSpace(fs.Arg(0))
		if err := increment.ValidateFeatureSlug(feature); err != nil {
			fmt.Fprintf(os.Stderr, "erro: %v\n", err)
			return 2
		}
		view, err := buildStatusView(root, feature, true)
		if err != nil {
			fmt.Fprintf(os.Stderr, "erro: %v\n", err)
			return 2
		}
		if *format == "json" {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(view)
			return 0
		}
		fmt.Printf("Incremento : %s (%s | rigor: %s)\n", view.Feature, view.Status, view.Rigor)
		fmt.Printf("Progresso  : %d/%d tasks concluídas\n", view.Completed, view.Total)
		if view.NextTask != "" {
			fmt.Printf("Próxima    : %s\n", view.NextTask)
		}
		fmt.Printf("Gates      : Auditoria=%s | Review=%s | QA=%d relatório(s)\n",
			view.Gates.AuditStatus, view.Gates.ReviewStatus, len(view.Gates.QAStatuses))
		if view.Warning != "" {
			fmt.Fprintf(os.Stderr, "aviso      : %s\n", view.Warning)
		}
		fmt.Println("\nTasks:")
		for _, t := range view.Tasks {
			deps := "—"
			if len(t.Dependencies) > 0 {
				deps = strings.Join(t.Dependencies, ",")
			}
			extras := ""
			if t.SecuritySensitive {
				extras += " [sec]"
			}
			if len(t.References) > 0 {
				extras += fmt.Sprintf(" (refs:%d)", len(t.References))
			}
			fmt.Printf("  %-8s [%-11s] %-9s deps:%-12s %s%s\n", t.ID, t.Status, t.Type, deps, t.Title, extras)
		}
		return 0
	}

	incRoot := filepath.Join(root, "sdd", "incrementos")
	entries, err := os.ReadDir(incRoot)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if *format == "json" {
				fmt.Println("[]")
			} else {
				fmt.Println("Nenhum incremento ativo em sdd/incrementos/.")
			}
			return 0
		}
		fmt.Fprintf(os.Stderr, "erro: %v\n", err)
		return 2
	}

	var views []statusFeatureView
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		v, err := buildStatusView(root, e.Name(), false)
		if err != nil {
			fmt.Fprintf(os.Stderr, "aviso: ignorando incremento %q (%v)\n", e.Name(), err)
			continue
		}
		views = append(views, v)
	}
	sort.Slice(views, func(i, j int) bool { return views[i].Feature < views[j].Feature })

	if *format == "json" {
		if views == nil {
			views = []statusFeatureView{}
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(views)
		return 0
	}
	if len(views) == 0 {
		fmt.Println("Nenhum incremento ativo em sdd/incrementos/.")
		return 0
	}
	for _, v := range views {
		next := v.NextTask
		if next == "" {
			next = "—"
		}
		fmt.Printf("%-28s %-13s %-7s %d/%d  audit:%-15s next:%s\n",
			v.Feature, v.Status, v.Rigor, v.Completed, v.Total, v.Gates.AuditStatus, next)
		if v.Warning != "" {
			fmt.Fprintf(os.Stderr, "  aviso (%s): %s\n", v.Feature, v.Warning)
		}
	}
	return 0
}

func buildStatusView(root, feature string, includeTasks bool) (statusFeatureView, error) {
	incDir := increment.IncrementDir(root, feature)
	meta, err := increment.ParseIncrementoYAML(filepath.Join(incDir, "incremento.yaml"))
	if err != nil {
		return statusFeatureView{}, err
	}
	var warning string
	tasks, loadErr := increment.LoadTasks(incDir)
	if loadErr != nil && !errors.Is(loadErr, os.ErrNotExist) {
		warning = fmt.Sprintf("falha ao ler tasks: %v", loadErr)
	}
	if ordered, err := increment.TopologicalOrder(tasks); err == nil {
		tasks = ordered
	} else if warning == "" && len(tasks) > 0 {
		warning = err.Error()
	}
	done := 0
	for _, t := range tasks {
		if t.Status == "completed" {
			done++
		}
	}
	nextID := ""
	if next, ok := increment.NextEligible(tasks); ok {
		nextID = next.ID
	}
	view := statusFeatureView{
		Feature:   feature,
		Status:    meta.Status,
		Rigor:     meta.Rigor,
		Completed: done,
		Total:     len(tasks),
		NextTask:  nextID,
		Gates:     increment.InspectGates(incDir),
		Warning:   warning,
	}
	if includeTasks {
		view.Tasks = tasks
	}
	return view, nil
}

func cmdRun(args []string) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	agentFlag := fs.String("agent", "", "Agente ACP: claude, codex, opencode, antigravity ou custom")
	modelFlag := fs.String("model", "", "Modelo da sessão ACP (um dos valores anunciados pelo agente)")
	effortFlag := fs.String("effort", "", "Esforço de raciocínio (low, medium, high, xhigh, max)")
	permFlag := fs.String("permission-mode", "", "Política de permissão (acceptEdits, auto, bypassPermissions)")
	allowedFlag := fs.String("allowed-tools", "", "Lista separada por vírgula de tools permitidas (ex.: Read,Bash(go test *))")
	cmdFlag := fs.String("cmd", "", "Comando que inicia um servidor ACP em stdio (usado com --agent custom)")
	retriesFlag := fs.Int("max-retries", -1, "Tentativas extras por task em caso de falha")
	timeoutFlag := fs.String("timeout", "", "Timeout por tentativa (ex.: 30m)")
	onlyFlag := fs.String("only", "", "Executar apenas uma task específica (ex.: task_02)")
	streamFlag := fs.Bool("stream", false, "Modo streaming texto (sem TUI)")
	dryRunFlag := fs.Bool("dry-run", false, "Mostra a fila topológica e comandos sem executar")
	skipAuditFlag := fs.Bool("skip-audit-gate", false, "Ignora exigência de auditoria-especificacao.md com Status: PRONTO")
	dirFlag := fs.String("dir", "", "Diretório raiz do workspace")

	if err := fs.Parse(reorderArgs(args, map[string]bool{
		"stream":          true,
		"dry-run":         true,
		"skip-audit-gate": true,
		"h":               true,
		"help":            true,
	})); err != nil {
		return handleParseErr(err)
	}
	if fs.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "erro: informe o slug do incremento: sdd run <feature>")
		return 2
	}
	if fs.NArg() > 1 {
		fmt.Fprintf(os.Stderr, "erro: argumentos posicionais extras não esperados: %s\n", strings.Join(fs.Args()[1:], " "))
		return 2
	}
	feature := strings.TrimSpace(fs.Arg(0))
	if err := increment.ValidateFeatureSlug(feature); err != nil {
		fmt.Fprintf(os.Stderr, "erro: %v\n", err)
		return 2
	}

	root, err := config.FindWorkspaceRoot(*dirFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro: %v\n", err)
		return 2
	}
	cfg, err := config.Load(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao carregar sdd/config.toml: %v\n", err)
		return 2
	}

	agentName := cfg.Defaults.Agent
	if *agentFlag != "" {
		agentName = *agentFlag
	}
	model := cfg.Defaults.Model
	if *modelFlag != "" {
		model = *modelFlag
	}
	effort := cfg.Defaults.Effort
	if *effortFlag != "" {
		effort = *effortFlag
	}
	permMode := cfg.Defaults.PermissionMode
	if *permFlag != "" {
		permMode = *permFlag
	}
	allowedTools := cfg.Defaults.AllowedTools
	if *allowedFlag != "" {
		parts := strings.Split(*allowedFlag, ",")
		allowedTools = make([]string, 0, len(parts))
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != "" {
				allowedTools = append(allowedTools, p)
			}
		}
	}
	customCmd := cfg.Defaults.CustomCommand
	if *cmdFlag != "" {
		customCmd = *cmdFlag
	}
	maxRetries := cfg.Defaults.MaxRetries
	if *retriesFlag >= 0 {
		maxRetries = *retriesFlag
	}
	timeout, err := cfg.TimeoutDuration()
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro: %v\n", err)
		return 2
	}
	if *timeoutFlag != "" {
		timeout, err = time.ParseDuration(*timeoutFlag)
		if err != nil || timeout <= 0 {
			fmt.Fprintf(os.Stderr, "erro: --timeout inválido %q\n", *timeoutFlag)
			return 2
		}
	}

	opts := runner.RunOptions{
		WorkspaceRoot: root,
		Feature:       feature,
		Config:        cfg,
		Agent: runner.AgentSpec{
			Name:           agentName,
			Model:          model,
			Effort:         effort,
			PermissionMode: permMode,
			AllowedTools:   allowedTools,
			CustomCommand:  customCmd,
		},
		MaxRetries:    maxRetries,
		Timeout:       timeout,
		RetryBackoff:  3 * time.Second,
		OnlyTask:      strings.TrimSpace(*onlyFlag),
		DryRun:        *dryRunFlag,
		SkipAuditGate: *skipAuditFlag,
		ClientVersion: version,
	}

	ctx, cancel := signal.NotifyContext(context.Background(), shutdownSignals()...)
	defer cancel()

	loop := runner.NewLoop(opts)
	useTUI := !*streamFlag && isatty.IsTerminal(os.Stdout.Fd()) && isatty.IsTerminal(os.Stdin.Fd())

	if !useTUI {
		return runStream(ctx, loop, feature, agentName)
	}

	agentLabel := runner.NormalizeAgent(agentName)
	if model != "" {
		agentLabel += "/" + model
	} else if effort != "" {
		agentLabel += "/" + effort
	}

	evCh := make(chan runner.Event, 256)
	summaryCh := make(chan runner.RunSummary, 1)
	go func() {
		defer close(evCh)
		summaryCh <- loop.Run(ctx, func(ev runner.Event) {
			select {
			case evCh <- ev:
			case <-ctx.Done():
				// Always deliver terminal event if space allows; never block cancellation.
				if ev.Kind == runner.EventRunFinished {
					select {
					case evCh <- ev:
					default:
					}
				}
			}
		})
	}()

	m := tui.NewModel(feature, agentLabel, *dryRunFlag, loop, cancel, evCh)
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, tuiErr := p.Run()

	// Ensure the child process group is canceled and cleanly reaped before returning.
	cancel()
	drainDone := make(chan struct{})
	go func() {
		for range evCh {
		}
		close(drainDone)
	}()

	var summary runner.RunSummary
	select {
	case summary = <-summaryCh:
	case <-time.After(8 * time.Second):
		fmt.Fprintln(os.Stderr, "aviso: timeout aguardando encerramento do subprocesso")
		return 130
	}
	<-drainDone

	if tuiErr != nil && !errors.Is(tuiErr, tea.ErrInterrupted) {
		fmt.Fprintf(os.Stderr, "erro na TUI: %v\n", tuiErr)
		return 1
	}
	if errors.Is(tuiErr, tea.ErrInterrupted) {
		return 130
	}
	return exitCodeFromSummary(summary)
}

func exitCodeFromSummary(s runner.RunSummary) int {
	if s.Canceled || errors.Is(s.Err, context.Canceled) {
		return 130
	}
	if s.Err != nil {
		return 1
	}
	return 0
}

func runStream(ctx context.Context, loop *runner.Loop, feature, agent string) int {
	fmt.Printf("==> SDD Ralph Loop: %s (agent: %s)\n", feature, runner.NormalizeAgent(agent))
	summary := loop.Run(ctx, func(ev runner.Event) {
		switch ev.Kind {
		case runner.EventQueueReady:
			fmt.Printf("==> Fila carregada: %d task(s)\n", len(ev.Tasks))
		case runner.EventTaskDryRun:
			fmt.Printf("dry [%s] %s\n", ev.TaskID, ev.Line)
		case runner.EventTaskStarted:
			fmt.Printf("\n==> [%s] Iniciando tentativa %d/%d — %s\n", ev.TaskID, ev.Attempt, ev.MaxAttempts, ev.TaskTitle)
			if ev.LogPath != "" {
				fmt.Printf("    log: %s\n", ev.LogPath)
			}
		case runner.EventTaskOutput:
			fmt.Printf("[%s] %s\n", ev.TaskID, ev.Line)
		case runner.EventTaskCompleted:
			fmt.Printf(" ok [%s] Concluída (%s)\n", ev.TaskID, ev.Duration.Round(time.Second))
		case runner.EventTaskFailed:
			fmt.Fprintf(os.Stderr, "err [%s] Tentativa %d falhou: %v\n", ev.TaskID, ev.Attempt, ev.Err)
		case runner.EventPaused:
			fmt.Println("==> Execução pausada.")
		case runner.EventRunFinished:
			if ev.Err != nil {
				fmt.Fprintf(os.Stderr, "\n==> Encerrado com erro: %v\n", ev.Err)
			} else {
				fmt.Printf("\n==> Concluído: %d task(s) executada(s) em %s\n", ev.Completed, ev.Duration.Round(time.Second))
			}
		}
	})
	return exitCodeFromSummary(summary)
}
