package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cezaraf/sdd-template/internal/increment"
)

func resolvePromptLocation(workspaceRoot, filename string) (displayPath string, externalDir string) {
	candidates := []string{
		filepath.Join(workspaceRoot, "sdd", "prompts", filename),
		filepath.Join(workspaceRoot, filename),
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidates = append(candidates, filepath.Join(home, ".sdd", "prompts", filename))
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			if rel, err := filepath.Rel(workspaceRoot, c); err == nil && !strings.HasPrefix(rel, "..") {
				return filepath.ToSlash(rel), ""
			}
			return filepath.ToSlash(c), filepath.Dir(c)
		}
	}
	return filepath.ToSlash(filepath.Join("sdd", "prompts", filename)), ""
}

func resolveReferenceLocation(workspaceRoot, slug string) string {
	rel := filepath.Join("referencias", slug+".md")
	p, _ := resolvePromptLocation(workspaceRoot, rel)
	return p
}

func resolveCodeStandardsLocation(workspaceRoot string) string {
	for _, rel := range []string{
		filepath.Join("sdd", "code-standards.md"),
		filepath.Join("docs", "code-standards.md"),
	} {
		if fi, err := os.Stat(filepath.Join(workspaceRoot, rel)); err == nil && !fi.IsDir() {
			return filepath.ToSlash(rel)
		}
	}
	return ""
}

// ExternalPromptDirs returns unique directories outside workspaceRoot where canonical prompts live.
func ExternalPromptDirs(workspaceRoot string) []string {
	seen := map[string]struct{}{}
	var dirs []string
	for _, name := range []string{"_comum.md", "06-executar-task.md"} {
		_, ext := resolvePromptLocation(workspaceRoot, name)
		if ext == "" {
			continue
		}
		if _, ok := seen[ext]; !ok {
			seen[ext] = struct{}{}
			dirs = append(dirs, ext)
		}
	}
	return dirs
}

// BuildTaskPrompt generates the fresh-session prompt for a single SDD task.
func BuildTaskPrompt(workspaceRoot, feature string, task increment.Task, attempt int, previousErr string) string {
	comumPath, _ := resolvePromptLocation(workspaceRoot, "_comum.md")
	step06Path, _ := resolvePromptLocation(workspaceRoot, "06-executar-task.md")
	incRel := filepath.ToSlash(filepath.Join("sdd", "incrementos", feature))
	taskRel := filepath.ToSlash(filepath.Join(incRel, "tasks", task.ID+".md"))

	effectiveRefs := append([]string{}, task.References...)
	if task.SecuritySensitive && !slices.Contains(effectiveRefs, "cc-programacao-defensiva") {
		effectiveRefs = append(effectiveRefs, "cc-programacao-defensiva")
	}
	if attempt > 1 && strings.TrimSpace(previousErr) != "" && !slices.Contains(effectiveRefs, "cc-depuracao-cientifica") {
		effectiveRefs = append(effectiveRefs, "cc-depuracao-cientifica")
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Execute a etapa 06 do fluxo SDD exclusivamente para a task `%s` do incremento `%s`.\n\n", task.ID, feature)
	fmt.Fprintf(&b, "1. Leia integralmente `%s` e `%s`.\n", comumPath, step06Path)
	if len(effectiveRefs) > 0 {
		resolved := make([]string, 0, len(effectiveRefs))
		for _, r := range effectiveRefs {
			resolved = append(resolved, "`"+resolveReferenceLocation(workspaceRoot, r)+"`")
		}
		fmt.Fprintf(&b, "2. Carregue e aplique obrigatoriamente os checklists Code Complete desta task: %s.\n", strings.Join(resolved, ", "))
	} else {
		b.WriteString("2. Selecione e leia em `referencias/cc-*.md` (conforme `_comum.md`) os módulos Code Complete pertinentes ao tipo desta task antes de editar código.\n")
	}
	standardsNote := ""
	if csPath := resolveCodeStandardsLocation(workspaceRoot); csPath != "" {
		standardsNote = fmt.Sprintf(", além dos padrões concretos do repositório em `%s`", csPath)
	}
	fmt.Fprintf(&b, "3. Leia o contexto canônico do incremento em `%s/` (incluindo `incremento.yaml`, `brief.md`, `prd.md`, `techspec.md` se existir, `auditoria-especificacao.md`, `impacto-contratual/`, `tasks/INDEX.md`, `%s` e o `.feature` relacionado)%s.\n", incRel, taskRel, standardsNote)
	fmt.Fprintf(&b, "4. Implemente APENAS o escopo de `%s` (%s) seguindo `Stub → Implement → Validate`, preserve o *Test Anchoring* e rode todos os testes/gates aplicáveis do projeto (incluindo fronteiras e *dirty tests*).\n", task.ID, task.Title)
	if len(task.Produces) > 0 {
		fmt.Fprintf(&b, "   - Costura(s) obrigatória(s) a entregar (`produces` — não altere unilateralmente): %s.\n", strings.Join(task.Produces, " ; "))
	}
	if len(task.FileScope) > 0 {
		fmt.Fprintf(&b, "   - Escopo esperado de arquivos (`file_scope`): %s.\n", strings.Join(task.FileScope, ", "))
	}
	if task.SecuritySensitive {
		b.WriteString("   - Task marcada com `security_sensitive: true`: aplique *defense-in-depth* rigoroso mesmo dentro de barricadas.\n")
	}
	fmt.Fprintf(&b, "5. Só após os gates verdes (zero novos warnings): atualize `status: completed` em `%s`, marque a task em `%s/execucao.md` e `%s/tasks/INDEX.md`, e execute `sdd validate %s`.\n", taskRel, incRel, incRel, feature)
	b.WriteString("6. Não execute outras tasks nesta sessão. Não faça commit, push ou PR. Ignore `.sdd-logs/` (logs desta execução).\n")

	if attempt > 1 && strings.TrimSpace(previousErr) != "" {
		fmt.Fprintf(&b, "\n## Correção obrigatória (tentativa %d — Depuração Científica)\n\n", attempt)
		b.WriteString("A tentativa anterior desta task falhou com o diagnóstico abaixo. Aplique `cc-depuracao-cientifica` (`STABILIZE → LOCATE → HYPOTHESIZE → EXPERIMENT → FIX → TEST → SEARCH`): reproduza/inspecione a falha real antes de editar, corrija a causa raiz sem enfraquecer testes (*Test Anchoring*) e verifique padrões irmãos:\n\n")
		b.WriteString("```text\n")
		b.WriteString(strings.TrimSpace(previousErr))
		b.WriteString("\n```\n")
	}

	return b.String()
}

// permissionNotice explains the automatic permission policy. Agents report a
// rejection as "the user refused" and give up on the task unless they know that
// nobody is watching and which commands pass.
func permissionNotice(spec AgentSpec) string {
	mode := normalizePermissionMode(spec.PermissionMode)
	if mode == permBypass || mode == permPlan {
		return ""
	}
	var commands []string
	for _, rule := range spec.AllowedTools {
		rule = strings.TrimSpace(rule)
		if rule == "Bash" {
			commands = []string{"`*`"}
			break
		}
		if pattern, ok := strings.CutPrefix(rule, "Bash("); ok {
			commands = append(commands, "`"+strings.TrimSuffix(pattern, ")")+"`")
		}
	}

	var b strings.Builder
	b.WriteString("\n## Permissões desta sessão\n\n")
	b.WriteString("Esta sessão é autônoma: não há uma pessoa para responder perguntas, e os pedidos de permissão são respondidos por uma política automática. Uma recusa significa que a chamada está fora da política, não que o usuário mandou parar.\n\n")
	if NormalizeAgent(spec.Name) == "claude" {
		// Claude asks before each shell command and has its own file tools.
		b.WriteString("- Leia, busque e edite arquivos do workspace com as ferramentas próprias de arquivo, não com comandos de shell.\n")
		b.WriteString("- Rode um comando por chamada, sem juntar outros com `&&`, `;`, laços ou redirecionamentos: se uma parte não estiver liberada, a chamada inteira é recusada.\n")
	} else {
		// The others run most commands under their own sandbox or settings.
		b.WriteString("- Use suas ferramentas normalmente, inclusive o shell para ler e editar arquivos do workspace.\n")
	}
	if len(commands) > 0 {
		fmt.Fprintf(&b, "- Comandos de shell sempre aprovados quando houver pedido de permissão (`*` = quaisquer argumentos): %s. A lista não define os gates da task: rode só os que se aplicam.\n", strings.Join(commands, ", "))
	}
	b.WriteString("- Se uma chamada com um comando aprovado for recusada, repita só esse comando e continue a task. Não tente contornar a recusa dos demais; se um deles for indispensável, deixe a task pendente e diga qual comando faltou.\n")
	return b.String()
}

const resumePrompt = "A última chamada foi recusada pela política automática de permissões e isso interrompeu o turno. Não foi uma ordem do usuário para parar: continue a mesma task de onde parou, sem insistir nessa chamada. Se ela for indispensável, deixe a task pendente e diga qual comando faltou."
