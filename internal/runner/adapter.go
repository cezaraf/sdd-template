package runner

import (
	"fmt"
	"os/exec"
	"runtime"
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
	Bin  string
	Args []string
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

// Versões fixadas dos adaptadores ACP oficiais, usadas quando o binário do
// adaptador não está no PATH. Um binário instalado globalmente tem precedência.
const (
	claudeACPPackage = "@agentclientprotocol/claude-agent-acp@0.119.2"
	codexACPPackage  = "@agentclientprotocol/codex-acp@2.17.0"
)

var lookPath = exec.LookPath

// npmAdapterCommand prefers an installed adapter binary and falls back to npx.
func npmAdapterCommand(bin, pkg string) CommandSpec {
	if _, err := lookPath(bin); err == nil {
		return CommandSpec{Bin: bin}
	}
	return CommandSpec{Bin: "npx", Args: []string{"-y", pkg}}
}

// BuildCommand returns the command that starts the agent as an ACP server on
// stdio. Prompt, model, effort, mode and extra dirs travel over the protocol.
func BuildCommand(spec AgentSpec) (CommandSpec, error) {
	switch NormalizeAgent(spec.Name) {
	case "claude":
		return npmAdapterCommand("claude-agent-acp", claudeACPPackage), nil

	case "codex":
		return npmAdapterCommand("codex-acp", codexACPPackage), nil

	case "opencode":
		return CommandSpec{Bin: "opencode", Args: []string{"acp"}}, nil

	case "antigravity":
		args := []string{"acp"}
		if normalizePermissionMode(spec.PermissionMode) == permBypass {
			args = append(args, "--dangerously-skip-permissions")
		}
		return CommandSpec{Bin: "agy", Args: args}, nil

	case "custom":
		cmd := strings.TrimSpace(spec.CustomCommand)
		if cmd == "" {
			return CommandSpec{}, fmt.Errorf("agent \"custom\" exige custom_command em sdd/config.toml ou --cmd (comando que inicia um servidor ACP em stdio)")
		}
		if runtime.GOOS == "windows" {
			return CommandSpec{Bin: "cmd", Args: []string{"/C", cmd}}, nil
		}
		return CommandSpec{Bin: "sh", Args: []string{"-c", cmd}}, nil

	default:
		return CommandSpec{}, fmt.Errorf("agente inválido %q (válidos: %s)", spec.Name, strings.Join(SupportedAgents, ", "))
	}
}

// sessionModes lists, in order of preference, the ACP mode ids that implement
// permission_mode for each agent.
func sessionModes(agent, permissionMode string) []string {
	mode := normalizePermissionMode(permissionMode)
	table := map[string]map[string][]string{
		"claude": {
			permAcceptEdits: {"acceptEdits"},
			permAuto:        {"auto", "acceptEdits"},
			permBypass:      {"bypassPermissions"},
			permPlan:        {"plan"},
		},
		"codex": {
			permAcceptEdits: {"workspace-write"},
			permAuto:        {"agent", "workspace-write"},
			permBypass:      {"agent-full-access"},
			permPlan:        {"read-only"},
		},
		"opencode": {
			permAcceptEdits: {"build"},
			permAuto:        {"build"},
			permBypass:      {"build"},
			permPlan:        {"plan"},
		},
		"antigravity": {
			permAcceptEdits: {"accept-edits"},
			permAuto:        {"accept-edits"},
			permBypass:      {"accept-edits"},
			permPlan:        {"plan"},
		},
	}
	return table[NormalizeAgent(agent)][mode]
}

// authHint tells the user how to log in when the agent answers "auth required".
func authHint(agent string) string {
	switch NormalizeAgent(agent) {
	case "claude":
		return "execute `claude` e faça /login"
	case "codex":
		return "execute `codex login`"
	case "opencode":
		return "execute `opencode auth login`"
	case "antigravity":
		return "execute `agy login`"
	default:
		return "autentique o agente antes de usar o sdd run"
	}
}
