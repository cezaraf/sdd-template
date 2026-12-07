package runner

import (
	"fmt"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

var SupportedAgents = []string{"claude", "codex", "opencode", "antigravity", "custom"}

type AgentSpec struct {
	Name           string
	Model          string
	Effort         string
	PermissionMode string
	AllowedTools   []string
	ExtraDirs      []string
	CustomCommand  string
}

type CommandSpec struct {
	Bin      string
	Args     []string
	UseStdin bool
}

func (c CommandSpec) Display() string {
	parts := make([]string, 0, len(c.Args)+1)
	parts = append(parts, shellQuote(c.Bin))
	for _, a := range c.Args {
		parts = append(parts, shellQuote(a))
	}
	return strings.Join(parts, " ")
}

func shellQuote(s string) string {
	if s == "" {
		return `""`
	}
	if !strings.ContainsAny(s, " \t\n\"'\\$`|&;<>()*?") {
		return s
	}
	return strconv.Quote(s)
}

func NormalizeAgent(name string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "agy" {
		return "antigravity"
	}
	return n
}

func BuildCommand(spec AgentSpec, workspaceRoot, prompt string) (CommandSpec, error) {
	agent := NormalizeAgent(spec.Name)
	if !slices.Contains(SupportedAgents, agent) {
		return CommandSpec{}, fmt.Errorf("agente inválido %q (válidos: %s)", spec.Name, strings.Join(SupportedAgents, ", "))
	}

	switch agent {
	case "claude":
		permMode := strings.TrimSpace(spec.PermissionMode)
		if permMode == "" {
			permMode = "acceptEdits"
		}
		args := []string{"-p", "--no-session-persistence", "--permission-mode", permMode}
		if permMode != "bypassPermissions" && len(spec.AllowedTools) > 0 {
			args = append(args, "--allowedTools", strings.Join(spec.AllowedTools, ","))
		}
		for _, dir := range spec.ExtraDirs {
			if strings.TrimSpace(dir) != "" {
				args = append(args, "--add-dir", dir)
			}
		}
		if spec.Model != "" {
			args = append(args, "--model", spec.Model)
		}
		if spec.Effort != "" {
			args = append(args, "--effort", spec.Effort)
		}
		return CommandSpec{Bin: "claude", Args: args, UseStdin: true}, nil

	case "codex":
		args := []string{"exec", "--ephemeral", "-s", "workspace-write"}
		if spec.Model != "" {
			args = append(args, "-m", spec.Model)
		}
		if spec.Effort != "" {
			args = append(args, "-c", "model_reasoning_effort="+spec.Effort)
		}
		if workspaceRoot != "" {
			args = append(args, "-C", workspaceRoot)
		}
		for _, dir := range spec.ExtraDirs {
			if strings.TrimSpace(dir) != "" {
				args = append(args, "--add-dir", dir)
			}
		}
		args = append(args, "-")
		return CommandSpec{Bin: "codex", Args: args, UseStdin: true}, nil

	case "opencode":
		args := []string{"run", "--auto"}
		if spec.Model != "" {
			args = append(args, "--model", spec.Model)
		}
		args = append(args, "--", prompt)
		return CommandSpec{Bin: "opencode", Args: args, UseStdin: false}, nil

	case "antigravity":
		mode := "accept-edits"
		extraBypass := false
		switch strings.ToLower(strings.TrimSpace(spec.PermissionMode)) {
		case "auto":
			mode = "auto"
		case "bypasspermissions", "bypass":
			mode = "auto"
			extraBypass = true
		case "plan":
			mode = "plan"
		}
		args := []string{"-p", "--mode", mode}
		if extraBypass {
			args = append(args, "--dangerously-skip-permissions")
		}
		for _, dir := range spec.ExtraDirs {
			if strings.TrimSpace(dir) != "" {
				args = append(args, "--add-dir", dir)
			}
		}
		if spec.Model != "" {
			args = append(args, "--model", spec.Model)
		}
		if spec.Effort != "" {
			args = append(args, "--effort", spec.Effort)
		}
		return CommandSpec{Bin: "agy", Args: args, UseStdin: true}, nil

	case "custom":
		cmd := strings.TrimSpace(spec.CustomCommand)
		if cmd == "" {
			return CommandSpec{}, fmt.Errorf("agent \"custom\" exige custom_command em sdd/config.toml ou --cmd")
		}
		if runtime.GOOS == "windows" {
			return CommandSpec{Bin: "cmd", Args: []string{"/C", cmd}, UseStdin: true}, nil
		}
		return CommandSpec{Bin: "sh", Args: []string{"-c", cmd}, UseStdin: true}, nil

	default:
		return CommandSpec{}, fmt.Errorf("agente não suportado: %q", spec.Name)
	}
}
