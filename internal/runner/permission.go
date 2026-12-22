package runner

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"

	acp "github.com/coder/acp-go-sdk"
)

const (
	permAcceptEdits = "acceptEdits"
	permAuto        = "auto"
	permBypass      = "bypassPermissions"
	permPlan        = "plan"
)

func normalizePermissionMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "auto":
		return permAuto
	case "bypasspermissions", "bypass":
		return permBypass
	case "plan":
		return permPlan
	default:
		return permAcceptEdits
	}
}

// permissionPolicy answers session/request_permission without a human:
//   - bypassPermissions approves everything;
//   - plan rejects everything the agent asks for;
//   - otherwise edits inside the session roots and allowed_tools are approved.
type permissionPolicy struct {
	mode    string
	allowed []string
	roots   []string
}

func newPermissionPolicy(spec AgentSpec, workspaceRoot string) permissionPolicy {
	p := permissionPolicy{mode: normalizePermissionMode(spec.PermissionMode), allowed: spec.AllowedTools}
	for _, root := range append([]string{workspaceRoot}, spec.ExtraDirs...) {
		if strings.TrimSpace(root) != "" {
			p.roots = append(p.roots, resolvePath(root, workspaceRoot))
		}
	}
	return p
}

func (p permissionPolicy) allows(call acp.ToolCallUpdate) bool {
	switch p.mode {
	case permBypass:
		return true
	case permPlan:
		return false
	}

	kind, _ := call.Kind.Value()
	switch kind {
	case acp.ToolKindEdit, acp.ToolKindDelete, acp.ToolKindMove:
		return p.insideRoots(toolCallPaths(call))
	case acp.ToolKindRead:
		return p.hasRule("Read") || p.insideRoots(toolCallPaths(call))
	case acp.ToolKindSearch:
		return p.hasRule("Grep") || p.hasRule("Glob") || p.insideRoots(toolCallPaths(call))
	case acp.ToolKindThink:
		return true
	case acp.ToolKindExecute:
		return p.allowsCommand(toolCallCommand(call))
	case acp.ToolKindFetch:
		if p.hasRule("WebFetch") {
			return true
		}
	}
	name, ok := call.Name.Value()
	// Bash always needs its command checked, whatever kind the agent reports.
	return ok && name != "" && !strings.EqualFold(name, "bash") && p.hasRule(name)
}

func (p permissionPolicy) hasRule(name string) bool {
	for _, rule := range p.allowed {
		if strings.TrimSpace(rule) == name {
			return true
		}
	}
	return false
}

func (p permissionPolicy) insideRoots(paths []string) bool {
	if len(paths) == 0 || len(p.roots) == 0 {
		return false
	}
	for _, path := range paths {
		resolved := resolvePath(path, p.roots[0])
		inside := false
		for _, root := range p.roots {
			rel, err := filepath.Rel(root, resolved)
			if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				continue
			}
			// Writing .git (hooks, config) would escape the workspace policy.
			first, _, _ := strings.Cut(filepath.ToSlash(rel), "/")
			inside = !strings.EqualFold(first, ".git")
			break
		}
		if !inside {
			return false
		}
	}
	return true
}

// allowsCommand requires every segment of a compound command to match a Bash
// rule, so "Bash(go test *)" never approves "go test ./... && rm -rf x".
func (p permissionPolicy) allowsCommand(command string) bool {
	command = strings.TrimSpace(command)
	if command == "" {
		return false
	}
	if p.hasRule("Bash") || p.hasRule("Bash(*)") {
		return true
	}
	segments, ok := splitCommand(command)
	if !ok {
		return false
	}
	for _, seg := range segments {
		if !p.isHarmless(seg) && !p.matchesBashRule(seg) {
			return false
		}
	}
	return true
}

// isHarmless accepts the glue agents add around an allowed command, such as
// `cd dir && go test ./... | tail -20; echo "exit=$?"`. Redirections and
// substitutions were already refused by splitCommand.
func (p permissionPolicy) isHarmless(segment string) bool {
	name, args, _ := strings.Cut(segment, " ")
	switch name {
	case "echo", "printf", "true", "pwd", "which":
		return true
	case "command":
		return strings.HasPrefix(args, "-v ")
	case "cd":
		dir := strings.Trim(strings.TrimSpace(args), `"'`)
		return dir != "" && !strings.ContainsAny(dir, "$~*?") && !strings.HasPrefix(dir, "-") && p.insideRoots([]string{dir})
	case "cat", "head", "tail", "ls", "wc", "grep":
		return p.hasRule("Read")
	}
	return false
}

func (p permissionPolicy) matchesBashRule(command string) bool {
	for _, rule := range p.allowed {
		rule = strings.TrimSpace(rule)
		if !strings.HasPrefix(rule, "Bash(") || !strings.HasSuffix(rule, ")") {
			continue
		}
		pattern := strings.TrimSpace(rule[len("Bash(") : len(rule)-1])
		if prefix, ok := strings.CutSuffix(pattern, ":*"); ok {
			pattern = prefix + " *"
		}
		// "go test *" also matches the command without arguments.
		if prefix, ok := strings.CutSuffix(pattern, " *"); ok && !strings.Contains(prefix, "*") && command == prefix {
			return true
		}
		parts := strings.Split(pattern, "*")
		for i := range parts {
			parts[i] = regexp.QuoteMeta(parts[i])
		}
		re, err := regexp.Compile(`(?s)\A` + strings.Join(parts, ".*") + `\z`)
		if err == nil && re.MatchString(command) {
			return true
		}
	}
	return false
}

// harmlessRedirect matches 2>&1 and redirections to /dev/null.
var harmlessRedirect = regexp.MustCompile(`[12]?>[ \t]*(?:/dev/null|&[12])([\s;|]|$)`)

// splitCommand splits on shell operators outside quotes. ok is false for
// constructs that cannot be checked by prefix: substitutions, redirections to
// files, background jobs and unbalanced quotes.
func splitCommand(command string) (segments []string, ok bool) {
	command = harmlessRedirect.ReplaceAllString(command, " $1")
	var cur strings.Builder
	flush := func() bool {
		seg := strings.TrimSpace(cur.String())
		cur.Reset()
		if seg == "" {
			return false
		}
		segments = append(segments, seg)
		return true
	}
	var quote byte
	for i := 0; i < len(command); i++ {
		c := command[i]
		if quote == '\'' {
			if c == '\'' {
				quote = 0
			}
			cur.WriteByte(c)
			continue
		}
		if c == '`' || (c == '$' && i+1 < len(command) && command[i+1] == '(') {
			return nil, false
		}
		if c == '\\' && i+1 < len(command) {
			cur.WriteByte(c)
			i++
			cur.WriteByte(command[i])
			continue
		}
		if quote == '"' {
			if c == '"' {
				quote = 0
			}
			cur.WriteByte(c)
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
			cur.WriteByte(c)
		case '<', '>', '(', ')':
			return nil, false
		case ';', '\n':
			if !flush() {
				return nil, false
			}
		case '&', '|':
			double := i+1 < len(command) && command[i+1] == c
			if c == '&' && !double {
				return nil, false
			}
			if double {
				i++
			}
			if !flush() {
				return nil, false
			}
		default:
			cur.WriteByte(c)
		}
	}
	if quote != 0 {
		return nil, false
	}
	if strings.TrimSpace(cur.String()) != "" {
		flush()
	}
	return segments, len(segments) > 0
}

func toolCallPaths(call acp.ToolCallUpdate) []string {
	var paths []string
	if locations, ok := call.Locations.Value(); ok {
		for _, loc := range locations {
			paths = append(paths, loc.Path)
		}
	}
	if content, ok := call.Content.Value(); ok {
		for _, c := range content {
			if c.Diff != nil {
				paths = append(paths, c.Diff.Path)
			}
		}
	}
	return paths
}

// toolCallCommand reads the command from rawInput. The title is display text
// and is never used to decide.
func toolCallCommand(call acp.ToolCallUpdate) string {
	raw, ok := call.RawInput.Value()
	if !ok {
		return ""
	}
	var input map[string]json.RawMessage
	if json.Unmarshal(raw, &input) != nil {
		return ""
	}
	for _, key := range []string{"command", "cmd", "CommandLine"} {
		value, ok := input[key]
		if !ok {
			continue
		}
		var text string
		if json.Unmarshal(value, &text) == nil {
			return unwrapShell(text)
		}
		// argv form: only the usual ["bash", "-lc", script] wrapper is unambiguous.
		var argv []string
		if json.Unmarshal(value, &argv) == nil && len(argv) == 3 && (argv[1] == "-c" || argv[1] == "-lc") {
			switch filepath.Base(argv[0]) {
			case "sh", "bash", "zsh":
				return argv[2]
			}
		}
	}
	return ""
}

var shellWrapper = regexp.MustCompile(`^(?:[\w./-]*/)?(?:sh|bash|zsh) -l?c (.+)$`)

// unwrapShell turns `/usr/bin/zsh -lc 'go test ./...'` (Codex) into the script.
// Anything that is not exactly one plainly quoted word is returned untouched,
// and then matches no rule.
func unwrapShell(command string) string {
	command = strings.TrimSpace(command)
	m := shellWrapper.FindStringSubmatch(command)
	if m == nil {
		return command
	}
	word := m[1]
	var script strings.Builder
	var quote byte
	for i := 0; i < len(word); i++ {
		c := word[i]
		switch {
		case quote == '\'':
			if c == '\'' {
				quote = 0
			} else {
				script.WriteByte(c)
			}
		case c == '\\':
			i++
			if i >= len(word) || word[i] == '\n' {
				return command
			}
			if quote == '"' && !strings.ContainsRune("$`\"\\", rune(word[i])) {
				script.WriteByte('\\')
			}
			script.WriteByte(word[i])
		case c == '$' || c == '`':
			return command
		case quote == '"':
			if c == '"' {
				quote = 0
			} else {
				script.WriteByte(c)
			}
		case c == '\'' || c == '"':
			quote = c
		case strings.ContainsRune(" \t\n;&|<>(){}*?[]~#!", rune(c)):
			return command
		default:
			script.WriteByte(c)
		}
	}
	if quote != 0 {
		return command
	}
	return script.String()
}

// resolvePath makes path absolute and resolves symlinks of its deepest
// existing ancestor, so a link inside the workspace cannot point outside it.
func resolvePath(path, base string) string {
	if !filepath.IsAbs(path) {
		path = filepath.Join(base, path)
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	path = filepath.Clean(path)
	rest := ""
	for cur := path; ; {
		if real, err := filepath.EvalSymlinks(cur); err == nil {
			return filepath.Join(real, rest)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return path
		}
		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}

// choosePermission picks the option for the decision. One-off options come
// first, so an answer never leaves a persistent rule in the user's agent.
func choosePermission(options []acp.PermissionOption, allow bool) acp.RequestPermissionOutcome {
	kinds := []acp.PermissionOptionKind{acp.PermissionOptionKindRejectOnce, acp.PermissionOptionKindRejectAlways}
	if allow {
		kinds = []acp.PermissionOptionKind{acp.PermissionOptionKindAllowOnce, acp.PermissionOptionKindAllowAlways}
	}
	// Codex offers two one-off rejections; "cancel" also interrupts the turn.
	interrupt := acp.PermissionOptionId("")
	for _, kind := range kinds {
		for _, opt := range options {
			if opt.Kind != kind {
				continue
			}
			if !allow && opt.OptionId == "cancel" {
				interrupt = opt.OptionId
				continue
			}
			return acp.NewRequestPermissionOutcomeSelected(opt.OptionId)
		}
		if interrupt != "" {
			return acp.NewRequestPermissionOutcomeSelected(interrupt)
		}
	}
	return acp.NewRequestPermissionOutcomeCancelled()
}
