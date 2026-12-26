package increment

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/cezaraf/sdd-template/internal/config"
)

var (
	validIncrementStatuses = []string{"proposto", "especificado", "em_execucao", "consolidado", "bloqueado"}
	validRigors            = []string{"small", "medium", "large"}
	validTaskStatuses      = []string{"pending", "in_progress", "completed", "blocked"}
	validTaskComplexities  = []string{"low", "medium", "high", "critical"}
	forbiddenMarkers       = []string{"[A CONFIRMAR]", "[CONFLITO]", "[AMBIGUIDADE]"}
)

func ValidateFeatureSlug(feature string) error {
	f := strings.TrimSpace(feature)
	if f == "" || f == "." || f == ".." || strings.ContainsAny(f, `/\`) {
		return fmt.Errorf("slug de incremento inválido: %q", feature)
	}
	return nil
}

func IncrementDir(workspaceRoot, feature string) string {
	return filepath.Join(workspaceRoot, "sdd", "incrementos", feature)
}

func Validate(workspaceRoot, feature string, cfg config.Config, opts ValidateOptions) (Report, error) {
	if err := ValidateFeatureSlug(feature); err != nil {
		return Report{}, err
	}
	incDir := IncrementDir(workspaceRoot, feature)
	report := Report{
		Feature:      feature,
		IncrementDir: relPath(workspaceRoot, incDir),
		Issues:       []Issue{},
	}

	info, err := os.Stat(incDir)
	if err != nil {
		return report, fmt.Errorf("increment directory %s: %w", incDir, err)
	}
	if !info.IsDir() {
		return report, fmt.Errorf("increment path is not a directory: %s", incDir)
	}

	// 1. Validate incremento.yaml and required artifacts by rigor.
	incYAMLPath := filepath.Join(incDir, "incremento.yaml")
	meta, metaErr := ParseIncrementoYAML(incYAMLPath)
	if metaErr != nil {
		report.Issues = append(report.Issues, Issue{
			Path:    relPath(workspaceRoot, incYAMLPath),
			Field:   "incremento.yaml",
			Message: fmt.Sprintf("invalid or missing incremento.yaml: %v", metaErr),
		})
	} else {
		if meta.ID != feature {
			report.Issues = append(report.Issues, Issue{
				Path:    relPath(workspaceRoot, incYAMLPath),
				Field:   "id",
				Message: fmt.Sprintf("id %q does not match feature slug %q", meta.ID, feature),
			})
		}
		if !slices.Contains(validIncrementStatuses, meta.Status) {
			report.Issues = append(report.Issues, Issue{
				Path:    relPath(workspaceRoot, incYAMLPath),
				Field:   "status",
				Message: fmt.Sprintf("status %q must be one of: %s", meta.Status, strings.Join(validIncrementStatuses, ", ")),
			})
		}
		if !slices.Contains(validRigors, meta.Rigor) {
			report.Issues = append(report.Issues, Issue{
				Path:    relPath(workspaceRoot, incYAMLPath),
				Field:   "rigor",
				Message: fmt.Sprintf("rigor %q must be one of: %s", meta.Rigor, strings.Join(validRigors, ", ")),
			})
		}
		if _, err := os.Stat(filepath.Join(incDir, "prd.md")); err != nil {
			report.Issues = append(report.Issues, Issue{
				Path:    relPath(workspaceRoot, filepath.Join(incDir, "prd.md")),
				Field:   "prd",
				Message: "prd.md is required for every increment",
			})
		}
		if meta.Rigor == "medium" || meta.Rigor == "large" {
			if _, err := os.Stat(filepath.Join(incDir, "techspec.md")); err != nil {
				report.Issues = append(report.Issues, Issue{
					Path:    relPath(workspaceRoot, filepath.Join(incDir, "techspec.md")),
					Field:   "techspec",
					Message: fmt.Sprintf("techspec.md is required for rigor %q", meta.Rigor),
				})
			}
		}
	}

	// 2. Scan and validate tasks/task_NN.md.
	tasksDir := filepath.Join(incDir, "tasks")
	var parsedTasks []Task
	taskPaths, err := ListTaskFiles(tasksDir)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return report, fmt.Errorf("read tasks dir: %w", err)
		}
		report.Issues = append(report.Issues, Issue{
			Path:    relPath(workspaceRoot, tasksDir),
			Field:   "tasks",
			Message: "tasks directory not found",
		})
	} else {
		report.ScannedTasks = len(taskPaths)
		if len(taskPaths) == 0 {
			report.Issues = append(report.Issues, Issue{
				Path:    relPath(workspaceRoot, tasksDir),
				Field:   "tasks",
				Message: "no task_NN.md files found",
			})
		}
		parsedTasks = make([]Task, 0, len(taskPaths))
		existing := make(map[string]struct{}, len(taskPaths))
		for _, p := range taskPaths {
			id := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
			existing[id] = struct{}{}
		}
		for _, p := range taskPaths {
			task, parseErr := ParseTaskFile(p)
			if parseErr != nil {
				report.Issues = append(report.Issues, Issue{
					Path:    relPath(workspaceRoot, p),
					Field:   "frontmatter",
					Message: parseErr.Error(),
				})
				continue
			}
			parsedTasks = append(parsedTasks, task)
			report.Issues = append(report.Issues, validateTask(workspaceRoot, task, cfg.Tasks.Types, existing)...)
		}

		// 3. Detect dependency cycles (DAG) excluding self-loops already reported per task.
		for _, cycle := range findCycles(parsedTasks) {
			report.Issues = append(report.Issues, Issue{
				Path:    relPath(workspaceRoot, tasksDir),
				Field:   "dependencies",
				Message: fmt.Sprintf("dependency cycle detected: %s", strings.Join(cycle, " -> ")),
			})
		}

		// 4. Pre-consolidate checks on tasks.
		if opts.PreConsolidate {
			for _, t := range parsedTasks {
				if t.Status != "completed" {
					report.Issues = append(report.Issues, Issue{
						Path:    relPath(workspaceRoot, t.Path),
						Field:   "status",
						Message: fmt.Sprintf("pre-consolidate requires status \"completed\" (got %q)", t.Status),
					})
				}
			}
		}
	}

	// 5. Validate Gherkin .feature files (language: pt + global @SCN-NNN uniqueness).
	featureDir := filepath.Join(tasksDir, "feature")
	if entries, err := os.ReadDir(featureDir); err == nil {
		scnSeen := make(map[string]string)
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".feature") {
				continue
			}
			fpath := filepath.Join(featureDir, e.Name())
			ff, err := ParseFeatureFile(fpath)
			if err != nil {
				report.Issues = append(report.Issues, Issue{
					Path:    relPath(workspaceRoot, fpath),
					Field:   "feature",
					Message: err.Error(),
				})
				continue
			}
			report.ScannedFeatures++
			if !ff.HasPtLang {
				report.Issues = append(report.Issues, Issue{
					Path:    relPath(workspaceRoot, fpath),
					Field:   "language",
					Message: "missing '# language: pt' header",
				})
			}
			if len(ff.Scenarios) == 0 {
				report.Issues = append(report.Issues, Issue{
					Path:    relPath(workspaceRoot, fpath),
					Field:   "scenarios",
					Message: "no @SCN-NNN scenario tags found",
				})
			}
			for _, s := range ff.Scenarios {
				if prev, dup := scnSeen[s.ID]; dup {
					report.Issues = append(report.Issues, Issue{
						Path:    relPath(workspaceRoot, fpath),
						Field:   "scenarios",
						Message: fmt.Sprintf("duplicate scenario ID @%s (already defined in %s)", s.ID, prev),
					})
				} else {
					scnSeen[s.ID] = relPath(workspaceRoot, fpath)
				}
			}
		}
	}

	// 6. Pre-consolidate gate checks (audit, review, issues P0/P1, QA per task, bugs P0/P1, open markers).
	if opts.PreConsolidate {
		report.Issues = append(report.Issues, validatePreConsolidateGates(workspaceRoot, incDir, meta.Rigor, parsedTasks)...)
	}

	sort.SliceStable(report.Issues, func(i, j int) bool {
		if report.Issues[i].Path != report.Issues[j].Path {
			return report.Issues[i].Path < report.Issues[j].Path
		}
		if report.Issues[i].Field != report.Issues[j].Field {
			return report.Issues[i].Field < report.Issues[j].Field
		}
		return report.Issues[i].Message < report.Issues[j].Message
	})
	report.OK = len(report.Issues) == 0
	return report, nil
}

func validateTask(workspaceRoot string, task Task, allowedTypes []string, existing map[string]struct{}) []Issue {
	var issues []Issue
	rp := relPath(workspaceRoot, task.Path)

	if task.Title == "" {
		issues = append(issues, Issue{Path: rp, Field: "title", Message: "title is required"})
	} else if task.FirstH1 == "" || task.FirstH1 != task.Title {
		issues = append(issues, Issue{
			Path:    rp,
			Field:   "title_h1_sync",
			Message: fmt.Sprintf("title %q must match the first H1 %q", task.Title, task.FirstH1),
		})
	}

	if !slices.Contains(allowedTypes, task.Type) {
		issues = append(issues, Issue{
			Path:    rp,
			Field:   "type",
			Message: fmt.Sprintf("type %q must be one of: %s", task.Type, strings.Join(allowedTypes, ", ")),
		})
	}

	if !slices.Contains(validTaskStatuses, task.Status) {
		issues = append(issues, Issue{
			Path:    rp,
			Field:   "status",
			Message: fmt.Sprintf("status %q must be one of: %s", task.Status, strings.Join(validTaskStatuses, ", ")),
		})
	}

	if task.Complexity != "" && !slices.Contains(validTaskComplexities, task.Complexity) {
		issues = append(issues, Issue{
			Path:    rp,
			Field:   "complexity",
			Message: fmt.Sprintf("complexity %q must be empty or one of: %s", task.Complexity, strings.Join(validTaskComplexities, ", ")),
		})
	}

	var missing []string
	for _, dep := range task.Dependencies {
		if dep == task.ID {
			issues = append(issues, Issue{
				Path:    rp,
				Field:   "dependencies",
				Message: fmt.Sprintf("task %q cannot depend on itself", task.ID),
			})
			continue
		}
		if _, ok := existing[dep]; !ok {
			missing = append(missing, dep)
		}
	}
	if len(missing) > 0 {
		issues = append(issues, Issue{
			Path:    rp,
			Field:   "dependencies",
			Message: fmt.Sprintf("dependencies reference missing tasks: %s", strings.Join(missing, ", ")),
		})
	}

	for _, lk := range task.LegacyKeys {
		issues = append(issues, Issue{
			Path:    rp,
			Field:   lk,
			Message: fmt.Sprintf("legacy frontmatter key %q must be removed", lk),
		})
	}

	for _, ref := range task.References {
		if strings.Contains(ref, "..") || strings.ContainsAny(ref, `/\`) {
			issues = append(issues, Issue{
				Path:    rp,
				Field:   "references",
				Message: fmt.Sprintf("invalid reference slug %q (must be a clean slug without path separators)", ref),
			})
			continue
		}
		if !isValidReference(workspaceRoot, ref) {
			issues = append(issues, Issue{
				Path:    rp,
				Field:   "references",
				Message: fmt.Sprintf("unknown reference %q (valid cc-* modules: %s)", ref, strings.Join(KnownCCReferences, ", ")),
			})
		}
	}

	if task.SecuritySensitive && !slices.Contains(task.References, "cc-programacao-defensiva") {
		issues = append(issues, Issue{
			Path:    rp,
			Field:   "references",
			Message: `security_sensitive: true requires "cc-programacao-defensiva" in references`,
		})
	}

	for _, pattern := range task.FileScope {
		clean := filepath.ToSlash(strings.TrimSpace(pattern))
		if strings.HasPrefix(clean, "/") || slices.Contains(strings.Split(clean, "/"), "..") {
			issues = append(issues, Issue{
				Path:    rp,
				Field:   "file_scope",
				Message: fmt.Sprintf("file_scope pattern %q must be relative to the workspace without '..'", pattern),
			})
		}
	}

	return issues
}

func isValidReference(workspaceRoot, slug string) bool {
	if slices.Contains(KnownCCReferences, slug) {
		return true
	}
	if strings.HasPrefix(slug, "cc-") {
		return false
	}
	candidates := []string{
		filepath.Join(workspaceRoot, "sdd", "prompts", "referencias", slug+".md"),
		filepath.Join(workspaceRoot, "referencias", slug+".md"),
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidates = append(candidates, filepath.Join(home, ".sdd", "prompts", "referencias", slug+".md"))
	}
	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && !fi.IsDir() {
			return true
		}
	}
	return false
}

func validatePreConsolidateGates(workspaceRoot, incDir, rigor string, tasks []Task) []Issue {
	var issues []Issue

	// Audit report must be PRONTO.
	auditPath := filepath.Join(incDir, "auditoria-especificacao.md")
	if st, err := ParseStatusField(auditPath); err != nil {
		issues = append(issues, Issue{
			Path:    relPath(workspaceRoot, auditPath),
			Field:   "audit",
			Message: "auditoria-especificacao.md not found",
		})
	} else if st != "PRONTO" {
		issues = append(issues, Issue{
			Path:    relPath(workspaceRoot, auditPath),
			Field:   "audit",
			Message: fmt.Sprintf("auditoria-especificacao.md must have Status: PRONTO (got %q)", st),
		})
	}

	// Review report must be APROVADO for medium/large, when any task is security_sensitive, and whenever present for small.
	hasSecuritySensitive := false
	for _, t := range tasks {
		if t.SecuritySensitive {
			hasSecuritySensitive = true
			break
		}
	}
	reviewsDir := filepath.Join(incDir, "reviews")
	reviewPath := filepath.Join(reviewsDir, "review-report.md")
	if st, err := ParseStatusField(reviewPath); err != nil {
		if rigor == "medium" || rigor == "large" {
			issues = append(issues, Issue{
				Path:    relPath(workspaceRoot, reviewPath),
				Field:   "review",
				Message: fmt.Sprintf("reviews/review-report.md is required for rigor %q", rigor),
			})
		} else if hasSecuritySensitive {
			issues = append(issues, Issue{
				Path:    relPath(workspaceRoot, reviewPath),
				Field:   "review",
				Message: "reviews/review-report.md is required when any task has security_sensitive: true",
			})
		}
	} else if st != "APROVADO" {
		issues = append(issues, Issue{
			Path:    relPath(workspaceRoot, reviewPath),
			Field:   "review",
			Message: fmt.Sprintf("reviews/review-report.md must have Status: APROVADO (got %q)", st),
		})
	}

	// Review issues: no open P0/P1 issues.
	if entries, err := os.ReadDir(reviewsDir); err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasPrefix(e.Name(), "issue_") || !strings.HasSuffix(e.Name(), ".md") {
				continue
			}
			ip := filepath.Join(reviewsDir, e.Name())
			meta, err := ParseReviewIssue(ip)
			if err != nil {
				issues = append(issues, Issue{
					Path:    relPath(workspaceRoot, ip),
					Field:   "review_issue",
					Message: fmt.Sprintf("invalid review issue frontmatter: %v", err),
				})
				continue
			}
			if meta.Status == "open" && (meta.Severity == "P0" || meta.Severity == "P1") {
				issues = append(issues, Issue{
					Path:    relPath(workspaceRoot, ip),
					Field:   "review_issue",
					Message: fmt.Sprintf("open %s review issue blocks consolidation", meta.Severity),
				})
			}
		}
	}

	// QA reports: every task must have an APROVADO report (and any existing report must be APROVADO).
	qaDir := filepath.Join(incDir, "qa")
	qaStatusByFile := map[string]string{}
	if entries, err := os.ReadDir(qaDir); err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), "-qa-report.md") {
				continue
			}
			qp := filepath.Join(qaDir, e.Name())
			st, _ := ParseStatusField(qp)
			qaStatusByFile[e.Name()] = st
			if st != "APROVADO" {
				issues = append(issues, Issue{
					Path:    relPath(workspaceRoot, qp),
					Field:   "qa",
					Message: fmt.Sprintf("QA report must have Status: APROVADO (got %q)", st),
				})
			}
		}
	}
	if len(tasks) == 0 && len(qaStatusByFile) == 0 {
		issues = append(issues, Issue{
			Path:    relPath(workspaceRoot, qaDir),
			Field:   "qa",
			Message: "no *-qa-report.md found in qa/",
		})
	}
	for _, t := range tasks {
		expectedFile := t.ID + "-qa-report.md"
		if _, ok := qaStatusByFile[expectedFile]; !ok {
			issues = append(issues, Issue{
				Path:    relPath(workspaceRoot, filepath.Join(qaDir, expectedFile)),
				Field:   "qa",
				Message: fmt.Sprintf("missing QA report for %s", t.ID),
			})
		}
	}

	// Bugs: no open P0/P1 bugs in bugs.md.
	bugsPath := filepath.Join(incDir, "bugs.md")
	if bugs, err := ParseBugsFile(bugsPath); err == nil {
		for _, b := range bugs {
			if b.Severity != "P0" && b.Severity != "P1" {
				continue
			}
			closed := strings.HasPrefix(b.Status, "corrigido") ||
				strings.HasPrefix(b.Status, "fechado") ||
				strings.HasPrefix(b.Status, "fora de escopo") ||
				strings.HasPrefix(b.Status, "resolvido") ||
				strings.HasPrefix(b.Status, "fixed") ||
				strings.HasPrefix(b.Status, "closed")
			if !closed {
				issues = append(issues, Issue{
					Path:    relPath(workspaceRoot, bugsPath),
					Field:   "bugs",
					Message: fmt.Sprintf("open %s bug %s (status: %q) blocks consolidation", b.Severity, b.ID, b.Status),
				})
			}
		}
	}

	// No open uncertainty markers in impacto-contratual/.
	impactDir := filepath.Join(incDir, "impacto-contratual")
	_ = filepath.WalkDir(impactDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		content := string(raw)
		for _, marker := range forbiddenMarkers {
			if strings.Contains(content, marker) {
				issues = append(issues, Issue{
					Path:    relPath(workspaceRoot, path),
					Field:   "impacto-contratual",
					Message: fmt.Sprintf("open marker %s found in impacto-contratual (resolve before consolidating)", marker),
				})
			}
		}
		return nil
	})

	return issues
}

func findCycles(tasks []Task) [][]string {
	adj := make(map[string][]string, len(tasks))
	for _, t := range tasks {
		var filtered []string
		for _, d := range t.Dependencies {
			if d != t.ID {
				filtered = append(filtered, d)
			}
		}
		adj[t.ID] = filtered
	}

	const (
		white = 0
		gray  = 1
		black = 2
	)
	color := make(map[string]int, len(tasks))
	var stack []string
	var cycles [][]string
	seenSig := make(map[string]struct{})

	var dfs func(u string)
	dfs = func(u string) {
		color[u] = gray
		stack = append(stack, u)
		for _, v := range adj[u] {
			if _, ok := adj[v]; !ok {
				continue
			}
			if color[v] == gray {
				idx := slices.Index(stack, v)
				if idx >= 0 {
					cycle := append([]string{}, stack[idx:]...)
					cycle = append(cycle, v)
					sig := strings.Join(cycle, "->")
					if _, dup := seenSig[sig]; !dup {
						seenSig[sig] = struct{}{}
						cycles = append(cycles, cycle)
					}
				}
			} else if color[v] == white {
				dfs(v)
			}
		}
		stack = stack[:len(stack)-1]
		color[u] = black
	}

	for _, t := range tasks {
		if color[t.ID] == white {
			dfs(t.ID)
		}
	}
	return cycles
}

// TopologicalOrder orders tasks so every dependency precedes its dependents.
func TopologicalOrder(tasks []Task) ([]Task, error) {
	byID := make(map[string]Task, len(tasks))
	inDeg := make(map[string]int, len(tasks))
	dependents := make(map[string][]string, len(tasks))

	for _, t := range tasks {
		byID[t.ID] = t
		inDeg[t.ID] = 0
	}
	for _, t := range tasks {
		for _, dep := range t.Dependencies {
			if _, ok := byID[dep]; !ok {
				return nil, fmt.Errorf("task %s depends on unknown task %s", t.ID, dep)
			}
			inDeg[t.ID]++
			dependents[dep] = append(dependents[dep], t.ID)
		}
	}

	var queue []string
	for _, t := range tasks {
		if inDeg[t.ID] == 0 {
			queue = append(queue, t.ID)
		}
	}

	order := make([]Task, 0, len(tasks))
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		order = append(order, byID[id])
		for _, next := range dependents[id] {
			inDeg[next]--
			if inDeg[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	if len(order) != len(tasks) {
		return nil, errors.New("dependency cycle prevents topological ordering")
	}
	return order, nil
}

// NextEligible returns the first pending or in_progress task whose dependencies are all completed.
func NextEligible(tasks []Task) (*Task, bool) {
	statusByID := make(map[string]string, len(tasks))
	for _, t := range tasks {
		statusByID[t.ID] = t.Status
	}
	for i := range tasks {
		t := &tasks[i]
		if t.Status != "pending" && t.Status != "in_progress" {
			continue
		}
		ready := true
		for _, dep := range t.Dependencies {
			if statusByID[dep] != "completed" {
				ready = false
				break
			}
		}
		if ready {
			return t, true
		}
	}
	return nil, false
}

// InspectGates reads the current Audit, Review and QA report statuses for an increment.
func InspectGates(incDir string) GateSummary {
	summary := GateSummary{
		AuditStatus:  "AUSENTE",
		ReviewStatus: "AUSENTE",
		QAStatuses:   map[string]string{},
	}
	if st, err := ParseStatusField(filepath.Join(incDir, "auditoria-especificacao.md")); err == nil && st != "" {
		summary.AuditStatus = st
	}
	if st, err := ParseStatusField(filepath.Join(incDir, "reviews", "review-report.md")); err == nil && st != "" {
		summary.ReviewStatus = st
	}
	qaDir := filepath.Join(incDir, "qa")
	if entries, err := os.ReadDir(qaDir); err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), "-qa-report.md") {
				continue
			}
			st, err := ParseStatusField(filepath.Join(qaDir, e.Name()))
			if err != nil || st == "" {
				st = "SEM_STATUS"
			}
			summary.QAStatuses[e.Name()] = st
		}
	}
	return summary
}

func relPath(root, p string) string {
	if rel, err := filepath.Rel(root, p); err == nil {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(p)
}
