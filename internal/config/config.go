package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

var DefaultTaskTypes = []string{
	"frontend",
	"backend",
	"docs",
	"test",
	"infra",
	"refactor",
	"chore",
	"bugfix",
}

var DefaultAllowedTools = []string{
	"Read",
	"Edit",
	"Write",
	"Glob",
	"Grep",
	"Bash(sdd validate *)",
}

type Defaults struct {
	Agent          string   `toml:"agent"`
	Model          string   `toml:"model"`
	Effort         string   `toml:"effort"`
	PermissionMode string   `toml:"permission_mode"`
	AllowedTools   []string `toml:"allowed_tools"`
	MaxRetries     int      `toml:"max_retries"`
	Timeout        string   `toml:"timeout"`
	CustomCommand  string   `toml:"custom_command"`
}

type TasksConfig struct {
	Types []string `toml:"types"`
}

type Config struct {
	Defaults Defaults    `toml:"defaults"`
	Tasks    TasksConfig `toml:"tasks"`
}

func Default() Config {
	typesCopy := append([]string(nil), DefaultTaskTypes...)
	toolsCopy := append([]string(nil), DefaultAllowedTools...)
	return Config{
		Defaults: Defaults{
			Agent:          "codex",
			Effort:         "high",
			PermissionMode: "acceptEdits",
			AllowedTools:   toolsCopy,
			MaxRetries:     1,
			Timeout:        "30m",
		},
		Tasks: TasksConfig{
			Types: typesCopy,
		},
	}
}

func isSDDRoot(dir string) bool {
	sddDir := filepath.Join(dir, "sdd")
	info, err := os.Stat(sddDir)
	if err != nil || !info.IsDir() {
		return false
	}
	markers := []string{"incrementos", "contratos", "config.toml", "prompts"}
	for _, m := range markers {
		if _, err := os.Stat(filepath.Join(sddDir, m)); err == nil {
			return true
		}
	}
	return false
}

// FindWorkspaceRoot walks upward from startDir looking for a real SDD workspace or .git.
func FindWorkspaceRoot(startDir string) (string, error) {
	if strings.TrimSpace(startDir) == "" {
		var err error
		startDir, err = os.Getwd()
		if err != nil {
			return "", fmt.Errorf("getwd: %w", err)
		}
	}
	abs, err := filepath.Abs(startDir)
	if err != nil {
		return "", fmt.Errorf("abs path: %w", err)
	}

	cur := abs
	for {
		if isSDDRoot(cur) {
			return cur, nil
		}
		if _, err := os.Stat(filepath.Join(cur, ".git")); err == nil {
			return cur, nil
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return abs, nil
		}
		cur = parent
	}
}

// Load reads sdd/config.toml inside workspaceRoot if present, overlaying defaults.
func Load(workspaceRoot string) (Config, error) {
	cfg := Default()
	cfgPath := filepath.Join(workspaceRoot, "sdd", "config.toml")
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("read %s: %w", cfgPath, err)
	}

	var fileCfg struct {
		Defaults struct {
			Agent          *string  `toml:"agent"`
			Model          *string  `toml:"model"`
			Effort         *string  `toml:"effort"`
			PermissionMode *string  `toml:"permission_mode"`
			AllowedTools   []string `toml:"allowed_tools"`
			MaxRetries     *int     `toml:"max_retries"`
			Timeout        *string  `toml:"timeout"`
			CustomCommand  *string  `toml:"custom_command"`
		} `toml:"defaults"`
		Tasks struct {
			Types []string `toml:"types"`
		} `toml:"tasks"`
	}

	md, err := toml.Decode(string(data), &fileCfg)
	if err != nil {
		return cfg, fmt.Errorf("parse %s: %w", cfgPath, err)
	}
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		keys := make([]string, 0, len(undecoded))
		for _, k := range undecoded {
			keys = append(keys, k.String())
		}
		return cfg, fmt.Errorf("chaves desconhecidas em %s: %s", cfgPath, strings.Join(keys, ", "))
	}

	if fileCfg.Defaults.Agent != nil && strings.TrimSpace(*fileCfg.Defaults.Agent) != "" {
		cfg.Defaults.Agent = strings.TrimSpace(*fileCfg.Defaults.Agent)
	}
	if fileCfg.Defaults.Model != nil {
		cfg.Defaults.Model = strings.TrimSpace(*fileCfg.Defaults.Model)
	}
	if fileCfg.Defaults.Effort != nil {
		cfg.Defaults.Effort = strings.TrimSpace(*fileCfg.Defaults.Effort)
	}
	if fileCfg.Defaults.PermissionMode != nil && strings.TrimSpace(*fileCfg.Defaults.PermissionMode) != "" {
		cfg.Defaults.PermissionMode = strings.TrimSpace(*fileCfg.Defaults.PermissionMode)
	}
	if fileCfg.Defaults.AllowedTools != nil {
		cleaned := make([]string, 0, len(fileCfg.Defaults.AllowedTools))
		for _, t := range fileCfg.Defaults.AllowedTools {
			if t = strings.TrimSpace(t); t != "" {
				cleaned = append(cleaned, t)
			}
		}
		cfg.Defaults.AllowedTools = cleaned
	}
	if fileCfg.Defaults.MaxRetries != nil && *fileCfg.Defaults.MaxRetries >= 0 {
		cfg.Defaults.MaxRetries = *fileCfg.Defaults.MaxRetries
	}
	if fileCfg.Defaults.Timeout != nil && strings.TrimSpace(*fileCfg.Defaults.Timeout) != "" {
		cfg.Defaults.Timeout = strings.TrimSpace(*fileCfg.Defaults.Timeout)
	}
	if fileCfg.Defaults.CustomCommand != nil {
		cfg.Defaults.CustomCommand = strings.TrimSpace(*fileCfg.Defaults.CustomCommand)
	}
	if len(fileCfg.Tasks.Types) > 0 {
		cleaned := make([]string, 0, len(fileCfg.Tasks.Types))
		for _, t := range fileCfg.Tasks.Types {
			if t = strings.TrimSpace(t); t != "" {
				cleaned = append(cleaned, t)
			}
		}
		if len(cleaned) > 0 {
			cfg.Tasks.Types = cleaned
		}
	}

	return cfg, nil
}

func (c Config) TimeoutDuration() (time.Duration, error) {
	raw := strings.TrimSpace(c.Defaults.Timeout)
	if raw == "" {
		return 30 * time.Minute, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid timeout %q: %w", raw, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("timeout must be positive (got %q)", raw)
	}
	return d, nil
}
