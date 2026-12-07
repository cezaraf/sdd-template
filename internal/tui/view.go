package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var (
	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("24")).
			Padding(0, 1)

	paneBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(0, 1)

	paneBorderFocused = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("86")).
				Padding(0, 1)

	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	dimStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	okStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true)
	errStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
	warnStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
	selStyle   = lipgloss.NewStyle().Background(lipgloss.Color("237")).Bold(true)
)

func (m Model) View() string {
	if !m.ready {
		return "Inicializando TUI SDD..."
	}

	leftW, rightW, bodyH := m.layoutDims()
	totalW := m.width
	if totalW <= 0 {
		totalW = 80
	}

	// Header
	doneCount := 0
	for _, t := range m.tasks {
		if t.Status == "completed" {
			doneCount++
		}
	}
	elapsed := time.Since(m.startedAt)
	if m.done && !m.finishedAt.IsZero() {
		elapsed = m.finishedAt.Sub(m.startedAt)
	}

	statusBadge := "EM EXECUÇÃO"
	if m.done {
		switch {
		case m.runErr != nil:
			statusBadge = "FALHOU"
		case m.dryRun:
			statusBadge = "DRY-RUN"
		case m.paused:
			statusBadge = "PAUSADO"
		default:
			statusBadge = "CONCLUÍDO"
		}
	} else if m.loop != nil && m.loop.PauseRequested() {
		statusBadge = "PAUSA APÓS TASK ATUAL"
	}

	headerText := fmt.Sprintf(" SDD Ralph Loop │ %s │ %s │ %d/%d tasks │ %s │ %s ",
		m.feature, m.agentLabel, doneCount, len(m.tasks), formatDuration(elapsed), statusBadge)
	headerText = ansi.Truncate(headerText, max(16, totalW-2), "…")
	header := headerStyle.Width(totalW).Render(headerText)

	leftPane := m.renderQueuePane(leftW, bodyH)
	rightPane := m.renderLogPane(rightW, bodyH)

	var body string
	if m.isCompact() {
		if m.focus == focusQueue {
			body = leftPane
		} else {
			body = rightPane
		}
	} else {
		body = lipgloss.JoinHorizontal(lipgloss.Top, leftPane, " ", rightPane)
	}

	// Footer / Banner
	var footer string
	switch {
	case m.confirmQuit:
		footer = warnStyle.Render("⚠ Pressione q novamente (ou Ctrl+C) para abortar o agente (SIGTERM→SIGKILL), ou Esc para continuar")
	case m.done && m.runErr != nil:
		footer = errStyle.Render(fmt.Sprintf("✗ Execução encerrada com erro: %v", m.runErr)) +
			"  " + dimStyle.Render("(pressione q ou Enter para sair)")
	case m.done && m.dryRun:
		footer = warnStyle.Render("◇ Dry-run concluído (nenhum agente foi executado).") +
			"  " + dimStyle.Render("(pressione q ou Enter para sair)")
	case m.done && m.paused:
		footer = warnStyle.Render(fmt.Sprintf("⏸ Pausado após %d task(s) concluída(s).", m.summary.Completed)) +
			"  " + dimStyle.Render("(pressione q ou Enter para sair)")
	case m.done:
		footer = okStyle.Render(fmt.Sprintf("✓ Todas as tasks concluídas (%d executada(s) em %s).", m.summary.Completed, formatDuration(elapsed))) +
			"  " + dimStyle.Render("(pressione q ou Enter para sair)")
	default:
		footer = dimStyle.Render("↑/↓ navegar/rolar • Tab alternar foco (fila/logs) • f auto-follow • p pausar após task atual • q abortar")
	}
	footer = ansi.Truncate(footer, max(16, totalW), "…")

	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

func (m Model) renderQueuePane(width, bodyH int) string {
	visible := m.visibleQueueItems()
	start := m.queueOffset
	if start > len(m.tasks) {
		start = len(m.tasks)
	}
	end := min(len(m.tasks), start+visible)

	scrollHint := ""
	if start > 0 && end < len(m.tasks) {
		scrollHint = " ▲▼"
	} else if start > 0 {
		scrollHint = " ▲"
	} else if end < len(m.tasks) {
		scrollHint = " ▼"
	}

	var qLines []string
	qLines = append(qLines, titleStyle.Render("Fila de Tasks")+dimStyle.Render(scrollHint))
	qLines = append(qLines, dimStyle.Render(strings.Repeat("─", max(8, width-4))))

	maxTitleW := max(8, width-6)
	for i := start; i < end; i++ {
		ts := m.tasks[i]
		icon := dimStyle.Render("○")
		switch ts.Status {
		case "completed":
			icon = okStyle.Render("✓")
		case "running":
			icon = m.spinner.View()
		case "failed":
			icon = errStyle.Render("✗")
		case "dry-run":
			icon = warnStyle.Render("◇")
		case "blocked":
			icon = warnStyle.Render("!")
		}

		meta := ts.Type
		if ts.Status == "running" && !ts.StartedAt.IsZero() {
			meta = fmt.Sprintf("tent.%d/%d %s", ts.Attempt, ts.MaxAttempts, formatDuration(time.Since(ts.StartedAt)))
		} else if ts.Duration > 0 {
			meta = formatDuration(ts.Duration)
		}

		line := fmt.Sprintf("%s %-8s %s", icon, ts.ID, dimStyle.Render(meta))
		shortTitle := ansi.Truncate(ts.Title, maxTitleW, "…")
		block := line + "\n  " + dimStyle.Render(shortTitle)
		if i == m.selectedIdx {
			block = selStyle.Width(max(10, width-4)).Render(block)
		}
		qLines = append(qLines, block)
	}
	if len(m.tasks) == 0 {
		qLines = append(qLines, dimStyle.Render("(nenhuma task carregada)"))
	}

	style := paneBorder
	if m.focus == focusQueue {
		style = paneBorderFocused
	}
	return style.Width(max(12, width-2)).Height(bodyH).MaxHeight(bodyH + 2).Render(strings.Join(qLines, "\n"))
}

func (m Model) renderLogPane(width, bodyH int) string {
	rightHeader := "Logs"
	if m.selectedIdx >= 0 && m.selectedIdx < len(m.tasks) {
		ts := m.tasks[m.selectedIdx]
		followTag := dimStyle.Render("follow:off")
		if m.follow {
			followTag = okStyle.Render("follow:on")
		}
		shortTitle := ansi.Truncate(ts.Title, max(10, width-26), "…")
		rightHeader = fmt.Sprintf("%s — %s  [%s]", titleStyle.Render(ts.ID), shortTitle, followTag)
	}
	rightContent := rightHeader + "\n" +
		dimStyle.Render(strings.Repeat("─", max(8, width-4))) + "\n" +
		m.viewport.View()

	style := paneBorder
	if m.focus == focusLogs {
		style = paneBorderFocused
	}
	return style.Width(max(12, width-2)).Height(bodyH).MaxHeight(bodyH + 2).Render(rightContent)
}
