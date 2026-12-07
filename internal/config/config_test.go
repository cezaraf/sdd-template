package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadDefaultsWhenMissing(t *testing.T) {
	dir := t.TempDir()
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.Defaults.Agent != "codex" {
		t.Fatalf("expected default agent codex, got %q", cfg.Defaults.Agent)
	}
	if cfg.Defaults.PermissionMode != "acceptEdits" {
		t.Fatalf("expected default permission_mode acceptEdits, got %q", cfg.Defaults.PermissionMode)
	}
	if len(cfg.Tasks.Types) != len(DefaultTaskTypes) {
		t.Fatalf("expected %d default task types, got %d", len(DefaultTaskTypes), len(cfg.Tasks.Types))
	}
	d, err := cfg.TimeoutDuration()
	if err != nil || d != 30*time.Minute {
		t.Fatalf("expected 30m timeout, got %v (err=%v)", d, err)
	}
}

func TestLoadOverridesFromTOML(t *testing.T) {
	dir := t.TempDir()
	sddDir := filepath.Join(dir, "sdd")
	if err := os.MkdirAll(sddDir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := `
[defaults]
agent = "antigravity"
model = "pro"
effort = "xhigh"
permission_mode = "auto"
allowed_tools = ["Read", "Bash(go test *)"]
max_retries = 2
timeout = "15m"

[tasks]
types = ["backend", "frontend"]
`
	if err := os.WriteFile(filepath.Join(sddDir, "config.toml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.Defaults.Agent != "antigravity" || cfg.Defaults.Model != "pro" || cfg.Defaults.Effort != "xhigh" {
		t.Fatalf("unexpected defaults: %+v", cfg.Defaults)
	}
	if cfg.Defaults.PermissionMode != "auto" || len(cfg.Defaults.AllowedTools) != 2 {
		t.Fatalf("unexpected permissions: %+v", cfg.Defaults)
	}
	if cfg.Defaults.MaxRetries != 2 || len(cfg.Tasks.Types) != 2 {
		t.Fatalf("unexpected retries/types: %+v", cfg)
	}
}

func TestLoadRejectsUnknownTOMLKeys(t *testing.T) {
	dir := t.TempDir()
	sddDir := filepath.Join(dir, "sdd")
	if err := os.MkdirAll(sddDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sddDir, "config.toml"), []byte("[defaults]\nunknown_key = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Fatal("expected error for unknown TOML key")
	}
}

func TestFindWorkspaceRootIgnoresNonSDDCodeDirs(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "sdd", "incrementos"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Simulate cmd/sdd/ inside a Go repo — must NOT be mistaken for the workspace root.
	cmdSDD := filepath.Join(root, "cmd", "sdd")
	if err := os.MkdirAll(cmdSDD, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := FindWorkspaceRoot(filepath.Join(root, "cmd"))
	if err != nil {
		t.Fatalf("FindWorkspaceRoot error: %v", err)
	}
	if got != root {
		t.Fatalf("expected root %q, got %q", root, got)
	}
}
