package increment

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	taskNumRe      = regexp.MustCompile(`^task_(\d+)\.md$`)
	scnTagRe       = regexp.MustCompile(`@SCN-(\d+)`)
	statusLineRe   = regexp.MustCompile("(?m)^[ \\t]*(?:[-*]\\s+)?(?:\\*\\*|__)?[Ss]tatus(?:\\*\\*|__)?[ \\t]*:[ \\t]*(?:\\*\\*|__)?[ \\t]*(?:\\*\\*|__)?`?([A-Z][A-Z_]*)`?[ \\t]*(?:\\*\\*|__)?[ \\t]*$")
	incStatusLineR = regexp.MustCompile(`(?m)^status:[ \t]*\S+`)
	bugHeadingRe   = regexp.MustCompile(`(?m)^##\s+(BUG-\d+)\b`)
	bugSevRe       = regexp.MustCompile(`(?im)^[ \t]*-\s*(?:\*\*|__)?severidade(?:\*\*|__)?[ \t]*:[ \t]*(?:\*\*|__)?[ \t]*(?:\*\*|__|\*)?[ \t]*(P[0-3])(?:\*\*|__|\*)?\b`)
	bugStatusRe    = regexp.MustCompile(`(?im)^[ \t]*-\s*(?:\*\*|__)?status(?:\*\*|__)?[ \t]*:[ \t]*(?:\*\*|__)?[ \t]*(?:\*\*|__|\*)?[ \t]*([^\r\n*_]+?)[ \t]*(?:\*\*|__|\*)?[ \t]*$`)
)

// ParseFrontmatter extracts YAML frontmatter delimited by --- lines.
func ParseFrontmatter(content string) (string, string, error) {
	normalized := strings.TrimPrefix(content, "\ufeff")
	normalized = strings.ReplaceAll(normalized, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" {
		return "", "", errors.New("missing YAML frontmatter delimiter '---' on line 1")
	}
	endIdx := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			endIdx = i
			break
		}
	}
	if endIdx == -1 {
		return "", "", errors.New("unclosed YAML frontmatter delimiter '---'")
	}
	fm := strings.Join(lines[1:endIdx], "\n")
	body := strings.Join(lines[endIdx+1:], "\n")
	return fm, body, nil
}

// ExtractFirstH1 returns the text of the first top-level Markdown heading outside code fences.
func ExtractFirstH1(body string) string {
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	inFence := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if strings.HasPrefix(trimmed, "# ") && !strings.HasPrefix(trimmed, "##") {
			h := strings.TrimSpace(strings.TrimPrefix(trimmed, "# "))
			// Strip optional ATX closing hashes (e.g. "# Title #").
			if idx := strings.LastIndex(h, " #"); idx >= 0 {
				suffix := strings.TrimSpace(h[idx+1:])
				if strings.Trim(suffix, "#") == "" {
					h = strings.TrimSpace(h[:idx])
				}
			}
			return h
		}
	}
	return ""
}

type taskMetaRaw struct {
	Status            string    `yaml:"status"`
	Title             string    `yaml:"title"`
	Type              string    `yaml:"type"`
	Complexity        string    `yaml:"complexity"`
	Dependencies      yaml.Node `yaml:"dependencies"`
	References        yaml.Node `yaml:"references"`
	Referencias       yaml.Node `yaml:"referencias"`
	Produces          yaml.Node `yaml:"produces"`
	Produz            yaml.Node `yaml:"produz"`
	FileScope         yaml.Node `yaml:"file_scope"`
	EscopoArquivos    yaml.Node `yaml:"escopo_arquivos"`
	SecuritySensitive yaml.Node `yaml:"security_sensitive"`
	SensivelSeguranca yaml.Node `yaml:"sensivel_seguranca"`
}

func ParseTaskFile(path string) (Task, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Task{}, fmt.Errorf("read %s: %w", path, err)
	}
	fm, body, err := ParseFrontmatter(string(raw))
	if err != nil {
		return Task{}, err
	}

	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(fm), &doc); err != nil {
		return Task{}, fmt.Errorf("invalid YAML frontmatter: %w", err)
	}

	var meta taskMetaRaw
	if err := doc.Decode(&meta); err != nil {
		return Task{}, fmt.Errorf("decode task frontmatter: %w", err)
	}

	deps, err := decodeDepsNode(meta.Dependencies)
	if err != nil {
		return Task{}, err
	}

	refsNode, err := pickAliasNode(meta.References, meta.Referencias, "references", "referencias")
	if err != nil {
		return Task{}, err
	}
	refs, err := decodeStringOrListNode(refsNode, "references", false)
	if err != nil {
		return Task{}, err
	}

	prodNode, err := pickAliasNode(meta.Produces, meta.Produz, "produces", "produz")
	if err != nil {
		return Task{}, err
	}
	produces, err := decodeStringOrListNode(prodNode, "produces", true)
	if err != nil {
		return Task{}, err
	}

	scopeNode, err := pickAliasNode(meta.FileScope, meta.EscopoArquivos, "file_scope", "escopo_arquivos")
	if err != nil {
		return Task{}, err
	}
	fileScope, err := decodeStringOrListNode(scopeNode, "file_scope", true)
	if err != nil {
		return Task{}, err
	}

	secNode, err := pickAliasNode(meta.SecuritySensitive, meta.SensivelSeguranca, "security_sensitive", "sensivel_seguranca")
	if err != nil {
		return Task{}, err
	}
	secSensitive, err := decodeBoolNode(secNode, "security_sensitive")
	if err != nil {
		return Task{}, err
	}

	id := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	return Task{
		ID:                id,
		Path:              path,
		Status:            strings.TrimSpace(meta.Status),
		Title:             strings.TrimSpace(meta.Title),
		Type:              strings.TrimSpace(meta.Type),
		Complexity:        strings.TrimSpace(meta.Complexity),
		Dependencies:      normalizeDeps(deps),
		References:        normalizeRefs(refs),
		Produces:          normalizeNonEmptyList(produces),
		FileScope:         normalizeNonEmptyList(fileScope),
		SecuritySensitive: secSensitive,
		FirstH1:           ExtractFirstH1(body),
		Body:              body,
		LegacyKeys:        findLegacyKeys(&doc),
	}, nil
}

func pickAliasNode(primary, alias yaml.Node, primaryName, aliasName string) (yaml.Node, error) {
	if primary.Kind != 0 && alias.Kind != 0 {
		return yaml.Node{}, fmt.Errorf("defina apenas %q (evite duplicar com o alias %q)", primaryName, aliasName)
	}
	if primary.Kind != 0 {
		return primary, nil
	}
	return alias, nil
}

func decodeStringOrListNode(node yaml.Node, fieldName string, allowScalarValue bool) ([]string, error) {
	if node.Kind == 0 {
		return nil, nil
	}
	switch node.Kind {
	case yaml.SequenceNode:
		var out []string
		if err := node.Decode(&out); err != nil {
			return nil, fmt.Errorf("%s deve ser uma lista de strings: %w", fieldName, err)
		}
		return out, nil
	case yaml.ScalarNode:
		val := strings.TrimSpace(node.Value)
		if val == "" || strings.EqualFold(val, "none") || strings.EqualFold(val, "nenhuma") || strings.EqualFold(val, "nenhum") || val == "[]" {
			return nil, nil
		}
		if allowScalarValue {
			return []string{val}, nil
		}
		return nil, fmt.Errorf("%s deve ser uma lista YAML (ex.: [cc-programacao-defensiva]), recebeu texto simples %q", fieldName, val)
	default:
		return nil, fmt.Errorf("%s deve ser uma lista YAML de strings", fieldName)
	}
}

func decodeBoolNode(node yaml.Node, fieldName string) (bool, error) {
	if node.Kind == 0 {
		return false, nil
	}
	if node.Kind != yaml.ScalarNode {
		return false, fmt.Errorf("%s deve ser booleano (true/false)", fieldName)
	}
	val := strings.ToLower(strings.TrimSpace(node.Value))
	switch val {
	case "", "false", "no", "nao", "não", "0":
		return false, nil
	case "true", "yes", "sim", "1":
		return true, nil
	default:
		return false, fmt.Errorf("%s deve ser booleano (true/false), recebeu %q", fieldName, node.Value)
	}
}

func normalizeRefs(refs []string) []string {
	if len(refs) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(refs))
	out := make([]string, 0, len(refs))
	for _, r := range refs {
		r = strings.TrimSpace(r)
		if r == "" || strings.EqualFold(r, "none") || strings.EqualFold(r, "nenhuma") || strings.EqualFold(r, "nenhum") {
			continue
		}
		// Preserve path traversal markers untouched so validateTask flags them explicitly.
		if !strings.Contains(r, "..") {
			r = filepath.ToSlash(r)
			r = strings.TrimPrefix(r, "./")
			r = strings.TrimPrefix(r, "sdd/prompts/referencias/")
			r = strings.TrimPrefix(r, "referencias/")
			r = strings.TrimSuffix(r, ".md")
		}
		if _, dup := seen[r]; dup {
			continue
		}
		seen[r] = struct{}{}
		out = append(out, r)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func normalizeNonEmptyList(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, it := range items {
		it = strings.TrimSpace(it)
		if it == "" || strings.EqualFold(it, "none") || strings.EqualFold(it, "nenhuma") || strings.EqualFold(it, "nenhum") {
			continue
		}
		out = append(out, it)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func decodeDepsNode(node yaml.Node) ([]string, error) {
	if node.Kind == 0 {
		return nil, nil
	}
	switch node.Kind {
	case yaml.SequenceNode:
		var out []string
		if err := node.Decode(&out); err != nil {
			return nil, fmt.Errorf("dependencies deve ser uma lista de strings: %w", err)
		}
		return out, nil
	case yaml.ScalarNode:
		val := strings.TrimSpace(node.Value)
		if val == "" || strings.EqualFold(val, "none") || strings.EqualFold(val, "nenhuma") || val == "[]" {
			return nil, nil
		}
		return nil, fmt.Errorf("dependencies deve ser uma lista YAML (ex.: [task_01]), recebeu texto simples %q", val)
	default:
		return nil, errors.New("dependencies deve ser uma lista YAML de IDs de task")
	}
}

func normalizeDeps(deps []string) []string {
	if len(deps) == 0 {
		return nil
	}
	out := make([]string, 0, len(deps))
	for _, d := range deps {
		d = strings.TrimSpace(d)
		d = strings.TrimSuffix(d, ".md")
		if d == "" || strings.EqualFold(d, "none") || strings.EqualFold(d, "nenhuma") {
			continue
		}
		out = append(out, d)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func findLegacyKeys(doc *yaml.Node) []string {
	mapping := doc
	if doc.Kind == yaml.DocumentNode {
		if len(doc.Content) != 1 {
			return nil
		}
		mapping = doc.Content[0]
	}
	if mapping.Kind != yaml.MappingNode {
		return nil
	}
	var legacy []string
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		k := strings.ToLower(strings.TrimSpace(mapping.Content[i].Value))
		if k == "domain" || k == "scope" {
			legacy = append(legacy, k)
		}
	}
	return legacy
}

func ParseIncrementoYAML(path string) (IncrementoMeta, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return IncrementoMeta{}, err
	}
	var meta IncrementoMeta
	if err := yaml.Unmarshal(raw, &meta); err != nil {
		return IncrementoMeta{}, fmt.Errorf("parse %s: %w", path, err)
	}
	meta.ID = strings.TrimSpace(meta.ID)
	meta.Status = strings.TrimSpace(meta.Status)
	meta.Rigor = strings.TrimSpace(meta.Rigor)
	return meta, nil
}

// UpdateIncrementoStatus atomically updates the top-level status field in incremento.yaml.
func UpdateIncrementoStatus(path, newStatus string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	content := string(raw)
	if !incStatusLineR.MatchString(content) {
		return fmt.Errorf("status field not found in %s", path)
	}
	updated := incStatusLineR.ReplaceAllString(content, "status: "+newStatus)

	fi, err := os.Stat(path)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".incremento-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if err := tmp.Chmod(fi.Mode().Perm()); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if _, err := tmp.WriteString(updated); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, path)
}

func ParseFeatureFile(path string) (FeatureFile, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return FeatureFile{}, err
	}
	ff := FeatureFile{Path: path}
	normalized := strings.TrimPrefix(string(raw), "\ufeff")
	lines := strings.Split(strings.ReplaceAll(normalized, "\r\n", "\n"), "\n")

	var pendingIndices []int
	pendingManual := false

	for idx, line := range lines {
		trimmed := strings.TrimSpace(line)
		if idx < 5 && strings.HasPrefix(trimmed, "#") {
			lower := strings.ToLower(strings.ReplaceAll(trimmed, " ", ""))
			if strings.Contains(lower, "language:pt") {
				ff.HasPtLang = true
			}
			continue
		}
		// Ignore comment lines so @SCN-NNN in comments is never counted.
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.Contains(trimmed, "@MANUAL-ONLY") {
			pendingManual = true
			for _, i := range pendingIndices {
				ff.Scenarios[i].ManualOnly = true
			}
		}
		matches := scnTagRe.FindAllStringSubmatch(trimmed, -1)
		for _, m := range matches {
			ff.Scenarios = append(ff.Scenarios, ScenarioRef{
				ID:         "SCN-" + m[1],
				Line:       idx + 1,
				ManualOnly: pendingManual,
			})
			pendingIndices = append(pendingIndices, len(ff.Scenarios)-1)
		}
		if strings.HasPrefix(trimmed, "Cenário") || strings.HasPrefix(trimmed, "Esquema do Cenário") || strings.HasPrefix(trimmed, "Scenario") {
			pendingManual = false
			pendingIndices = nil
		}
	}
	return ff, nil
}

// ParseStatusField extracts a single uppercase status value (e.g. PRONTO, APROVADO, REPROVADO)
// anchored to the end of its line, rejecting unfilled templates like "PRONTO / BLOQUEADO".
func ParseStatusField(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return ParseStatusFromText(string(raw)), nil
}

func ParseStatusFromText(content string) string {
	normalized := strings.TrimPrefix(content, "\ufeff")
	normalized = strings.ReplaceAll(normalized, "\r\n", "\n")
	m := statusLineRe.FindStringSubmatch(normalized)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(m[1])
}

type ReviewIssueMeta struct {
	Status   string `yaml:"status"`
	Severity string `yaml:"severity"`
}

func ParseReviewIssue(path string) (ReviewIssueMeta, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ReviewIssueMeta{}, err
	}
	fm, _, err := ParseFrontmatter(string(raw))
	if err != nil {
		return ReviewIssueMeta{}, err
	}
	var meta ReviewIssueMeta
	if err := yaml.Unmarshal([]byte(fm), &meta); err != nil {
		return ReviewIssueMeta{}, err
	}
	meta.Status = strings.ToLower(strings.TrimSpace(meta.Status))
	meta.Severity = strings.ToUpper(strings.TrimSpace(meta.Severity))
	return meta, nil
}

type BugEntry struct {
	ID       string
	Severity string
	Status   string
}

func ParseBugsFile(path string) ([]BugEntry, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	content := strings.ReplaceAll(string(raw), "\r\n", "\n")
	locs := bugHeadingRe.FindAllStringSubmatchIndex(content, -1)
	if len(locs) == 0 {
		return nil, nil
	}
	entries := make([]BugEntry, 0, len(locs))
	for i, loc := range locs {
		id := content[loc[2]:loc[3]]
		start := loc[1]
		end := len(content)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		section := content[start:end]
		sev := ""
		if sm := bugSevRe.FindStringSubmatch(section); len(sm) >= 2 {
			sev = strings.ToUpper(strings.TrimSpace(sm[1]))
		}
		st := ""
		if stm := bugStatusRe.FindStringSubmatch(section); len(stm) >= 2 {
			st = strings.ToLower(strings.TrimSpace(stm[1]))
		}
		entries = append(entries, BugEntry{ID: id, Severity: sev, Status: st})
	}
	return entries, nil
}

// ListTaskFiles returns sorted task_NN.md paths inside tasksDir.
func ListTaskFiles(tasksDir string) ([]string, error) {
	entries, err := os.ReadDir(tasksDir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if taskNumRe.MatchString(e.Name()) {
			paths = append(paths, filepath.Join(tasksDir, e.Name()))
		}
	}
	sort.Slice(paths, func(i, j int) bool {
		ni := extractTaskNum(filepath.Base(paths[i]))
		nj := extractTaskNum(filepath.Base(paths[j]))
		if ni != nj {
			return ni < nj
		}
		return paths[i] < paths[j]
	})
	return paths, nil
}

func extractTaskNum(name string) int {
	m := taskNumRe.FindStringSubmatch(name)
	if len(m) < 2 {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// LoadTasks loads and parses all task_NN.md files for an increment.
func LoadTasks(incDir string) ([]Task, error) {
	tasksDir := filepath.Join(incDir, "tasks")
	paths, err := ListTaskFiles(tasksDir)
	if err != nil {
		return nil, err
	}
	out := make([]Task, 0, len(paths))
	for _, p := range paths {
		t, err := ParseTaskFile(p)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		out = append(out, t)
	}
	return out, nil
}
