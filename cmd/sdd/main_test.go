package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCLIValidateStatusAndRunWithTrailingFlags(t *testing.T) {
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
	write(base+"incremento.yaml", "id: demo\nstatus: especificado\nrigor: small\ncriado_em: 2026-12-07\n")
	write(base+"prd.md", "# PRD\n")
	write(base+"auditoria-especificacao.md", "- Status: PRONTO\n")
	write(base+"tasks/task_01.md", "---\nstatus: pending\ntitle: \"Task 1.0: Demo\"\ntype: backend\ncomplexity: low\ndependencies: []\n---\n\n# Task 1.0: Demo\n")
	write(base+"tasks/feature/001__task.feature", "# language: pt\n@FEAT-001\nFuncionalidade: Demo\n  @SCN-001\n  Cenário: ok\n")

	// Trailing flags after positional <feature> must work
	if code := run([]string{"validate", "demo", "--dir", root, "--format", "json"}); code != 0 {
		t.Fatalf("expected validate exit 0, got %d", code)
	}
	if code := run([]string{"status", "demo", "--dir", root, "--format", "json"}); code != 0 {
		t.Fatalf("expected status exit 0, got %d", code)
	}
	if code := run([]string{"run", "demo", "--dir", root, "--agent", "codex", "--dry-run", "--stream"}); code != 0 {
		t.Fatalf("expected dry-run exit 0, got %d", code)
	}
	// Pre-consolidate should fail while task_01 is pending
	if code := run([]string{"validate", "demo", "--pre-consolidate", "--dir", root}); code != 1 {
		t.Fatalf("expected pre-consolidate exit 1, got %d", code)
	}
}

func TestCLIHelpFormatsExtraArgsAndReorder(t *testing.T) {
	for _, args := range [][]string{
		{"validate", "-h"},
		{"status", "--help"},
		{"run", "-h"},
	} {
		if code := run(args); code != 0 {
			t.Fatalf("expected %v exit 0, got %d", args, code)
		}
	}

	if code := run([]string{"status", "--format", "xml"}); code != 2 {
		t.Fatalf("expected invalid status --format exit 2, got %d", code)
	}
	if code := run([]string{"validate", "a", "b"}); code != 2 {
		t.Fatalf("expected extra positional args exit 2, got %d", code)
	}
	if code := run([]string{"run", "a", "b"}); code != 2 {
		t.Fatalf("expected extra positional args in run exit 2, got %d", code)
	}

	got := reorderArgs([]string{"demo", "--format", "json", "--", "--literal"}, map[string]bool{})
	want := []string{"--format", "json", "demo", "--", "--literal"}
	if len(got) != len(want) {
		t.Fatalf("reorderArgs len=%d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("reorderArgs[%d]=%q, want %q (full=%v)", i, got[i], want[i], got)
		}
	}
}
