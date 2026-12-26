package increment

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cezaraf/sdd-template/internal/config"
)

func writeFixture(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func buildValidIncrement(t *testing.T, root, feature, rigor string) {
	t.Helper()
	base := "sdd/incrementos/" + feature + "/"
	writeFixture(t, root, base+"incremento.yaml",
		"id: "+feature+"\nstatus: especificado\nrigor: "+rigor+"\ncriado_em: 2026-12-07\n")
	writeFixture(t, root, base+"prd.md", "# PRD\n")
	if rigor == "medium" || rigor == "large" {
		writeFixture(t, root, base+"techspec.md", "# TechSpec\n")
	}
	writeFixture(t, root, base+"tasks/task_01.md", `---
status: pending
title: "Task 1.0: Criar API"
type: backend
complexity: low
dependencies: []
---

# Task 1.0: Criar API
`)
	writeFixture(t, root, base+"tasks/task_02.md", `---
status: pending
title: "Task 2.0: Criar Tela"
type: frontend
complexity: medium
dependencies:
  - task_01
---

# Task 2.0: Criar Tela
`)
	writeFixture(t, root, base+"tasks/feature/001__task.feature", `# language: pt

@FEAT-001
Funcionalidade: Filtro
  @SCN-001
  Cenário: Happy path
    Dado estado
    Quando ação
    Então resultado
`)
	writeFixture(t, root, base+"tasks/feature/002__task.feature", `# language: pt

@FEAT-001
Funcionalidade: Tela
  @SCN-002
  Cenário: Edge case
    Dado estado
    Quando ação
    Então resultado
`)
}

func TestParseStatusFromTextTable(t *testing.T) {
	cases := []struct {
		name string
		text string
		want string
	}{
		{"plain", "Status: PRONTO\n", "PRONTO"},
		{"bullet", "- Status: APROVADO\n", "APROVADO"},
		{"bold key", "**Status:** PRONTO\n", "PRONTO"},
		{"bullet bold key", "- **Status:** PRECISA_AJUSTES\n", "PRECISA_AJUSTES"},
		{"backtick value", "- Status: `APROVADO`\n", "APROVADO"},
		{"bold value", "Status: **BLOQUEADO**\n", "BLOQUEADO"},
		{"reject unfilled template", "- Status: PRONTO / PRECISA_AJUSTES / BLOQUEADO\n", ""},
		{"reject unfilled qa template", "- Status: APROVADO / REPROVADO\n", ""},
		{"reject prose", "- Status: pronto para revisão\n", ""},
		{"reject lowercase", "Status: pronto\n", ""},
		{"bom and crlf", "\ufeff- Status: PRONTO\r\n", "PRONTO"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseStatusFromText(tc.text)
			if got != tc.want {
				t.Fatalf("ParseStatusFromText(%q) = %q, want %q", tc.text, got, tc.want)
			}
		})
	}
}

func TestValidateHappyPath(t *testing.T) {
	root := t.TempDir()
	buildValidIncrement(t, root, "demo", "medium")

	rep, err := Validate(root, "demo", config.Default(), ValidateOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !rep.OK {
		t.Fatalf("expected valid report, got issues: %+v", rep.Issues)
	}
	if rep.IncrementDir != "sdd/incrementos/demo" {
		t.Fatalf("expected relative increment_dir, got %q", rep.IncrementDir)
	}
}

func TestValidateRejectsPathTraversalSlug(t *testing.T) {
	root := t.TempDir()
	if _, err := Validate(root, "../escape", config.Default(), ValidateOptions{}); err == nil {
		t.Fatal("expected error for path traversal slug")
	}
}

func TestValidateDetectsH1MismatchCycleDuplicateSCNAndMissingTechSpec(t *testing.T) {
	root := t.TempDir()
	buildValidIncrement(t, root, "broken", "medium")
	base := "sdd/incrementos/broken/"

	_ = os.Remove(filepath.Join(root, base, "techspec.md"))

	writeFixture(t, root, base+"tasks/task_01.md", `---
status: pending
title: "Task 1.0: Errado"
type: backend
complexity: low
domain: legacy
dependencies:
  - task_02
---

# Task 1.0: Diferente
`)

	writeFixture(t, root, base+"tasks/feature/002__task.feature", `# language: pt
@FEAT-001
Funcionalidade: Dup
  # @SCN-999 em comentário não deve contar
  @SCN-001
  Cenário: Dup
`)

	rep, err := Validate(root, "broken", config.Default(), ValidateOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep.OK {
		t.Fatal("expected validation failure")
	}

	wantFields := map[string]bool{
		"techspec":      false,
		"title_h1_sync": false,
		"domain":        false,
		"dependencies":  false,
		"scenarios":     false,
	}
	for _, iss := range rep.Issues {
		if _, ok := wantFields[iss.Field]; ok {
			wantFields[iss.Field] = true
		}
	}
	for f, seen := range wantFields {
		if !seen {
			t.Errorf("expected issue for field %q, got issues: %+v", f, rep.Issues)
		}
	}
}

func TestValidatePreConsolidateChecksQAPerTaskReviewIssuesAndBugs(t *testing.T) {
	root := t.TempDir()
	buildValidIncrement(t, root, "close-me", "small")
	base := "sdd/incrementos/close-me/"

	writeFixture(t, root, base+"tasks/task_01.md", "---\nstatus: completed\ntitle: \"Task 1.0: Criar API\"\ntype: backend\ncomplexity: low\ndependencies: []\n---\n\n# Task 1.0: Criar API\n")
	writeFixture(t, root, base+"tasks/task_02.md", "---\nstatus: completed\ntitle: \"Task 2.0: Criar Tela\"\ntype: frontend\ncomplexity: medium\ndependencies:\n  - task_01\n---\n\n# Task 2.0: Criar Tela\n")
	writeFixture(t, root, base+"auditoria-especificacao.md", "# Auditoria\n- **Status:** PRONTO\n")
	writeFixture(t, root, base+"qa/task_01-qa-report.md", "# QA\n- Status: APROVADO\n")
	// Missing qa/task_02-qa-report.md!
	writeFixture(t, root, base+"reviews/issue_001.md", "---\nstatus: open\nseverity: P1\n---\n# Issue\n")
	writeFixture(t, root, base+"bugs.md", "## BUG-001 — Crash\n- Severidade: P0\n- Status: Aberto\n")
	writeFixture(t, root, base+"impacto-contratual/tarefas/contrato.md", "# Impacto\nLatência [A CONFIRMAR]\n")

	rep, err := Validate(root, "close-me", config.Default(), ValidateOptions{PreConsolidate: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep.OK {
		t.Fatal("expected pre-consolidate failure")
	}

	want := map[string]bool{"qa": false, "review_issue": false, "bugs": false, "impacto-contratual": false}
	for _, iss := range rep.Issues {
		if _, ok := want[iss.Field]; ok {
			want[iss.Field] = true
		}
	}
	for k, seen := range want {
		if !seen {
			t.Errorf("expected pre-consolidate issue %q, got %+v", k, rep.Issues)
		}
	}

	// Resolve all blockers -> must pass.
	writeFixture(t, root, base+"qa/task_02-qa-report.md", "# QA\n- Status: APROVADO\n")
	writeFixture(t, root, base+"reviews/issue_001.md", "---\nstatus: fixed\nseverity: P1\n---\n# Issue\n")
	writeFixture(t, root, base+"bugs.md", "## BUG-001 — Crash\n- Severidade: P0\n- Status: Corrigido\n")
	writeFixture(t, root, base+"impacto-contratual/tarefas/contrato.md", "# Impacto\nLatência < 200ms\n")

	rep, err = Validate(root, "close-me", config.Default(), ValidateOptions{PreConsolidate: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !rep.OK {
		t.Fatalf("expected clean pre-consolidate, got %+v", rep.Issues)
	}

	// Bold/Markdown variants of Severidade and Status in bugs.md must still block when open.
	boldCases := []struct {
		name string
		body string
	}{
		{"bold_colon_inside", "## BUG-002 — Falha\n- **Severidade:** P0\n- **Status:** Aberto\n"},
		{"bold_both", "## BUG-005 — Falha\n- **Severidade:** **P0**\n- **Status:** **Aberto**\n"},
		{"bold_colon_outside", "## BUG-003 — Falha\n- **Severidade**: P0\n- **Status**: Aberto\n"},
		{"bold_value", "## BUG-004 — Falha\n- Severidade: **P0**\n- Status: **Aberto**\n"},
	}
	for _, tc := range boldCases {
		t.Run(tc.name, func(t *testing.T) {
			writeFixture(t, root, base+"bugs.md", tc.body)
			r, err := Validate(root, "close-me", config.Default(), ValidateOptions{PreConsolidate: true})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if r.OK {
				t.Fatalf("expected open P0 bug in %s to block pre-consolidate", tc.name)
			}
		})
	}
	// Bold resolved status must unblock.
	writeFixture(t, root, base+"bugs.md", "## BUG-002 — Falha\n- **Severidade:** P0\n- **Status:** **Corrigido**\n")
	rep, err = Validate(root, "close-me", config.Default(), ValidateOptions{PreConsolidate: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !rep.OK {
		t.Fatalf("expected bold Corrigido bug to pass pre-consolidate, got %+v", rep.Issues)
	}
}

func TestParseFeatureCommentsAndManualOnlyAfterSCN(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "001__task.feature")
	content := `# language: pt
@FEAT-001
Funcionalidade: Teste
  # @SCN-999 comentado
  @SCN-001
  @MANUAL-ONLY
  Cenário: Manual
`
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	ff, err := ParseFeatureFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(ff.Scenarios) != 1 || ff.Scenarios[0].ID != "SCN-001" || !ff.Scenarios[0].ManualOnly {
		t.Fatalf("unexpected scenarios: %+v", ff.Scenarios)
	}
}

func TestTopologicalOrderAndNextEligible(t *testing.T) {
	tasks := []Task{
		{ID: "task_02", Status: "pending", Dependencies: []string{"task_01"}},
		{ID: "task_01", Status: "in_progress"},
		{ID: "task_03", Status: "pending", Dependencies: []string{"task_02"}},
	}
	ordered, err := TopologicalOrder(tasks)
	if err != nil {
		t.Fatalf("TopologicalOrder error: %v", err)
	}
	if ordered[0].ID != "task_01" || ordered[1].ID != "task_02" || ordered[2].ID != "task_03" {
		t.Fatalf("unexpected order: %+v", ordered)
	}
	next, ok := NextEligible(ordered)
	if !ok || next.ID != "task_01" {
		t.Fatalf("expected in_progress task_01 eligible, got %v (%v)", next, ok)
	}
	if strings.Contains(next.ID, "..") {
		t.Fatal("unexpected")
	}
}

func TestValidateCodeCompleteMetadataCleanBoundaryAndDirty(t *testing.T) {
	root := t.TempDir()
	buildValidIncrement(t, root, "cc-feat", "small")
	base := "sdd/incrementos/cc-feat/"

	// Custom project reference outside cc-* prefix must be accepted when file exists.
	writeFixture(t, root, "sdd/prompts/referencias/dominio-pagamentos.md", "# Pagamentos\n")

	// Clean + normalized paths + scalar produces/file_scope + security_sensitive: yes
	writeFixture(t, root, base+"tasks/task_01.md", `---
status: completed
title: "Task 1.0: Criar API"
type: backend
complexity: medium
dependencies: []
references:
  - referencias/cc-design-rotinas-e-classes.md
  - sdd/prompts/referencias/cc-programacao-defensiva.md
  - cc-programacao-defensiva
  - dominio-pagamentos
produces: "POST /api/pagamentos -> PagamentoDTO"
file_scope:
  - "internal/pagamentos/**"
security_sensitive: yes
---

# Task 1.0: Criar API
`)

	// Portuguese aliases on task_02
	writeFixture(t, root, base+"tasks/task_02.md", `---
status: completed
title: "Task 2.0: Criar Tela"
type: frontend
complexity: low
dependencies:
  - task_01
referencias:
  - cc-fluxo-de-controle
  - cc-qualidade-testes-e-inspecao
produz:
  - "TelaPagamentos"
escopo_arquivos: "web/src/pagamentos/**"
sensivel_seguranca: nao
---

# Task 2.0: Criar Tela
`)

	rep, err := Validate(root, "cc-feat", config.Default(), ValidateOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !rep.OK {
		t.Fatalf("expected valid report with CC metadata, got issues: %+v", rep.Issues)
	}

	t1, err := ParseTaskFile(filepath.Join(root, base+"tasks/task_01.md"))
	if err != nil {
		t.Fatalf("ParseTaskFile error: %v", err)
	}
	if !t1.SecuritySensitive || len(t1.References) != 3 || len(t1.Produces) != 1 || len(t1.FileScope) != 1 {
		t.Fatalf("unexpected normalized task_01 metadata: %+v", t1)
	}

	// Pre-consolidate on rigor: small MUST require review-report.md because task_01 has security_sensitive: true!
	writeFixture(t, root, base+"auditoria-especificacao.md", "- Status: PRONTO\n")
	writeFixture(t, root, base+"qa/task_01-qa-report.md", "- Status: APROVADO\n")
	writeFixture(t, root, base+"qa/task_02-qa-report.md", "- Status: APROVADO\n")

	rep, err = Validate(root, "cc-feat", config.Default(), ValidateOptions{PreConsolidate: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep.OK {
		t.Fatal("expected pre-consolidate to require review-report.md when security_sensitive is true even on small rigor")
	}
	foundSecReview := false
	for _, iss := range rep.Issues {
		if iss.Field == "review" && strings.Contains(iss.Message, "security_sensitive") {
			foundSecReview = true
		}
	}
	if !foundSecReview {
		t.Fatalf("expected security_sensitive review issue, got: %+v", rep.Issues)
	}

	// Adding approved review-report.md unblocks pre-consolidate.
	writeFixture(t, root, base+"reviews/review-report.md", "- Status: APROVADO\n")
	rep, err = Validate(root, "cc-feat", config.Default(), ValidateOptions{PreConsolidate: true})
	if err != nil || !rep.OK {
		t.Fatalf("expected pre-consolidate to pass once review-report is APROVADO, err=%v issues=%+v", err, rep.Issues)
	}

	// Dirty cases: unknown cc-* slug, path traversal, missing cc-programacao-defensiva on security_sensitive, invalid file_scope
	writeFixture(t, root, base+"tasks/task_01.md", `---
status: pending
title: "Task 1.0: Criar API"
type: backend
complexity: medium
dependencies: []
references:
  - cc-modulo-inventado
  - ../escape
file_scope:
  - "/etc/passwd"
  - "internal/../secret"
security_sensitive: true
---

# Task 1.0: Criar API
`)
	rep, err = Validate(root, "cc-feat", config.Default(), ValidateOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep.OK {
		t.Fatal("expected dirty metadata to fail validation")
	}
	refIssues := 0
	scopeIssues := 0
	for _, iss := range rep.Issues {
		switch iss.Field {
		case "references":
			refIssues++
		case "file_scope":
			scopeIssues++
		}
	}
	if refIssues < 3 {
		t.Fatalf("expected >=3 reference issues (unknown slug, traversal, missing defensive), got %d: %+v", refIssues, rep.Issues)
	}
	if scopeIssues != 2 {
		t.Fatalf("expected 2 file_scope issues, got %d: %+v", scopeIssues, rep.Issues)
	}

	// Dirty frontmatter syntax cases: duplicate alias, invalid boolean, scalar references
	dirtyFrontmatters := []struct {
		name string
		yaml string
	}{
		{
			"duplicate_references_alias",
			"---\nstatus: pending\ntitle: \"Task 1.0: X\"\ntype: backend\ndependencies: []\nreferences: [cc-fluxo-de-controle]\nreferencias: [cc-fluxo-de-controle]\n---\n# Task 1.0: X\n",
		},
		{
			"invalid_security_bool",
			"---\nstatus: pending\ntitle: \"Task 1.0: X\"\ntype: backend\ndependencies: []\nsecurity_sensitive: talvez\n---\n# Task 1.0: X\n",
		},
		{
			"scalar_references",
			"---\nstatus: pending\ntitle: \"Task 1.0: X\"\ntype: backend\ndependencies: []\nreferences: cc-fluxo-de-controle\n---\n# Task 1.0: X\n",
		},
	}
	for _, tc := range dirtyFrontmatters {
		t.Run(tc.name, func(t *testing.T) {
			writeFixture(t, root, base+"tasks/task_01.md", tc.yaml)
			r, err := Validate(root, "cc-feat", config.Default(), ValidateOptions{})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if r.OK {
				t.Fatalf("expected %s to fail frontmatter validation", tc.name)
			}
		})
	}
}
