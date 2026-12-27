package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Lake-of-Tears/angler/internal/client"
	"github.com/Lake-of-Tears/angler/internal/ui"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// -----------------------------------------------------------------------------
// Flags for `angler catalog ontology`
// -----------------------------------------------------------------------------

var (
	// get / export / import
	ontFormat                  string
	ontExportFormat            string
	ontOutPath                 string
	ontImportFile              string
	ontImportFormat            string
	ontImportReplace           bool
	ontImportForceOverwriteCrt bool

	// profile
	ontProfileTableIDs       []string
	ontProfileSchemas        []string
	ontProfileBatchSize      int
	ontProfileOnlyUnprofiled bool
	ontProfileDryRun         bool

	// compile / job
	ontCompileTableIDs        []string
	ontCompileNoRelationships bool
	ontCompileSync            bool
	ontCompileWatch           bool
	ontPollInterval           time.Duration

	// settings
	ontSettingsProfiling   bool
	ontSettingsAutoCompile bool
	ontSettingsPIIPatterns []string

	// search
	ontSearchKinds []string
	ontSearchTopK  int

	// table-semantics set
	ontTableDescription   string
	ontTableGrain         string
	ontTablePrimaryKeys   []string
	ontTablePriority      int
	ontTableDeprecated    bool
	ontTableUseInstead    string
	ontTableBusinessRules []string
	ontTableCertify       bool
	ontTableFile          string

	// terms
	ontTermName        string
	ontTermSlug        string
	ontTermDescription string
	ontTermSynonyms    []string
	ontTermSource      string
	ontTermMappings    []string

	// relationships
	ontRelLeft        string
	ontRelRight       string
	ontRelOn          []string
	ontRelCardinality string
	ontRelDescription string
	ontRelVerified    bool
	ontRelDefault     bool

	// metrics
	ontMetricName            string
	ontMetricSlug            string
	ontMetricSQL             string
	ontMetricBaseTable       string
	ontMetricRequiredFilters []string
	ontMetricUnit            string
	ontMetricTags            []string
	ontMetricDescription     string
	ontMetricExampleSQL      string
)

// OntologyProfileFailure captures a single table failure during batched profiling.
type OntologyProfileFailure struct {
	TableID string `json:"table_id"`
	Table   string `json:"table,omitempty"`
	Error   string `json:"error"`
}

// OntologyProfileAggregate aggregates one or more /ontology/profile batches.
type OntologyProfileAggregate struct {
	OK                 bool                                `json:"ok"`
	Catalog            string                              `json:"catalog"`
	DryRun             bool                                `json:"dry_run"`
	TablesTotal        int                                 `json:"tables_total"`
	TablesProfiled     int                                 `json:"tables_profiled"`
	ColumnsProfiled    int                                 `json:"columns_profiled"`
	PIIColumnsRedacted int                                 `json:"pii_columns_redacted"`
	BatchesRun         int                                 `json:"batches_run"`
	Skipped            []client.OntologyProfileSkipped     `json:"skipped,omitempty"`
	FailedTables       []OntologyProfileFailure            `json:"failed_tables,omitempty"`
	Results            []client.OntologyProfileTableResult `json:"results,omitempty"`
	DurationMs         float64                             `json:"duration_ms"`
}

// -----------------------------------------------------------------------------
// Validation & Parsing Helpers
// -----------------------------------------------------------------------------

var (
	validOntologyKinds = map[string]bool{
		"table":        true,
		"term":         true,
		"relationship": true,
		"metric":       true,
	}
	validSearchKinds = map[string]bool{
		"term":   true,
		"metric": true,
		"table":  true,
	}
	validCardinalities = map[string]bool{
		"1:1": true,
		"1:N": true,
		"N:1": true,
		"M:N": true,
	}
)

func validateOntologyKind(kind string) (string, error) {
	k := strings.ToLower(strings.TrimSpace(kind))
	if !validOntologyKinds[k] {
		return "", ui.NewUsageError(fmt.Errorf("invalid ontology kind %q (must be one of: table, term, relationship, metric)", kind))
	}
	return k, nil
}

func validateCardinality(card string) (string, error) {
	c := strings.ToUpper(strings.TrimSpace(card))
	if !validCardinalities[c] {
		return "", ui.NewUsageError(fmt.Errorf("invalid cardinality %q (must be one of: 1:1, 1:N, N:1, M:N)", card))
	}
	return c, nil
}

func validatePriority(prio int) error {
	if prio < 1 || prio > 3 {
		return ui.NewUsageError(fmt.Errorf("invalid priority %d (must be 1, 2, or 3)", prio))
	}
	return nil
}

func parseJoinKeySpecs(specs []string) ([]client.JoinKeySpec, error) {
	if len(specs) == 0 {
		return nil, ui.NewUsageError(fmt.Errorf("at least one --on join key is required (format: col or left_col=right_col)"))
	}
	out := make([]client.JoinKeySpec, 0, len(specs))
	for _, raw := range specs {
		s := strings.TrimSpace(raw)
		if s == "" {
			return nil, ui.NewUsageError(fmt.Errorf("empty --on join key specification"))
		}
		if strings.Contains(s, "=") {
			parts := strings.Split(s, "=")
			if len(parts) != 2 {
				return nil, ui.NewUsageError(fmt.Errorf("invalid --on specification %q (expected col or left_col=right_col)", raw))
			}
			left := strings.TrimSpace(parts[0])
			right := strings.TrimSpace(parts[1])
			if left == "" || right == "" || strings.ContainsAny(left, " \t") || strings.ContainsAny(right, " \t") {
				return nil, ui.NewUsageError(fmt.Errorf("invalid --on specification %q (expected col or left_col=right_col)", raw))
			}
			out = append(out, client.JoinKeySpec{LeftColumn: left, RightColumn: right})
		} else {
			if strings.ContainsAny(s, " \t") {
				return nil, ui.NewUsageError(fmt.Errorf("invalid --on specification %q (expected col or left_col=right_col)", raw))
			}
			out = append(out, client.JoinKeySpec{LeftColumn: s, RightColumn: s})
		}
	}
	return out, nil
}

func parseTermMappings(rawList []string) ([]client.TermMappingInput, error) {
	out := make([]client.TermMappingInput, 0, len(rawList))
	for _, raw := range rawList {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		parts := strings.Split(s, ".")
		switch len(parts) {
		case 1:
			out = append(out, client.TermMappingInput{Table: parts[0]})
		case 2:
			if parts[0] == "" || parts[1] == "" {
				return nil, ui.NewUsageError(fmt.Errorf("invalid --map value %q (expected schema.table or schema.table.column)", raw))
			}
			out = append(out, client.TermMappingInput{Table: parts[0] + "." + parts[1]})
		case 3:
			if parts[0] == "" || parts[1] == "" || parts[2] == "" {
				return nil, ui.NewUsageError(fmt.Errorf("invalid --map value %q (expected schema.table or schema.table.column)", raw))
			}
			out = append(out, client.TermMappingInput{
				Table:      parts[0] + "." + parts[1],
				ColumnName: parts[2],
			})
		default:
			return nil, ui.NewUsageError(fmt.Errorf("invalid --map value %q (expected schema.table or schema.table.column)", raw))
		}
	}
	return out, nil
}

func writeRawStdout(content string) {
	if content == "" {
		return
	}
	if strings.HasSuffix(content, "\n") {
		fmt.Fprint(ui.OutWriter, content)
	} else {
		fmt.Fprintln(ui.OutWriter, content)
	}
}

func truncateText(s string, maxLen int) string {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\n", " ")
	if maxLen <= 0 || len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func formatTimestampShort(ts string) string {
	if strings.TrimSpace(ts) == "" {
		return "—"
	}
	return ts
}

func readFileOrStdin(cmd *cobra.Command, path string) ([]byte, error) {
	if path == "-" {
		data, err := io.ReadAll(cmd.InOrStdin())
		if err != nil {
			return nil, fmt.Errorf("failed to read stdin: %w", err)
		}
		return data, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", path, err)
	}
	return data, nil
}

func detectImportFormat(filePath string, raw []byte) string {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".json":
		return "json"
	case ".yaml", ".yml":
		return "ossie"
	}
	trimmed := strings.TrimSpace(string(raw))
	if strings.HasPrefix(trimmed, "{") {
		return "json"
	}
	return "ossie"
}

func confirmOntologyAction(prompt string) bool {
	if assumeYes || nonInteractive || forceExec || ui.IsNonInteractive() {
		return true
	}
	return confirmAction(prompt)
}

func formatJoinKeysSummary(keys []client.JoinKeySpec) string {
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		if k.Expression != "" {
			parts = append(parts, k.Expression)
		} else if k.LeftColumn != "" && k.RightColumn != "" {
			if k.LeftColumn == k.RightColumn {
				parts = append(parts, k.LeftColumn)
			} else {
				parts = append(parts, fmt.Sprintf("%s=%s", k.LeftColumn, k.RightColumn))
			}
		}
	}
	return strings.Join(parts, ", ")
}

func formatCompileError(err error) error {
	var apiErr *client.OntologyAPIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusServiceUnavailable {
		return fmt.Errorf("%s — configure an LLM provider in workspace settings and ensure auto_compile_enabled is enabled", apiErr.Message)
	}
	return err
}

func renderCompileJobTable(job *client.OntologyCompileJob) {
	fmt.Fprintln(ui.OutWriter, ui.StyleText(ui.TitleStyle, fmt.Sprintf("Ontology Compile Job: %s", job.JobID)))
	if job.CatalogSlug != "" {
		fmt.Fprintf(ui.OutWriter, "  Catalog:                  %s\n", job.CatalogSlug)
	}
	fmt.Fprintf(ui.OutWriter, "  Status:                   %s\n", job.Status)
	fmt.Fprintf(ui.OutWriter, "  Tables:                   %d / %d done (%d certified skipped)\n",
		job.TablesDone, job.TablesTotal, job.TablesSkippedCertified)
	fmt.Fprintf(ui.OutWriter, "  Terms Drafted:            %d\n", job.TermsDrafted)
	fmt.Fprintf(ui.OutWriter, "  Metrics Drafted:          %d\n", job.MetricsDrafted)
	fmt.Fprintf(ui.OutWriter, "  Relationships Verified:   %d (%d rejected)\n",
		job.RelationshipsVerified, job.RelationshipsRejected)
	if job.StartedAt != "" {
		fmt.Fprintf(ui.OutWriter, "  Started At:               %s\n", job.StartedAt)
	}
	if job.FinishedAt != "" {
		fmt.Fprintf(ui.OutWriter, "  Finished At:              %s\n", job.FinishedAt)
	}
	if len(job.Warnings) > 0 {
		fmt.Fprintln(ui.OutWriter, ui.StyleText(ui.WarningStyle, "\nWarnings:"))
		for _, w := range job.Warnings {
			fmt.Fprintf(ui.OutWriter, "  - %s\n", w)
		}
	}
	if job.Error != nil && *job.Error != "" {
		fmt.Fprintf(ui.OutWriter, "\n%s %s\n", ui.StyleText(ui.ErrorStyle, "Error:"), *job.Error)
	}
}

func watchCompileJob(c *client.Client, catalogSlug, jobID string, interval time.Duration) (*client.OntologyCompileJob, error) {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	for {
		job, err := c.GetOntologyCompileJob(catalogSlug, jobID)
		if err != nil {
			return nil, err
		}
		status := strings.ToLower(strings.TrimSpace(job.Status))
		fmt.Fprintf(ui.ErrWriter, "Compile job %s: %s (%d/%d tables)\n", job.JobID, job.Status, job.TablesDone, job.TablesTotal)
		if status == "completed" || status == "failed" {
			return job, nil
		}
		time.Sleep(interval)
	}
}

// -----------------------------------------------------------------------------
// Parent Command: `angler catalog ontology` (alias: `ont`)
// -----------------------------------------------------------------------------

var catalogOntologyCmd = &cobra.Command{
	Use:     "ontology",
	Aliases: []string{"ont"},
	Short:   "Inspect, export, import, profile, compile, search, edit, and certify catalog ontologies (alias: ont)",
	Long: `Manage Lake of Tears Native Semantic & Ontology Layer metadata for a catalog.

Examples:
  angler catalog ontology get tmd_291_dev
  angler catalog ontology get tmd_291_dev --format toon
  angler catalog ontology export tmd_291_dev --format ossie --out ontology.yaml
  angler catalog ontology import tmd_291_dev -f ontology.yaml --replace
  angler catalog ontology profile tmd_291_dev --schema silver --batch-size 5
  angler catalog ontology compile tmd_291_dev --watch
  angler catalog ontology search tmd_291_dev "true labor"
  angler catalog ontology join-paths tmd_291_dev silver.fact_pos_daily_sales silver.fact_labor_shifts
  angler catalog ontology metrics list tmd_291_dev
  angler catalog ontology certify tmd_291_dev metric <metric-id>`,
}

// -----------------------------------------------------------------------------
// 4.1 Overview, Export & Import
// -----------------------------------------------------------------------------

var catalogOntologyGetCmd = &cobra.Command{
	Use:   "get <catalog>",
	Short: "Inspect a catalog's semantic ontology summary or raw format (json, toon, ossie, yaml)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug := args[0]
		c := getClient()

		// Explicit --format takes precedence and prints raw backend rendering directly to stdout.
		if cmd.Flags().Changed("format") {
			fmtLower := strings.ToLower(strings.TrimSpace(ontFormat))
			switch fmtLower {
			case "toon", "ossie", "yaml":
				raw, err := c.GetCatalogOntologyRaw(catalogSlug, fmtLower)
				if err != nil {
					return err
				}
				writeRawStdout(raw)
				return nil
			case "json":
				payload, err := c.GetCatalogOntology(catalogSlug)
				if err != nil {
					return err
				}
				rendered, err := ui.FormatData(ui.FormatJSON, payload)
				if err != nil {
					return err
				}
				fmt.Fprintln(ui.OutWriter, rendered)
				return nil
			default:
				return ui.NewUsageError(fmt.Errorf("invalid --format %q (supported: json, toon, ossie, yaml)", ontFormat))
			}
		}

		// Honor global --toon and --yaml by streaming backend-rendered formats directly to stdout.
		switch ui.GetOutputFormat() {
		case ui.FormatTOON:
			raw, err := c.GetCatalogOntologyRaw(catalogSlug, "toon")
			if err != nil {
				return err
			}
			writeRawStdout(raw)
			return nil
		case ui.FormatYAML:
			raw, err := c.GetCatalogOntologyRaw(catalogSlug, "yaml")
			if err != nil {
				return err
			}
			writeRawStdout(raw)
			return nil
		}

		payload, err := c.GetCatalogOntology(catalogSlug)
		if err != nil {
			return err
		}

		return ui.RenderOutput(payload, func() {
			certifiedTables := make([]client.TableSemanticsResponse, 0)
			profiledDistinctCols := 0
			for _, tbl := range payload.Tables {
				if tbl.CertificationStatus == "certified" {
					certifiedTables = append(certifiedTables, tbl)
				}
				for _, col := range tbl.Columns {
					if len(col.DistinctValues) > 0 {
						profiledDistinctCols++
					}
				}
			}

			fmt.Fprintln(ui.OutWriter, ui.StyleText(ui.TitleStyle, fmt.Sprintf("Catalog Ontology: %s", payload.CatalogSlug)))
			if payload.CatalogName != "" && payload.CatalogName != payload.CatalogSlug {
				fmt.Fprintf(ui.OutWriter, "  Name:               %s\n", payload.CatalogName)
			}
			if payload.AccessLevel != "" {
				fmt.Fprintf(ui.OutWriter, "  Access Level:       %s\n", payload.AccessLevel)
			}
			fmt.Fprintf(ui.OutWriter, "  Last Profiled At:   %s\n", formatTimestampShort(payload.Settings.LastProfiledAt))
			fmt.Fprintf(ui.OutWriter, "  Last Compiled At:   %s\n", formatTimestampShort(payload.Settings.LastCompiledAt))
			fmt.Fprintf(ui.OutWriter, "  Tables:             %d total (%d certified)\n", len(payload.Tables), len(certifiedTables))
			fmt.Fprintf(ui.OutWriter, "  Distinct-Val Cols:  %d profiled\n", profiledDistinctCols)
			fmt.Fprintf(ui.OutWriter, "  Terms:              %d\n", len(payload.Terms))
			fmt.Fprintf(ui.OutWriter, "  Relationships:      %d\n", len(payload.Relationships))
			fmt.Fprintf(ui.OutWriter, "  Metrics:            %d\n", len(payload.Metrics))

			if len(certifiedTables) > 0 {
				fmt.Fprintln(ui.OutWriter)
				fmt.Fprintln(ui.OutWriter, ui.StyleText(ui.SuccessStyle, "Certified Tables:"))
				limit := len(certifiedTables)
				if limit > 10 {
					limit = 10
				}
				rows := make([][]string, limit)
				for i := 0; i < limit; i++ {
					t := certifiedTables[i]
					rows[i] = []string{
						fmt.Sprintf("%s.%s", t.SchemaSlug, t.TableSlug),
						fmt.Sprintf("P%d", t.Priority),
						truncateText(derefString(t.Grain), 30),
						truncateText(derefString(t.Description), 50),
					}
				}
				fmt.Fprintln(ui.OutWriter, ui.RenderTable([]string{"TABLE", "PRIORITY", "GRAIN", "DESCRIPTION"}, rows))
			}

			if len(payload.Metrics) > 0 {
				fmt.Fprintln(ui.OutWriter)
				fmt.Fprintln(ui.OutWriter, ui.StyleText(ui.SuccessStyle, "Metrics:"))
				limit := len(payload.Metrics)
				if limit > 10 {
					limit = 10
				}
				rows := make([][]string, limit)
				for i := 0; i < limit; i++ {
					m := payload.Metrics[i]
					rows[i] = []string{
						m.Slug,
						m.Name,
						m.CertificationStatus,
						derefString(m.Unit),
						truncateText(m.SQLExpression, 45),
					}
				}
				fmt.Fprintln(ui.OutWriter, ui.RenderTable([]string{"SLUG", "NAME", "STATUS", "UNIT", "SQL"}, rows))
			}
		})
	},
}

var catalogOntologyExportCmd = &cobra.Command{
	Use:   "export <catalog>",
	Short: "Export a catalog's ontology in ossie, yaml, toon, or json format",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug := args[0]
		fmtLower := strings.ToLower(strings.TrimSpace(ontExportFormat))
		if fmtLower == "" {
			fmtLower = "ossie"
		}
		switch fmtLower {
		case "ossie", "yaml", "toon", "json":
		default:
			return ui.NewUsageError(fmt.Errorf("invalid --format %q (supported: ossie, yaml, toon, json)", ontExportFormat))
		}

		c := getClient()
		raw, err := c.ExportCatalogOntology(catalogSlug, fmtLower)
		if err != nil {
			return err
		}

		if ontOutPath != "" {
			dir := filepath.Dir(ontOutPath)
			if dir != "" && dir != "." {
				if err := os.MkdirAll(dir, 0755); err != nil {
					return fmt.Errorf("failed to create output directory %s: %w", dir, err)
				}
			}
			if err := os.WriteFile(ontOutPath, []byte(raw), 0644); err != nil {
				return fmt.Errorf("failed to write ontology export to %s: %w", ontOutPath, err)
			}
			fmt.Fprintf(ui.ErrWriter, "Exported ontology for '%s' (%s) to %s (%d bytes)\n", catalogSlug, fmtLower, ontOutPath, len(raw))
			return nil
		}

		writeRawStdout(raw)
		return nil
	},
}

var catalogOntologyImportCmd = &cobra.Command{
	Use:   "import <catalog>",
	Short: "Import an Ossie YAML or JSON ontology into a catalog (use -f - for stdin)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug := args[0]
		if strings.TrimSpace(ontImportFile) == "" {
			return ui.NewUsageError(fmt.Errorf("--file/-f is required (use - to read from stdin)"))
		}

		raw, err := readFileOrStdin(cmd, ontImportFile)
		if err != nil {
			return err
		}

		fmtLower := strings.ToLower(strings.TrimSpace(ontImportFormat))
		if !cmd.Flags().Changed("format") || fmtLower == "" {
			fmtLower = detectImportFormat(ontImportFile, raw)
		}
		switch fmtLower {
		case "ossie", "yaml", "json":
		default:
			return ui.NewUsageError(fmt.Errorf("invalid --format %q (supported: ossie, yaml, json)", ontImportFormat))
		}

		var content interface{} = string(raw)
		if fmtLower == "json" {
			var parsed interface{}
			if err := json.Unmarshal(raw, &parsed); err != nil {
				return ui.NewUsageError(fmt.Errorf("invalid JSON ontology file: %w", err))
			}
			content = parsed
		}

		if ontImportReplace || ontImportForceOverwriteCrt {
			var flags []string
			if ontImportReplace {
				flags = append(flags, "--replace")
			}
			if ontImportForceOverwriteCrt {
				flags = append(flags, "--force-overwrite-certified")
			}
			if !confirmOntologyAction(fmt.Sprintf("Import ontology into '%s' with %s? This may overwrite existing items.", catalogSlug, strings.Join(flags, ", "))) {
				ui.PrintWarning("Ontology import aborted.")
				return nil
			}
		}

		c := getClient()
		summary, err := c.ImportCatalogOntology(catalogSlug, content, client.OntologyImportOptions{
			Format:                  fmtLower,
			Replace:                 ontImportReplace,
			ForceOverwriteCertified: ontImportForceOverwriteCrt,
		})
		if err != nil {
			return err
		}

		return ui.RenderOutput(summary, func() {
			rows := [][]string{
				{"Tables", fmt.Sprintf("%d", summary.TablesUpserted)},
				{"Columns", fmt.Sprintf("%d", summary.ColumnsUpserted)},
				{"Terms", fmt.Sprintf("%d", summary.TermsUpserted)},
				{"Relationships", fmt.Sprintf("%d", summary.RelationshipsUpserted)},
				{"Metrics", fmt.Sprintf("%d", summary.MetricsUpserted)},
			}
			fmt.Fprintln(ui.OutWriter, ui.RenderTable([]string{"ENTITY", "UPSERTED"}, rows))

			if len(summary.SkippedCertified) > 0 {
				fmt.Fprintln(ui.OutWriter)
				fmt.Fprintln(ui.OutWriter, ui.StyleText(ui.WarningStyle, fmt.Sprintf("Skipped Certified Items (%d):", len(summary.SkippedCertified))))
				for _, item := range summary.SkippedCertified {
					fmt.Fprintf(ui.OutWriter, "  - %s\n", item)
				}
			}

			if len(summary.Warnings) > 0 {
				fmt.Fprintln(ui.OutWriter)
				fmt.Fprintln(ui.OutWriter, ui.StyleText(ui.WarningStyle, fmt.Sprintf("Warnings (%d):", len(summary.Warnings))))
				for _, w := range summary.Warnings {
					fmt.Fprintf(ui.OutWriter, "  - %s\n", w)
				}
			}

			ui.PrintSuccess("Imported ontology into catalog '%s'.", catalogSlug)
		})
	},
}

// -----------------------------------------------------------------------------
// 4.2 Deterministic Profiling & LLM Auto-Compilation
// -----------------------------------------------------------------------------

var catalogOntologyProfileCmd = &cobra.Command{
	Use:   "profile <catalog>",
	Short: "Run deterministic column profiling on a catalog (batched by default to prevent gateway timeouts)",
	Long: `Profiles tables in a catalog to populate distinct_values, null_rate, distinct_ratio, and PII redaction.

By default, profiling chunks tables into batches of --batch-size (default 5) and retries individual
tables if a batch fails (e.g., HTTP 504 gateway timeout) so large 80+ table catalogs complete reliably.
Pass --batch-size 0 to send a single unbatched POST /ontology/profile request.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug := args[0]
		if ontProfileBatchSize < 0 {
			return ui.NewUsageError(fmt.Errorf("--batch-size must be >= 0"))
		}

		c := getClient()
		start := time.Now()

		// Unbatched mode: single POST /profile
		if ontProfileBatchSize == 0 {
			res, err := c.ProfileCatalogOntology(catalogSlug, client.OntologyProfileRequest{
				TableIDs: ontProfileTableIDs,
				DryRun:   ontProfileDryRun,
			})
			if err != nil {
				return err
			}
			agg := &OntologyProfileAggregate{
				OK:                 res.OK,
				Catalog:            res.Catalog,
				DryRun:             res.DryRun,
				TablesTotal:        res.TablesTotal,
				TablesProfiled:     res.TablesProfiled,
				ColumnsProfiled:    res.ColumnsProfiled,
				PIIColumnsRedacted: res.PIIColumnsRedacted,
				BatchesRun:         1,
				Skipped:            res.Skipped,
				Results:            res.Results,
				DurationMs:         res.DurationMs,
			}
			return renderProfileAggregate(agg)
		}

		// Batched mode: discover tables unless explicit --table-id list needs no catalog filtering
		type targetTable struct {
			ID   string
			Name string
		}
		var targets []targetTable

		needCatalogFetch := len(ontProfileTableIDs) == 0 || len(ontProfileSchemas) > 0 || ontProfileOnlyUnprofiled
		if !needCatalogFetch {
			for _, id := range ontProfileTableIDs {
				id = strings.TrimSpace(id)
				if id != "" {
					targets = append(targets, targetTable{ID: id, Name: id})
				}
			}
		} else {
			payload, err := c.GetCatalogOntology(catalogSlug)
			if err != nil {
				return err
			}

			tableFilter := make(map[string]bool, len(ontProfileTableIDs))
			for _, id := range ontProfileTableIDs {
				if trimmed := strings.TrimSpace(id); trimmed != "" {
					tableFilter[trimmed] = true
				}
			}
			schemaFilter := make(map[string]bool, len(ontProfileSchemas))
			for _, s := range ontProfileSchemas {
				if trimmed := strings.ToLower(strings.TrimSpace(s)); trimmed != "" {
					schemaFilter[trimmed] = true
				}
			}

			for _, tbl := range payload.Tables {
				if len(tableFilter) > 0 && !tableFilter[tbl.TableID] {
					continue
				}
				if len(schemaFilter) > 0 && !schemaFilter[strings.ToLower(tbl.SchemaSlug)] {
					continue
				}
				if ontProfileOnlyUnprofiled && strings.TrimSpace(tbl.ProfiledAt) != "" {
					continue
				}
				targets = append(targets, targetTable{
					ID:   tbl.TableID,
					Name: fmt.Sprintf("%s.%s", tbl.SchemaSlug, tbl.TableSlug),
				})
			}
		}

		agg := &OntologyProfileAggregate{
			OK:          true,
			Catalog:     catalogSlug,
			DryRun:      ontProfileDryRun,
			TablesTotal: len(targets),
		}

		if len(targets) == 0 {
			agg.DurationMs = float64(time.Since(start).Milliseconds())
			return renderProfileAggregate(agg)
		}

		totalBatches := (len(targets) + ontProfileBatchSize - 1) / ontProfileBatchSize
		for b := 0; b < totalBatches; b++ {
			lo := b * ontProfileBatchSize
			hi := lo + ontProfileBatchSize
			if hi > len(targets) {
				hi = len(targets)
			}
			chunk := targets[lo:hi]
			ids := make([]string, len(chunk))
			for i, t := range chunk {
				ids[i] = t.ID
			}

			fmt.Fprintf(ui.ErrWriter, "Profiling batch %d/%d (%d tables)...\n", b+1, totalBatches, len(chunk))
			agg.BatchesRun++

			res, err := c.ProfileCatalogOntology(catalogSlug, client.OntologyProfileRequest{
				TableIDs: ids,
				DryRun:   ontProfileDryRun,
			})
			if err == nil {
				agg.TablesProfiled += res.TablesProfiled
				agg.ColumnsProfiled += res.ColumnsProfiled
				agg.PIIColumnsRedacted += res.PIIColumnsRedacted
				agg.Skipped = append(agg.Skipped, res.Skipped...)
				agg.Results = append(agg.Results, res.Results...)
				continue
			}

			// Do not retry auth or missing-catalog errors on every table individually.
			var apiErr *client.OntologyAPIError
			if errors.As(err, &apiErr) && (apiErr.StatusCode == http.StatusUnauthorized || apiErr.StatusCode == http.StatusForbidden || apiErr.StatusCode == http.StatusNotFound) {
				return err
			}

			if len(chunk) == 1 {
				fmt.Fprintf(ui.ErrWriter, "Failed profiling table %s: %v\n", chunk[0].Name, err)
				agg.FailedTables = append(agg.FailedTables, OntologyProfileFailure{
					TableID: chunk[0].ID,
					Table:   chunk[0].Name,
					Error:   err.Error(),
				})
				continue
			}

			// Fallback: retry each table in the failed batch individually.
			fmt.Fprintf(ui.ErrWriter, "Batch %d/%d failed (%v); retrying %d tables individually...\n", b+1, totalBatches, err, len(chunk))
			for _, tbl := range chunk {
				singleRes, singleErr := c.ProfileCatalogOntology(catalogSlug, client.OntologyProfileRequest{
					TableIDs: []string{tbl.ID},
					DryRun:   ontProfileDryRun,
				})
				if singleErr != nil {
					fmt.Fprintf(ui.ErrWriter, "Failed profiling table %s: %v\n", tbl.Name, singleErr)
					agg.FailedTables = append(agg.FailedTables, OntologyProfileFailure{
						TableID: tbl.ID,
						Table:   tbl.Name,
						Error:   singleErr.Error(),
					})
					continue
				}
				agg.TablesProfiled += singleRes.TablesProfiled
				agg.ColumnsProfiled += singleRes.ColumnsProfiled
				agg.PIIColumnsRedacted += singleRes.PIIColumnsRedacted
				agg.Skipped = append(agg.Skipped, singleRes.Skipped...)
				agg.Results = append(agg.Results, singleRes.Results...)
			}
		}

		agg.OK = len(agg.FailedTables) == 0
		agg.DurationMs = float64(time.Since(start).Milliseconds())

		if err := renderProfileAggregate(agg); err != nil {
			return err
		}
		if len(agg.FailedTables) > 0 {
			return ui.NewCLIError(ui.ExitGeneralError, fmt.Errorf("ontology profiling finished with %d failed table(s)", len(agg.FailedTables)))
		}
		return nil
	},
}

func renderProfileAggregate(agg *OntologyProfileAggregate) error {
	return ui.RenderOutput(agg, func() {
		rows := [][]string{
			{"Catalog", agg.Catalog},
			{"Dry Run", fmt.Sprintf("%t", agg.DryRun)},
			{"Batches Run", fmt.Sprintf("%d", agg.BatchesRun)},
			{"Tables Total", fmt.Sprintf("%d", agg.TablesTotal)},
			{"Tables Profiled", fmt.Sprintf("%d", agg.TablesProfiled)},
			{"Columns Profiled", fmt.Sprintf("%d", agg.ColumnsProfiled)},
			{"PII Redacted", fmt.Sprintf("%d", agg.PIIColumnsRedacted)},
			{"Skipped", fmt.Sprintf("%d", len(agg.Skipped))},
			{"Failed", fmt.Sprintf("%d", len(agg.FailedTables))},
		}
		fmt.Fprintln(ui.OutWriter, ui.RenderTable([]string{"METRIC", "VALUE"}, rows))

		if len(agg.Skipped) > 0 {
			fmt.Fprintln(ui.OutWriter)
			fmt.Fprintln(ui.OutWriter, ui.StyleText(ui.WarningStyle, "Skipped Tables:"))
			for _, s := range agg.Skipped {
				fmt.Fprintf(ui.OutWriter, "  - %s: %s\n", s.Table, s.Reason)
			}
		}

		if len(agg.FailedTables) > 0 {
			fmt.Fprintln(ui.OutWriter)
			fmt.Fprintln(ui.OutWriter, ui.StyleText(ui.ErrorStyle, "Failed Tables:"))
			for _, f := range agg.FailedTables {
				label := f.Table
				if label == "" {
					label = f.TableID
				}
				fmt.Fprintf(ui.OutWriter, "  - %s: %s\n", label, f.Error)
			}
		} else {
			ui.PrintSuccess("Profiled %d tables (%d columns) in catalog '%s'.", agg.TablesProfiled, agg.ColumnsProfiled, agg.Catalog)
		}
	})
}

var catalogOntologyCompileCmd = &cobra.Command{
	Use:   "compile <catalog>",
	Short: "Run LLM ontology auto-compilation for a catalog (async by default; use --watch to poll)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug := args[0]
		c := getClient()

		includeRels := !ontCompileNoRelationships
		job, err := c.CompileCatalogOntology(catalogSlug, client.OntologyCompileRequest{
			TableIDs:             ontCompileTableIDs,
			IncludeRelationships: &includeRels,
			Sync:                 ontCompileSync,
		})
		if err != nil {
			return formatCompileError(err)
		}

		if ontCompileWatch && !ontCompileSync && job.JobID != "" {
			status := strings.ToLower(strings.TrimSpace(job.Status))
			if status != "completed" && status != "failed" {
				fmt.Fprintf(ui.ErrWriter, "Started compile job %s (%s); watching progress...\n", job.JobID, job.Status)
				watched, err := watchCompileJob(c, catalogSlug, job.JobID, ontPollInterval)
				if err != nil {
					return err
				}
				job = watched
			}
		}

		if err := ui.RenderOutput(job, func() {
			renderCompileJobTable(job)
		}); err != nil {
			return err
		}

		if strings.EqualFold(job.Status, "failed") {
			errMsg := "unknown compiler error"
			if job.Error != nil && *job.Error != "" {
				errMsg = *job.Error
			}
			return ui.NewCLIError(ui.ExitGeneralError, fmt.Errorf("ontology compile job %s failed: %s", job.JobID, errMsg))
		}
		return nil
	},
}

var catalogOntologyJobCmd = &cobra.Command{
	Use:   "job <catalog> <job-id>",
	Short: "Inspect or watch an asynchronous ontology compile job",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug := args[0]
		jobID := args[1]
		c := getClient()

		var (
			job *client.OntologyCompileJob
			err error
		)
		if ontCompileWatch {
			job, err = watchCompileJob(c, catalogSlug, jobID, ontPollInterval)
		} else {
			job, err = c.GetOntologyCompileJob(catalogSlug, jobID)
		}
		if err != nil {
			return err
		}

		if err := ui.RenderOutput(job, func() {
			renderCompileJobTable(job)
		}); err != nil {
			return err
		}

		if strings.EqualFold(job.Status, "failed") {
			errMsg := "unknown compiler error"
			if job.Error != nil && *job.Error != "" {
				errMsg = *job.Error
			}
			return ui.NewCLIError(ui.ExitGeneralError, fmt.Errorf("ontology compile job %s failed: %s", job.JobID, errMsg))
		}
		return nil
	},
}

// -----------------------------------------------------------------------------
// 4.3 Settings
// -----------------------------------------------------------------------------

var catalogOntologySettingsCmd = &cobra.Command{
	Use:   "settings",
	Short: "Get or update per-catalog ontology profiling and auto-compile settings",
}

var catalogOntologySettingsGetCmd = &cobra.Command{
	Use:   "get <catalog>",
	Short: "Get ontology settings for a catalog",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug := args[0]
		c := getClient()
		s, err := c.GetOntologySettings(catalogSlug)
		if err != nil {
			return err
		}
		return renderOntologySettings(catalogSlug, s)
	},
}

var catalogOntologySettingsUpdateCmd = &cobra.Command{
	Use:   "update <catalog>",
	Short: "Update ontology settings for a catalog (only specified flags are modified)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug := args[0]
		var req client.OntologySettingsUpdate

		if cmd.Flags().Changed("profiling-enabled") {
			v := ontSettingsProfiling
			req.ProfilingEnabled = &v
		}
		if cmd.Flags().Changed("auto-compile-enabled") {
			v := ontSettingsAutoCompile
			req.AutoCompileEnabled = &v
		}
		if cmd.Flags().Changed("pii-pattern") {
			patterns := make([]string, len(ontSettingsPIIPatterns))
			copy(patterns, ontSettingsPIIPatterns)
			req.PIIColumnPatterns = &patterns
		}

		if req.ProfilingEnabled == nil && req.AutoCompileEnabled == nil && req.PIIColumnPatterns == nil {
			return ui.NewUsageError(fmt.Errorf("at least one of --profiling-enabled, --auto-compile-enabled, or --pii-pattern must be specified"))
		}

		c := getClient()
		s, err := c.UpdateOntologySettings(catalogSlug, req)
		if err != nil {
			return err
		}
		return renderOntologySettings(catalogSlug, s)
	},
}

func renderOntologySettings(catalogSlug string, s *client.OntologySettingsResponse) error {
	return ui.RenderOutput(s, func() {
		patterns := "—"
		if len(s.PIIColumnPatterns) > 0 {
			patterns = strings.Join(s.PIIColumnPatterns, ", ")
		}
		rows := [][]string{
			{"Catalog", catalogSlug},
			{"Profiling Enabled", fmt.Sprintf("%t", s.ProfilingEnabled)},
			{"Auto-Compile Enabled", fmt.Sprintf("%t", s.AutoCompileEnabled)},
			{"PII Column Patterns", patterns},
			{"Last Profiled At", formatTimestampShort(s.LastProfiledAt)},
			{"Last Compiled At", formatTimestampShort(s.LastCompiledAt)},
			{"Updated At", formatTimestampShort(s.UpdatedAt)},
		}
		fmt.Fprintln(ui.OutWriter, ui.RenderTable([]string{"SETTING", "VALUE"}, rows))
	})
}

// -----------------------------------------------------------------------------
// 4.4 Search & Join Paths
// -----------------------------------------------------------------------------

var catalogOntologySearchCmd = &cobra.Command{
	Use:   "search <catalog> <query>",
	Short: "Search terms, metrics, and tables in a catalog ontology",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug := args[0]
		query := args[1]

		if ontSearchTopK < 1 || ontSearchTopK > 50 {
			return ui.NewUsageError(fmt.Errorf("--top-k must be between 1 and 50"))
		}

		cleanKinds := make([]string, 0, len(ontSearchKinds))
		for _, k := range ontSearchKinds {
			kn := strings.ToLower(strings.TrimSpace(k))
			if kn == "" {
				continue
			}
			if !validSearchKinds[kn] {
				return ui.NewUsageError(fmt.Errorf("invalid search kind %q (supported: term, metric, table)", k))
			}
			cleanKinds = append(cleanKinds, kn)
		}

		c := getClient()
		results, err := c.SearchCatalogOntology(catalogSlug, query, cleanKinds, ontSearchTopK)
		if err != nil {
			return err
		}

		return ui.RenderOutput(results, func() {
			if len(results) == 0 {
				ui.PrintInfo("No ontology matches found for %q in catalog '%s'.", query, catalogSlug)
				return
			}
			rows := make([][]string, len(results))
			for i, r := range results {
				rows[i] = []string{
					r.Kind,
					r.Slug,
					r.Name,
					fmt.Sprintf("%.3f", r.Score),
					r.CertificationStatus,
					truncateText(r.Description, 50),
				}
			}
			fmt.Fprintln(ui.OutWriter, ui.RenderTable([]string{"KIND", "SLUG", "NAME", "SCORE", "STATUS", "DESCRIPTION"}, rows))
		})
	},
}

var catalogOntologyJoinPathsCmd = &cobra.Command{
	Use:   "join-paths <catalog> <table1,table2,...>",
	Short: "Find shortest verified join paths connecting two or more tables",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug := args[0]
		var tables []string
		for _, arg := range args[1:] {
			for _, part := range strings.Split(arg, ",") {
				if trimmed := strings.TrimSpace(part); trimmed != "" {
					tables = append(tables, trimmed)
				}
			}
		}
		if len(tables) < 2 {
			return ui.NewUsageError(fmt.Errorf("provide at least 2 tables to resolve join paths"))
		}

		c := getClient()
		res, err := c.GetOntologyJoinPaths(catalogSlug, tables)
		if err != nil {
			return err
		}

		return ui.RenderOutput(res, func() {
			if !res.OK && res.Error != "" {
				ui.PrintWarning("%s", res.Error)
				return
			}

			if len(res.Hops) > 0 {
				rows := make([][]string, len(res.Hops))
				for i, h := range res.Hops {
					verified := "No"
					if h.VerifiedByData {
						verified = "Yes"
					}
					rows[i] = []string{
						h.FromTable,
						h.ToTable,
						h.Cardinality,
						h.On,
						verified,
						h.CertificationStatus,
					}
				}
				fmt.Fprintln(ui.OutWriter, ui.RenderTable([]string{"FROM", "TO", "CARDINALITY", "JOIN ON", "VERIFIED", "STATUS"}, rows))
			} else {
				ui.PrintInfo("No join hops found between: %s", strings.Join(tables, ", "))
			}

			if len(res.JoinClauses) > 0 {
				fmt.Fprintln(ui.OutWriter)
				fmt.Fprintln(ui.OutWriter, ui.StyleText(ui.TitleStyle, "SQL Join Clauses:"))
				for _, clause := range res.JoinClauses {
					fmt.Fprintf(ui.OutWriter, "  %s\n", clause)
				}
			}

			if len(res.DisconnectedTables) > 0 {
				fmt.Fprintln(ui.OutWriter)
				fmt.Fprintln(ui.OutWriter, ui.StyleText(ui.WarningStyle, fmt.Sprintf("Disconnected Tables: %s", strings.Join(res.DisconnectedTables, ", "))))
			}

			if len(res.Notes) > 0 {
				fmt.Fprintln(ui.OutWriter)
				for _, note := range res.Notes {
					ui.PrintWarning("%s", note)
				}
			}
		})
	},
}

// -----------------------------------------------------------------------------
// 4.5 Table Semantics & CRUD (Terms, Relationships, Metrics)
// -----------------------------------------------------------------------------

var catalogOntologyTableSemanticsCmd = &cobra.Command{
	Use:     "table-semantics",
	Aliases: []string{"tables"},
	Short:   "Manage semantic metadata for catalog tables",
}

var catalogOntologyTableSemanticsSetCmd = &cobra.Command{
	Use:   "set <catalog> <schema> <table>",
	Short: "Set semantic metadata for a table via flags or a JSON/YAML payload file",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug, schemaSlug, tableSlug := args[0], args[1], args[2]

		var req client.TableSemanticsUpsert
		hasChanges := false

		if cmd.Flags().Changed("file") && strings.TrimSpace(ontTableFile) != "" {
			raw, err := readFileOrStdin(cmd, ontTableFile)
			if err != nil {
				return err
			}
			ext := strings.ToLower(filepath.Ext(ontTableFile))
			if ext == ".json" || strings.HasPrefix(strings.TrimSpace(string(raw)), "{") {
				if err := json.Unmarshal(raw, &req); err != nil {
					return ui.NewUsageError(fmt.Errorf("failed to parse JSON payload from %s: %w", ontTableFile, err))
				}
			} else {
				if err := yaml.Unmarshal(raw, &req); err != nil {
					return ui.NewUsageError(fmt.Errorf("failed to parse YAML payload from %s: %w", ontTableFile, err))
				}
			}
			hasChanges = true
		}

		if cmd.Flags().Changed("description") {
			v := ontTableDescription
			req.Description = &v
			hasChanges = true
		}
		if cmd.Flags().Changed("grain") {
			v := ontTableGrain
			req.Grain = &v
			hasChanges = true
		}
		if cmd.Flags().Changed("primary-key") {
			pks := make([]string, len(ontTablePrimaryKeys))
			copy(pks, ontTablePrimaryKeys)
			req.PrimaryKeys = &pks
			hasChanges = true
		}
		if cmd.Flags().Changed("priority") {
			if err := validatePriority(ontTablePriority); err != nil {
				return err
			}
			v := ontTablePriority
			req.Priority = &v
			hasChanges = true
		}
		if cmd.Flags().Changed("deprecated") {
			v := ontTableDeprecated
			req.Deprecated = &v
			hasChanges = true
		}
		if cmd.Flags().Changed("use-instead") {
			v := ontTableUseInstead
			req.UseInstead = &v
			hasChanges = true
		}
		if cmd.Flags().Changed("business-rule") {
			rules := make([]string, len(ontTableBusinessRules))
			copy(rules, ontTableBusinessRules)
			req.BusinessRules = &rules
			hasChanges = true
		}
		if cmd.Flags().Changed("certify") {
			v := ontTableCertify
			req.Certify = &v
			hasChanges = true
		}

		if req.Priority != nil {
			if err := validatePriority(*req.Priority); err != nil {
				return err
			}
		}

		if !hasChanges {
			return ui.NewUsageError(fmt.Errorf("specify at least one metadata flag or --file"))
		}

		c := getClient()
		res, err := c.UpsertTableSemantics(catalogSlug, schemaSlug, tableSlug, req)
		if err != nil {
			return err
		}

		return ui.RenderOutput(res, func() {
			rows := [][]string{
				{"Table", fmt.Sprintf("%s.%s", res.SchemaSlug, res.TableSlug)},
				{"Table ID", res.TableID},
				{"Status", res.CertificationStatus},
				{"Priority", fmt.Sprintf("%d", res.Priority)},
				{"Deprecated", fmt.Sprintf("%t", res.Deprecated)},
				{"Grain", derefString(res.Grain)},
				{"Primary Keys", strings.Join(res.PrimaryKeys, ", ")},
				{"Description", derefString(res.Description)},
			}
			fmt.Fprintln(ui.OutWriter, ui.RenderTable([]string{"FIELD", "VALUE"}, rows))
			ui.PrintSuccess("Updated table semantics for %s.%s.", res.SchemaSlug, res.TableSlug)
		})
	},
}

// ── Terms CRUD ───────────────────────────────────────────────────────────────

var catalogOntologyTermsCmd = &cobra.Command{
	Use:     "terms",
	Aliases: []string{"term"},
	Short:   "List, create, update, and delete semantic glossary terms",
}

var catalogOntologyTermsListCmd = &cobra.Command{
	Use:     "list <catalog>",
	Aliases: []string{"ls"},
	Short:   "List semantic terms in a catalog",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug := args[0]
		c := getClient()
		terms, err := c.ListOntologyTerms(catalogSlug)
		if err != nil {
			return err
		}

		return ui.RenderOutput(terms, func() {
			if len(terms) == 0 {
				ui.PrintInfo("No semantic terms found in catalog '%s'.", catalogSlug)
				return
			}
			rows := make([][]string, len(terms))
			for i, t := range terms {
				rows[i] = []string{
					t.ID,
					t.Slug,
					t.Name,
					t.CertificationStatus,
					strings.Join(t.Synonyms, ", "),
					fmt.Sprintf("%d", len(t.Mappings)),
					truncateText(t.Description, 45),
				}
			}
			fmt.Fprintln(ui.OutWriter, ui.RenderTable([]string{"ID", "SLUG", "NAME", "STATUS", "SYNONYMS", "MAPPINGS", "DESCRIPTION"}, rows))
		})
	},
}

var catalogOntologyTermsCreateCmd = &cobra.Command{
	Use:   "create <catalog>",
	Short: "Create a semantic glossary term",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug := args[0]
		if strings.TrimSpace(ontTermName) == "" {
			return ui.NewUsageError(fmt.Errorf("--name is required"))
		}
		mappings, err := parseTermMappings(ontTermMappings)
		if err != nil {
			return err
		}

		c := getClient()
		term, err := c.CreateOntologyTerm(catalogSlug, client.SemanticTermCreate{
			Name:        ontTermName,
			Slug:        ontTermSlug,
			Description: ontTermDescription,
			Synonyms:    ontTermSynonyms,
			Source:      ontTermSource,
			Mappings:    mappings,
		})
		if err != nil {
			return err
		}

		return ui.RenderOutput(term, func() {
			ui.PrintSuccess("Created term '%s' (slug: %s, id: %s).", term.Name, term.Slug, term.ID)
		})
	},
}

var catalogOntologyTermsUpdateCmd = &cobra.Command{
	Use:   "update <catalog> <term-id>",
	Short: "Update an existing semantic glossary term",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug, termID := args[0], args[1]
		var req client.SemanticTermUpdate
		hasChanges := false

		if cmd.Flags().Changed("name") {
			v := ontTermName
			req.Name = &v
			hasChanges = true
		}
		if cmd.Flags().Changed("description") {
			v := ontTermDescription
			req.Description = &v
			hasChanges = true
		}
		if cmd.Flags().Changed("synonym") {
			syns := make([]string, len(ontTermSynonyms))
			copy(syns, ontTermSynonyms)
			req.Synonyms = &syns
			hasChanges = true
		}
		if cmd.Flags().Changed("map") {
			mappings, err := parseTermMappings(ontTermMappings)
			if err != nil {
				return err
			}
			req.Mappings = &mappings
			hasChanges = true
		}
		if !hasChanges {
			return ui.NewUsageError(fmt.Errorf("specify at least one of --name, --description, --synonym, or --map"))
		}

		c := getClient()
		term, err := c.UpdateOntologyTerm(catalogSlug, termID, req)
		if err != nil {
			return err
		}

		return ui.RenderOutput(term, func() {
			ui.PrintSuccess("Updated term '%s' (id: %s).", term.Name, term.ID)
		})
	},
}

var catalogOntologyTermsDeleteCmd = &cobra.Command{
	Use:     "delete <catalog> <term-id>",
	Aliases: []string{"rm"},
	Short:   "Delete a semantic glossary term",
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug, termID := args[0], args[1]
		if !confirmOntologyAction(fmt.Sprintf("Delete semantic term '%s' from catalog '%s'?", termID, catalogSlug)) {
			ui.PrintWarning("Term deletion aborted.")
			return nil
		}

		c := getClient()
		if err := c.DeleteOntologyTerm(catalogSlug, termID); err != nil {
			return err
		}

		res := map[string]interface{}{"ok": true, "deleted_id": termID, "kind": "term"}
		return ui.RenderOutput(res, func() {
			ui.PrintSuccess("Deleted term '%s' from catalog '%s'.", termID, catalogSlug)
		})
	},
}

// ── Relationships CRUD ───────────────────────────────────────────────────────

var catalogOntologyRelationshipsCmd = &cobra.Command{
	Use:     "relationships",
	Aliases: []string{"relationship", "rels", "rel"},
	Short:   "List, create, update, and delete semantic join relationships",
}

var catalogOntologyRelationshipsListCmd = &cobra.Command{
	Use:     "list <catalog>",
	Aliases: []string{"ls"},
	Short:   "List semantic join relationships in a catalog",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug := args[0]
		c := getClient()
		rels, err := c.ListOntologyRelationships(catalogSlug)
		if err != nil {
			return err
		}

		return ui.RenderOutput(rels, func() {
			if len(rels) == 0 {
				ui.PrintInfo("No semantic relationships found in catalog '%s'.", catalogSlug)
				return
			}
			rows := make([][]string, len(rels))
			for i, r := range rels {
				verified := "No"
				if r.VerifiedByData {
					verified = "Yes"
				}
				isDef := "No"
				if r.IsDefault {
					isDef = "Yes"
				}
				rows[i] = []string{
					r.ID,
					r.LeftTable,
					r.RightTable,
					r.Cardinality,
					formatJoinKeysSummary(r.JoinKeys),
					verified,
					isDef,
					r.CertificationStatus,
				}
			}
			fmt.Fprintln(ui.OutWriter, ui.RenderTable([]string{"ID", "LEFT", "RIGHT", "CARDINALITY", "JOIN KEYS", "VERIFIED", "DEFAULT", "STATUS"}, rows))
		})
	},
}

var catalogOntologyRelationshipsCreateCmd = &cobra.Command{
	Use:   "create <catalog>",
	Short: "Create a semantic join relationship between two tables",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug := args[0]
		if strings.TrimSpace(ontRelLeft) == "" || strings.TrimSpace(ontRelRight) == "" {
			return ui.NewUsageError(fmt.Errorf("--left and --right are required"))
		}
		joinKeys, err := parseJoinKeySpecs(ontRelOn)
		if err != nil {
			return err
		}
		card, err := validateCardinality(ontRelCardinality)
		if err != nil {
			return err
		}

		req := client.SemanticRelationshipCreate{
			LeftTable:      ontRelLeft,
			RightTable:     ontRelRight,
			JoinKeys:       joinKeys,
			Cardinality:    card,
			VerifiedByData: ontRelVerified,
			IsDefault:      ontRelDefault,
		}
		if cmd.Flags().Changed("description") {
			v := ontRelDescription
			req.Description = &v
		}

		c := getClient()
		rel, err := c.CreateOntologyRelationship(catalogSlug, req)
		if err != nil {
			return err
		}

		return ui.RenderOutput(rel, func() {
			ui.PrintSuccess("Created relationship %s -> %s (%s, id: %s).", rel.LeftTable, rel.RightTable, rel.Cardinality, rel.ID)
		})
	},
}

var catalogOntologyRelationshipsUpdateCmd = &cobra.Command{
	Use:   "update <catalog> <rel-id>",
	Short: "Update an existing semantic join relationship",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug, relID := args[0], args[1]
		var req client.SemanticRelationshipUpdate
		hasChanges := false

		if cmd.Flags().Changed("on") {
			keys, err := parseJoinKeySpecs(ontRelOn)
			if err != nil {
				return err
			}
			req.JoinKeys = &keys
			hasChanges = true
		}
		if cmd.Flags().Changed("cardinality") {
			card, err := validateCardinality(ontRelCardinality)
			if err != nil {
				return err
			}
			req.Cardinality = &card
			hasChanges = true
		}
		if cmd.Flags().Changed("description") {
			v := ontRelDescription
			req.Description = &v
			hasChanges = true
		}
		if cmd.Flags().Changed("verified") {
			v := ontRelVerified
			req.VerifiedByData = &v
			hasChanges = true
		}
		if cmd.Flags().Changed("default") {
			v := ontRelDefault
			req.IsDefault = &v
			hasChanges = true
		}
		if !hasChanges {
			return ui.NewUsageError(fmt.Errorf("specify at least one of --on, --cardinality, --description, --verified, or --default"))
		}

		c := getClient()
		rel, err := c.UpdateOntologyRelationship(catalogSlug, relID, req)
		if err != nil {
			return err
		}

		return ui.RenderOutput(rel, func() {
			ui.PrintSuccess("Updated relationship '%s' (%s -> %s, %s).", rel.ID, rel.LeftTable, rel.RightTable, rel.Cardinality)
		})
	},
}

var catalogOntologyRelationshipsDeleteCmd = &cobra.Command{
	Use:     "delete <catalog> <rel-id>",
	Aliases: []string{"rm"},
	Short:   "Delete a semantic join relationship",
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug, relID := args[0], args[1]
		if !confirmOntologyAction(fmt.Sprintf("Delete semantic relationship '%s' from catalog '%s'?", relID, catalogSlug)) {
			ui.PrintWarning("Relationship deletion aborted.")
			return nil
		}

		c := getClient()
		if err := c.DeleteOntologyRelationship(catalogSlug, relID); err != nil {
			return err
		}

		res := map[string]interface{}{"ok": true, "deleted_id": relID, "kind": "relationship"}
		return ui.RenderOutput(res, func() {
			ui.PrintSuccess("Deleted relationship '%s' from catalog '%s'.", relID, catalogSlug)
		})
	},
}

// ── Metrics CRUD + Test ──────────────────────────────────────────────────────

var catalogOntologyMetricsCmd = &cobra.Command{
	Use:     "metrics",
	Aliases: []string{"metric"},
	Short:   "List, create, update, delete, and test semantic metrics",
}

var catalogOntologyMetricsListCmd = &cobra.Command{
	Use:     "list <catalog>",
	Aliases: []string{"ls"},
	Short:   "List semantic metrics in a catalog",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug := args[0]
		c := getClient()
		metrics, err := c.ListOntologyMetrics(catalogSlug)
		if err != nil {
			return err
		}

		return ui.RenderOutput(metrics, func() {
			if len(metrics) == 0 {
				ui.PrintInfo("No semantic metrics found in catalog '%s'.", catalogSlug)
				return
			}
			rows := make([][]string, len(metrics))
			for i, m := range metrics {
				rows[i] = []string{
					m.ID,
					m.Slug,
					m.Name,
					m.BaseTable,
					derefString(m.Unit),
					m.CertificationStatus,
					truncateText(m.SQLExpression, 45),
				}
			}
			fmt.Fprintln(ui.OutWriter, ui.RenderTable([]string{"ID", "SLUG", "NAME", "BASE TABLE", "UNIT", "STATUS", "SQL"}, rows))
		})
	},
}

var catalogOntologyMetricsCreateCmd = &cobra.Command{
	Use:   "create <catalog>",
	Short: "Create a semantic metric",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug := args[0]
		if strings.TrimSpace(ontMetricName) == "" {
			return ui.NewUsageError(fmt.Errorf("--name is required"))
		}
		if strings.TrimSpace(ontMetricSQL) == "" {
			return ui.NewUsageError(fmt.Errorf("--sql is required"))
		}

		req := client.SemanticMetricCreate{
			Name:            ontMetricName,
			Slug:            ontMetricSlug,
			Description:     ontMetricDescription,
			BaseTable:       ontMetricBaseTable,
			SQLExpression:   ontMetricSQL,
			RequiredFilters: ontMetricRequiredFilters,
			Tags:            ontMetricTags,
		}
		if cmd.Flags().Changed("unit") {
			v := ontMetricUnit
			req.Unit = &v
		}
		if cmd.Flags().Changed("example-sql") {
			v := ontMetricExampleSQL
			req.ExampleSQL = &v
		}

		c := getClient()
		metric, err := c.CreateOntologyMetric(catalogSlug, req)
		if err != nil {
			return err
		}

		return ui.RenderOutput(metric, func() {
			ui.PrintSuccess("Created metric '%s' (slug: %s, id: %s).", metric.Name, metric.Slug, metric.ID)
		})
	},
}

var catalogOntologyMetricsUpdateCmd = &cobra.Command{
	Use:   "update <catalog> <metric-id>",
	Short: "Update an existing semantic metric",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug, metricID := args[0], args[1]
		var req client.SemanticMetricUpdate
		hasChanges := false

		if cmd.Flags().Changed("name") {
			v := ontMetricName
			req.Name = &v
			hasChanges = true
		}
		if cmd.Flags().Changed("sql") {
			v := ontMetricSQL
			req.SQLExpression = &v
			hasChanges = true
		}
		if cmd.Flags().Changed("base-table") {
			v := ontMetricBaseTable
			req.BaseTable = &v
			hasChanges = true
		}
		if cmd.Flags().Changed("required-filter") {
			filters := make([]string, len(ontMetricRequiredFilters))
			copy(filters, ontMetricRequiredFilters)
			req.RequiredFilters = &filters
			hasChanges = true
		}
		if cmd.Flags().Changed("unit") {
			v := ontMetricUnit
			req.Unit = &v
			hasChanges = true
		}
		if cmd.Flags().Changed("tag") {
			tags := make([]string, len(ontMetricTags))
			copy(tags, ontMetricTags)
			req.Tags = &tags
			hasChanges = true
		}
		if cmd.Flags().Changed("description") {
			v := ontMetricDescription
			req.Description = &v
			hasChanges = true
		}
		if cmd.Flags().Changed("example-sql") {
			v := ontMetricExampleSQL
			req.ExampleSQL = &v
			hasChanges = true
		}
		if !hasChanges {
			return ui.NewUsageError(fmt.Errorf("specify at least one metric field flag to update"))
		}

		c := getClient()
		metric, err := c.UpdateOntologyMetric(catalogSlug, metricID, req)
		if err != nil {
			return err
		}

		return ui.RenderOutput(metric, func() {
			ui.PrintSuccess("Updated metric '%s' (id: %s).", metric.Name, metric.ID)
		})
	},
}

var catalogOntologyMetricsDeleteCmd = &cobra.Command{
	Use:     "delete <catalog> <metric-id>",
	Aliases: []string{"rm"},
	Short:   "Delete a semantic metric",
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug, metricID := args[0], args[1]
		if !confirmOntologyAction(fmt.Sprintf("Delete semantic metric '%s' from catalog '%s'?", metricID, catalogSlug)) {
			ui.PrintWarning("Metric deletion aborted.")
			return nil
		}

		c := getClient()
		if err := c.DeleteOntologyMetric(catalogSlug, metricID); err != nil {
			return err
		}

		res := map[string]interface{}{"ok": true, "deleted_id": metricID, "kind": "metric"}
		return ui.RenderOutput(res, func() {
			ui.PrintSuccess("Deleted metric '%s' from catalog '%s'.", metricID, catalogSlug)
		})
	},
}

var catalogOntologyMetricsTestCmd = &cobra.Command{
	Use:   "test <catalog> <metric-id>",
	Short: "Dry-run a semantic metric's SQL expression via DuckDB",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug, metricID := args[0], args[1]
		c := getClient()
		res, err := c.TestOntologyMetric(catalogSlug, metricID)
		if err != nil {
			return err
		}

		if err := ui.RenderOutput(res, func() {
			fmt.Fprintln(ui.OutWriter, ui.StyleText(ui.TitleStyle, "Metric SQL Dry-Run"))
			fmt.Fprintf(ui.OutWriter, "  SQL:         %s\n", res.SQL)
			fmt.Fprintf(ui.OutWriter, "  Duration:    %.1f ms\n", res.ExecutionMs)
			fmt.Fprintf(ui.OutWriter, "  Row Count:   %d\n", res.RowCount)
			if !res.OK {
				fmt.Fprintf(ui.OutWriter, "  Error:       %s\n", derefString(res.Error))
				return
			}
			if len(res.Columns) > 0 && len(res.Rows) > 0 {
				fmt.Fprintln(ui.OutWriter)
				strRows := make([][]string, len(res.Rows))
				for i, row := range res.Rows {
					strRows[i] = make([]string, len(res.Columns))
					for j := range res.Columns {
						if j < len(row) && row[j] != nil {
							strRows[i][j] = fmt.Sprintf("%v", row[j])
						} else {
							strRows[i][j] = "NULL"
						}
					}
				}
				fmt.Fprintln(ui.OutWriter, ui.RenderTable(res.Columns, strRows))
			}
		}); err != nil {
			return err
		}

		if !res.OK {
			errMsg := derefString(res.Error)
			if errMsg == "" {
				errMsg = "metric SQL execution failed"
			}
			return ui.NewCLIError(ui.ExitGeneralError, fmt.Errorf("metric test failed: %s", errMsg))
		}
		return nil
	},
}

// -----------------------------------------------------------------------------
// 4.6 Certification
// -----------------------------------------------------------------------------

var catalogOntologyCertifyCmd = &cobra.Command{
	Use:   "certify <catalog> <kind> <item-id>",
	Short: "Certify an ontology item (kind: table, term, relationship, metric)",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug, rawKind, itemID := args[0], args[1], args[2]
		kind, err := validateOntologyKind(rawKind)
		if err != nil {
			return err
		}

		c := getClient()
		res, err := c.CertifyOntologyItem(catalogSlug, kind, itemID)
		if err != nil {
			return err
		}

		return ui.RenderOutput(res, func() {
			status, _ := res["certification_status"].(string)
			if status == "" {
				status = "certified"
			}
			ui.PrintSuccess("Certified %s '%s' in catalog '%s' (status: %s).", kind, itemID, catalogSlug, status)
		})
	},
}

var catalogOntologyUncertifyCmd = &cobra.Command{
	Use:   "uncertify <catalog> <kind> <item-id>",
	Short: "Revert an ontology item's certification back to draft (kind: table, term, relationship, metric)",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		catalogSlug, rawKind, itemID := args[0], args[1], args[2]
		kind, err := validateOntologyKind(rawKind)
		if err != nil {
			return err
		}

		c := getClient()
		res, err := c.UncertifyOntologyItem(catalogSlug, kind, itemID)
		if err != nil {
			return err
		}

		return ui.RenderOutput(res, func() {
			status, _ := res["certification_status"].(string)
			if status == "" {
				status = "draft"
			}
			ui.PrintSuccess("Uncertified %s '%s' in catalog '%s' (status: %s).", kind, itemID, catalogSlug, status)
		})
	},
}

// -----------------------------------------------------------------------------
// Command Registration
// -----------------------------------------------------------------------------

func init() {
	// get
	catalogOntologyGetCmd.Flags().StringVar(&ontFormat, "format", "", "Output format from server: json, toon, ossie, yaml")

	// export
	catalogOntologyExportCmd.Flags().StringVar(&ontExportFormat, "format", "ossie", "Export format: ossie, yaml, toon, json")
	catalogOntologyExportCmd.Flags().StringVarP(&ontOutPath, "out", "f", "", "Write exported ontology to file path (prints confirmation to stderr)")

	// import
	catalogOntologyImportCmd.Flags().StringVarP(&ontImportFile, "file", "f", "", "Path to ontology file to import (use - for stdin)")
	catalogOntologyImportCmd.Flags().StringVar(&ontImportFormat, "format", "", "Input format: ossie, yaml, json (auto-detected from file extension by default)")
	catalogOntologyImportCmd.Flags().BoolVar(&ontImportReplace, "replace", false, "Replace existing ontology items not present in import")
	catalogOntologyImportCmd.Flags().BoolVar(&ontImportForceOverwriteCrt, "force-overwrite-certified", false, "Allow overwriting UI-certified items")

	// profile
	catalogOntologyProfileCmd.Flags().StringSliceVar(&ontProfileTableIDs, "table-id", nil, "Specific table UUID(s) to profile (repeatable)")
	catalogOntologyProfileCmd.Flags().StringSliceVar(&ontProfileSchemas, "schema", nil, "Filter profiling to specific schema slug(s) (repeatable)")
	catalogOntologyProfileCmd.Flags().IntVar(&ontProfileBatchSize, "batch-size", 5, "Number of tables per profile request (0 = single unbatched request)")
	catalogOntologyProfileCmd.Flags().BoolVar(&ontProfileOnlyUnprofiled, "only-unprofiled", false, "Only profile tables that have not been profiled yet")
	catalogOntologyProfileCmd.Flags().BoolVar(&ontProfileDryRun, "dry-run", false, "Profile without persisting results")

	// compile & job
	catalogOntologyCompileCmd.Flags().StringSliceVar(&ontCompileTableIDs, "table-id", nil, "Specific table UUID(s) to compile (repeatable)")
	catalogOntologyCompileCmd.Flags().BoolVar(&ontCompileNoRelationships, "no-relationships", false, "Skip LLM relationship inference during compile")
	catalogOntologyCompileCmd.Flags().BoolVar(&ontCompileSync, "sync", false, "Run compilation synchronously in the request")
	catalogOntologyCompileCmd.Flags().BoolVar(&ontCompileWatch, "watch", false, "Poll compile job status until completed or failed")
	catalogOntologyCompileCmd.Flags().DurationVar(&ontPollInterval, "poll-interval", 2*time.Second, "Polling interval when --watch is enabled")

	catalogOntologyJobCmd.Flags().BoolVar(&ontCompileWatch, "watch", false, "Poll compile job status until completed or failed")
	catalogOntologyJobCmd.Flags().DurationVar(&ontPollInterval, "poll-interval", 2*time.Second, "Polling interval when --watch is enabled")

	// settings
	catalogOntologySettingsUpdateCmd.Flags().BoolVar(&ontSettingsProfiling, "profiling-enabled", true, "Enable or disable automatic catalog profiling")
	catalogOntologySettingsUpdateCmd.Flags().BoolVar(&ontSettingsAutoCompile, "auto-compile-enabled", false, "Enable or disable automatic LLM ontology compilation")
	catalogOntologySettingsUpdateCmd.Flags().StringArrayVar(&ontSettingsPIIPatterns, "pii-pattern", nil, "Custom PII column regex pattern (repeatable)")

	// search
	catalogOntologySearchCmd.Flags().StringSliceVar(&ontSearchKinds, "kinds", nil, "Comma-separated entity kinds to search: term,metric,table")
	catalogOntologySearchCmd.Flags().IntVar(&ontSearchTopK, "top-k", 10, "Maximum number of search results to return (1-50)")

	// table-semantics set
	catalogOntologyTableSemanticsSetCmd.Flags().StringVar(&ontTableDescription, "description", "", "Table business description")
	catalogOntologyTableSemanticsSetCmd.Flags().StringVar(&ontTableGrain, "grain", "", "Table row grain (e.g., 'one row per order')")
	catalogOntologyTableSemanticsSetCmd.Flags().StringSliceVar(&ontTablePrimaryKeys, "primary-key", nil, "Primary key column name(s) (repeatable)")
	catalogOntologyTableSemanticsSetCmd.Flags().IntVar(&ontTablePriority, "priority", 2, "Table priority ranking (1=highest, 2=default, 3=low)")
	catalogOntologyTableSemanticsSetCmd.Flags().BoolVar(&ontTableDeprecated, "deprecated", false, "Mark table as deprecated")
	catalogOntologyTableSemanticsSetCmd.Flags().StringVar(&ontTableUseInstead, "use-instead", "", "Recommended replacement table when deprecated")
	catalogOntologyTableSemanticsSetCmd.Flags().StringArrayVar(&ontTableBusinessRules, "business-rule", nil, "Business rule note for the table (repeatable)")
	catalogOntologyTableSemanticsSetCmd.Flags().BoolVar(&ontTableCertify, "certify", false, "Certify the table semantics (requires owner access)")
	catalogOntologyTableSemanticsSetCmd.Flags().StringVarP(&ontTableFile, "file", "f", "", "JSON or YAML file containing full TableSemanticsUpsert payload (use - for stdin)")

	// terms create & update
	catalogOntologyTermsCreateCmd.Flags().StringVar(&ontTermName, "name", "", "Term display name (required)")
	catalogOntologyTermsCreateCmd.Flags().StringVar(&ontTermSlug, "slug", "", "Optional URL-safe slug")
	catalogOntologyTermsCreateCmd.Flags().StringVar(&ontTermDescription, "description", "", "Term definition")
	catalogOntologyTermsCreateCmd.Flags().StringArrayVar(&ontTermSynonyms, "synonym", nil, "Synonym phrase (repeatable)")
	catalogOntologyTermsCreateCmd.Flags().StringVar(&ontTermSource, "source", "manual", "Term source: manual, bundle, auto, ossie")
	catalogOntologyTermsCreateCmd.Flags().StringSliceVar(&ontTermMappings, "map", nil, "Table or column mapping in schema.table[.col] format (repeatable)")

	catalogOntologyTermsUpdateCmd.Flags().StringVar(&ontTermName, "name", "", "Updated term name")
	catalogOntologyTermsUpdateCmd.Flags().StringVar(&ontTermDescription, "description", "", "Updated term description")
	catalogOntologyTermsUpdateCmd.Flags().StringArrayVar(&ontTermSynonyms, "synonym", nil, "Updated synonym list (repeatable)")
	catalogOntologyTermsUpdateCmd.Flags().StringSliceVar(&ontTermMappings, "map", nil, "Updated mappings in schema.table[.col] format (repeatable)")

	// relationships create & update
	catalogOntologyRelationshipsCreateCmd.Flags().StringVar(&ontRelLeft, "left", "", "Left table (schema.table, required)")
	catalogOntologyRelationshipsCreateCmd.Flags().StringVar(&ontRelRight, "right", "", "Right table (schema.table, required)")
	catalogOntologyRelationshipsCreateCmd.Flags().StringSliceVar(&ontRelOn, "on", nil, "Join key specification: col or left_col=right_col (repeatable, required)")
	catalogOntologyRelationshipsCreateCmd.Flags().StringVar(&ontRelCardinality, "cardinality", "N:1", "Join cardinality: 1:1, 1:N, N:1, M:N")
	catalogOntologyRelationshipsCreateCmd.Flags().StringVar(&ontRelDescription, "description", "", "Relationship description")
	catalogOntologyRelationshipsCreateCmd.Flags().BoolVar(&ontRelVerified, "verified", false, "Mark relationship as verified by data")
	catalogOntologyRelationshipsCreateCmd.Flags().BoolVar(&ontRelDefault, "default", true, "Mark as default join path between these tables")

	catalogOntologyRelationshipsUpdateCmd.Flags().StringSliceVar(&ontRelOn, "on", nil, "Updated join keys: col or left_col=right_col (repeatable)")
	catalogOntologyRelationshipsUpdateCmd.Flags().StringVar(&ontRelCardinality, "cardinality", "", "Updated join cardinality: 1:1, 1:N, N:1, M:N")
	catalogOntologyRelationshipsUpdateCmd.Flags().StringVar(&ontRelDescription, "description", "", "Updated relationship description")
	catalogOntologyRelationshipsUpdateCmd.Flags().BoolVar(&ontRelVerified, "verified", false, "Whether relationship is verified by data")
	catalogOntologyRelationshipsUpdateCmd.Flags().BoolVar(&ontRelDefault, "default", true, "Whether relationship is the default join path")

	// metrics create & update
	catalogOntologyMetricsCreateCmd.Flags().StringVar(&ontMetricName, "name", "", "Metric display name (required)")
	catalogOntologyMetricsCreateCmd.Flags().StringVar(&ontMetricSQL, "sql", "", "Metric SQL expression (required)")
	catalogOntologyMetricsCreateCmd.Flags().StringVar(&ontMetricSlug, "slug", "", "Optional metric slug")
	catalogOntologyMetricsCreateCmd.Flags().StringVar(&ontMetricBaseTable, "base-table", "", "Base table (schema.table)")
	catalogOntologyMetricsCreateCmd.Flags().StringArrayVar(&ontMetricRequiredFilters, "required-filter", nil, "Required SQL WHERE predicate (repeatable)")
	catalogOntologyMetricsCreateCmd.Flags().StringVar(&ontMetricUnit, "unit", "", "Measurement unit (e.g., USD, %, hours)")
	catalogOntologyMetricsCreateCmd.Flags().StringSliceVar(&ontMetricTags, "tag", nil, "Metric tag (repeatable)")
	catalogOntologyMetricsCreateCmd.Flags().StringVar(&ontMetricDescription, "description", "", "Metric business definition")
	catalogOntologyMetricsCreateCmd.Flags().StringVar(&ontMetricExampleSQL, "example-sql", "", "Example SQL query using this metric")

	catalogOntologyMetricsUpdateCmd.Flags().StringVar(&ontMetricName, "name", "", "Updated metric name")
	catalogOntologyMetricsUpdateCmd.Flags().StringVar(&ontMetricSQL, "sql", "", "Updated metric SQL expression")
	catalogOntologyMetricsUpdateCmd.Flags().StringVar(&ontMetricBaseTable, "base-table", "", "Updated base table (schema.table)")
	catalogOntologyMetricsUpdateCmd.Flags().StringArrayVar(&ontMetricRequiredFilters, "required-filter", nil, "Updated required SQL WHERE predicate (repeatable)")
	catalogOntologyMetricsUpdateCmd.Flags().StringVar(&ontMetricUnit, "unit", "", "Updated unit")
	catalogOntologyMetricsUpdateCmd.Flags().StringSliceVar(&ontMetricTags, "tag", nil, "Updated tags (repeatable)")
	catalogOntologyMetricsUpdateCmd.Flags().StringVar(&ontMetricDescription, "description", "", "Updated description")
	catalogOntologyMetricsUpdateCmd.Flags().StringVar(&ontMetricExampleSQL, "example-sql", "", "Updated example SQL")

	// Register nested subcommands
	catalogOntologySettingsCmd.AddCommand(
		catalogOntologySettingsGetCmd,
		catalogOntologySettingsUpdateCmd,
	)
	catalogOntologyTableSemanticsCmd.AddCommand(catalogOntologyTableSemanticsSetCmd)
	catalogOntologyTermsCmd.AddCommand(
		catalogOntologyTermsListCmd,
		catalogOntologyTermsCreateCmd,
		catalogOntologyTermsUpdateCmd,
		catalogOntologyTermsDeleteCmd,
	)
	catalogOntologyRelationshipsCmd.AddCommand(
		catalogOntologyRelationshipsListCmd,
		catalogOntologyRelationshipsCreateCmd,
		catalogOntologyRelationshipsUpdateCmd,
		catalogOntologyRelationshipsDeleteCmd,
	)
	catalogOntologyMetricsCmd.AddCommand(
		catalogOntologyMetricsListCmd,
		catalogOntologyMetricsCreateCmd,
		catalogOntologyMetricsUpdateCmd,
		catalogOntologyMetricsDeleteCmd,
		catalogOntologyMetricsTestCmd,
	)

	// Register under catalogOntologyCmd
	catalogOntologyCmd.AddCommand(
		catalogOntologyGetCmd,
		catalogOntologyExportCmd,
		catalogOntologyImportCmd,
		catalogOntologyProfileCmd,
		catalogOntologyCompileCmd,
		catalogOntologyJobCmd,
		catalogOntologySettingsCmd,
		catalogOntologySearchCmd,
		catalogOntologyJoinPathsCmd,
		catalogOntologyTableSemanticsCmd,
		catalogOntologyTermsCmd,
		catalogOntologyRelationshipsCmd,
		catalogOntologyMetricsCmd,
		catalogOntologyCertifyCmd,
		catalogOntologyUncertifyCmd,
	)

	// Register under catalogCmd
	catalogCmd.AddCommand(catalogOntologyCmd)
}
