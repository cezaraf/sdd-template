package runner

import (
	"fmt"
	"os"
	"path/filepath"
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

	var b strings.Builder
	fmt.Fprintf(&b, "Execute a etapa 06 do fluxo SDD exclusivamente para a task `%s` do incremento `%s`.\n\n", task.ID, feature)
	fmt.Fprintf(&b, "1. Leia integralmente `%s` e `%s`.\n", comumPath, step06Path)
	fmt.Fprintf(&b, "2. Leia o contexto canônico do incremento em `%s/` (incluindo `incremento.yaml`, `brief.md`, `prd.md`, `techspec.md` se existir, `auditoria-especificacao.md`, `impacto-contratual/`, `tasks/INDEX.md`, `%s` e o `.feature` relacionado).\n", incRel, taskRel)
	fmt.Fprintf(&b, "3. Implemente APENAS o escopo de `%s` (%s), rode todos os testes/gates aplicáveis do projeto.\n", task.ID, task.Title)
	fmt.Fprintf(&b, "4. Só após os gates verdes: atualize `status: completed` em `%s`, marque a task em `%s/execucao.md` e `%s/tasks/INDEX.md`, e execute `sdd validate %s`.\n", taskRel, incRel, incRel, feature)
	b.WriteString("5. Não execute outras tasks nesta sessão. Não faça commit, push ou PR.\n")

	if attempt > 1 && strings.TrimSpace(previousErr) != "" {
		fmt.Fprintf(&b, "\n## Correção obrigatória (tentativa %d)\n\n", attempt)
		b.WriteString("A tentativa anterior desta task falhou com o diagnóstico abaixo. Corrija a causa raiz antes de concluir:\n\n")
		b.WriteString("```text\n")
		b.WriteString(strings.TrimSpace(previousErr))
		b.WriteString("\n```\n")
	}

	return b.String()
}
