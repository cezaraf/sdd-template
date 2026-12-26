package increment

type IncrementoMeta struct {
	ID             string   `yaml:"id"`
	Status         string   `yaml:"status"`
	Rigor          string   `yaml:"rigor"`
	CriadoEm       string   `yaml:"criado_em"`
	Responsavel    string   `yaml:"responsavel"`
	Dominios       []string `yaml:"dominios"`
	ContratosLidos []string `yaml:"contratos_lidos"`
}

// KnownCCReferences lists the canonical on-demand Code Complete reference modules
// installed under sdd/prompts/referencias/ (or ~/.sdd/prompts/referencias/).
var KnownCCReferences = []string{
	"cc-prerequisitos-e-arquitetura",
	"cc-design-rotinas-e-classes",
	"cc-dados-variaveis-e-nomes",
	"cc-fluxo-de-controle",
	"cc-programacao-defensiva",
	"cc-pseudocodigo-clareza-e-docs",
	"cc-qualidade-testes-e-inspecao",
	"cc-depuracao-cientifica",
	"cc-refatoracao-segura",
	"cc-performance-e-padroes",
}

type Task struct {
	ID                string   `json:"id"`
	Path              string   `json:"path"`
	Status            string   `json:"status"`
	Title             string   `json:"title"`
	Type              string   `json:"type"`
	Complexity        string   `json:"complexity,omitempty"`
	Dependencies      []string `json:"dependencies,omitempty"`
	References        []string `json:"references,omitempty"`
	Produces          []string `json:"produces,omitempty"`
	FileScope         []string `json:"file_scope,omitempty"`
	SecuritySensitive bool     `json:"security_sensitive,omitempty"`
	FirstH1           string   `json:"-"`
	Body              string   `json:"-"`
	LegacyKeys        []string `json:"-"`
}

type ScenarioRef struct {
	ID         string
	Line       int
	ManualOnly bool
}

type FeatureFile struct {
	Path      string
	HasPtLang bool
	Scenarios []ScenarioRef
}

type Issue struct {
	Path    string `json:"path"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

type Report struct {
	OK              bool    `json:"ok"`
	Feature         string  `json:"feature"`
	IncrementDir    string  `json:"increment_dir"`
	ScannedTasks    int     `json:"scanned_tasks"`
	ScannedFeatures int     `json:"scanned_features"`
	Issues          []Issue `json:"issues"`
}

type GateSummary struct {
	AuditStatus  string            `json:"audit_status"`
	ReviewStatus string            `json:"review_status"`
	QAStatuses   map[string]string `json:"qa_statuses"`
}

type ValidateOptions struct {
	PreConsolidate bool
}
