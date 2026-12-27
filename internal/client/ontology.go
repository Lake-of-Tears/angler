package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// OntologyAPIError represents a structured non-2xx error from the Lake of Tears Ontology API.
type OntologyAPIError struct {
	Action     string
	StatusCode int
	Detail     string
	Message    string
}

func (e *OntologyAPIError) Error() string {
	return e.Message
}

func parseFastAPIDetail(body []byte) string {
	trimmed := strings.TrimSpace(string(body))
	if trimmed == "" {
		return ""
	}
	var payload struct {
		Detail interface{} `json:"detail"`
	}
	if err := json.Unmarshal(body, &payload); err == nil && payload.Detail != nil {
		switch v := payload.Detail.(type) {
		case string:
			return strings.TrimSpace(v)
		default:
			if b, err := json.Marshal(v); err == nil {
				return string(b)
			}
		}
	}
	return trimmed
}

func newOntologyAPIError(action, catalogSlug string, statusCode int, body []byte) error {
	detail := parseFastAPIDetail(body)

	switch statusCode {
	case http.StatusNotFound:
		if detail == "" || strings.EqualFold(detail, "Not Found") {
			return &OntologyAPIError{
				Action:     action,
				StatusCode: statusCode,
				Detail:     detail,
				Message:    fmt.Sprintf("Ontology API not available on this Lake of Tears server (requires >= v1.0.0-build.852) (HTTP %d)", statusCode),
			}
		}
		return &OntologyAPIError{
			Action:     action,
			StatusCode: statusCode,
			Detail:     detail,
			Message:    fmt.Sprintf("%s failed (HTTP %d): %s", action, statusCode, detail),
		}
	case http.StatusForbidden:
		if detail == "" {
			detail = fmt.Sprintf("forbidden for catalog '%s'", catalogSlug)
		}
		return &OntologyAPIError{
			Action:     action,
			StatusCode: statusCode,
			Detail:     detail,
			Message:    fmt.Sprintf("%s failed (HTTP %d): %s", action, statusCode, detail),
		}
	case http.StatusServiceUnavailable:
		if detail == "" {
			detail = "LLM provider not configured or auto_compile_enabled is false"
		}
		return &OntologyAPIError{
			Action:     action,
			StatusCode: statusCode,
			Detail:     detail,
			Message:    fmt.Sprintf("%s failed (HTTP %d): %s", action, statusCode, detail),
		}
	default:
		if detail == "" {
			detail = http.StatusText(statusCode)
		}
		return &OntologyAPIError{
			Action:     action,
			StatusCode: statusCode,
			Detail:     detail,
			Message:    fmt.Sprintf("%s failed (HTTP %d): %s", action, statusCode, detail),
		}
	}
}

// -----------------------------------------------------------------------------
// Native Semantic & Ontology Layer API Models
// -----------------------------------------------------------------------------

// OntologyExampleQuery represents a natural-language question paired with SQL.
type OntologyExampleQuery struct {
	Question string `json:"question" yaml:"question"`
	SQL      string `json:"sql" yaml:"sql"`
}

// ColumnProfileUpsert updates semantic metadata for a single column.
type ColumnProfileUpsert struct {
	ColumnName   string  `json:"column_name" yaml:"column_name"`
	Description  *string `json:"description,omitempty" yaml:"description,omitempty"`
	Unit         *string `json:"unit,omitempty" yaml:"unit,omitempty"`
	SemanticRole *string `json:"semantic_role,omitempty" yaml:"semantic_role,omitempty"`
	Certified    *bool   `json:"certified,omitempty" yaml:"certified,omitempty"`
}

// ColumnProfileResponse represents profiled and semantic column metadata.
type ColumnProfileResponse struct {
	ID             string        `json:"id"`
	TableID        string        `json:"table_id"`
	ColumnName     string        `json:"column_name"`
	Description    *string       `json:"description,omitempty"`
	Unit           *string       `json:"unit,omitempty"`
	SemanticRole   *string       `json:"semantic_role,omitempty"`
	NullRate       *float64      `json:"null_rate,omitempty"`
	DistinctRatio  *float64      `json:"distinct_ratio,omitempty"`
	IsUnique       bool          `json:"is_unique"`
	DistinctValues []interface{} `json:"distinct_values,omitempty"`
	SampleValues   []interface{} `json:"sample_values,omitempty"`
	DateFormat     *string       `json:"date_format,omitempty"`
	Certified      bool          `json:"certified"`
	ProfiledAt     string        `json:"profiled_at,omitempty"`
	UpdatedAt      string        `json:"updated_at,omitempty"`
}

// TableSemanticsUpsert is the partial/full request payload for PUT /ontology/tables/{schema}/{table}.
type TableSemanticsUpsert struct {
	Description    *string                `json:"description,omitempty" yaml:"description,omitempty"`
	Grain          *string                `json:"grain,omitempty" yaml:"grain,omitempty"`
	PrimaryKeys    *[]string              `json:"primary_keys,omitempty" yaml:"primary_keys,omitempty"`
	Priority       *int                   `json:"priority,omitempty" yaml:"priority,omitempty"`
	Deprecated     *bool                  `json:"deprecated,omitempty" yaml:"deprecated,omitempty"`
	UseInstead     *string                `json:"use_instead,omitempty" yaml:"use_instead,omitempty"`
	BusinessRules  *[]string              `json:"business_rules,omitempty" yaml:"business_rules,omitempty"`
	ExampleQueries []OntologyExampleQuery `json:"example_queries,omitempty" yaml:"example_queries,omitempty"`
	Columns        []ColumnProfileUpsert  `json:"columns,omitempty" yaml:"columns,omitempty"`
	Certify        *bool                  `json:"certify,omitempty" yaml:"certify,omitempty"`
}

// TableSemanticsResponse represents table-level semantic metadata and column profiles.
type TableSemanticsResponse struct {
	ID                  string                   `json:"id,omitempty"`
	TableID             string                   `json:"table_id"`
	SchemaSlug          string                   `json:"schema_slug"`
	TableSlug           string                   `json:"table_slug"`
	TableName           string                   `json:"table_name"`
	Description         *string                  `json:"description,omitempty"`
	Grain               *string                  `json:"grain,omitempty"`
	PrimaryKeys         []string                 `json:"primary_keys"`
	Priority            int                      `json:"priority"`
	Deprecated          bool                     `json:"deprecated"`
	UseInstead          *string                  `json:"use_instead,omitempty"`
	BusinessRules       []string                 `json:"business_rules"`
	ExampleQueries      []map[string]interface{} `json:"example_queries"`
	ManagedBy           string                   `json:"managed_by"`
	CertificationStatus string                   `json:"certification_status"`
	CertifiedBy         string                   `json:"certified_by,omitempty"`
	CertifiedAt         string                   `json:"certified_at,omitempty"`
	ProfiledAt          string                   `json:"profiled_at,omitempty"`
	UpdatedAt           string                   `json:"updated_at,omitempty"`
	Columns             []ColumnProfileResponse  `json:"columns"`
}

// TermMappingInput maps a semantic term to a table or table column.
type TermMappingInput struct {
	TableID    string `json:"table_id,omitempty"`
	Table      string `json:"table,omitempty"`
	ColumnName string `json:"column_name,omitempty"`
}

// TermMappingResponse represents a resolved semantic term mapping.
type TermMappingResponse struct {
	ID         string `json:"id"`
	TableID    string `json:"table_id"`
	SchemaSlug string `json:"schema_slug,omitempty"`
	TableSlug  string `json:"table_slug,omitempty"`
	ColumnName string `json:"column_name,omitempty"`
}

// SemanticTermCreate is the payload for creating a semantic glossary term.
type SemanticTermCreate struct {
	Name        string             `json:"name"`
	Slug        string             `json:"slug,omitempty"`
	Description string             `json:"description,omitempty"`
	Synonyms    []string           `json:"synonyms,omitempty"`
	Source      string             `json:"source,omitempty"`
	Mappings    []TermMappingInput `json:"mappings,omitempty"`
}

// SemanticTermUpdate is the payload for updating a semantic glossary term.
type SemanticTermUpdate struct {
	Name        *string             `json:"name,omitempty"`
	Description *string             `json:"description,omitempty"`
	Synonyms    *[]string           `json:"synonyms,omitempty"`
	Mappings    *[]TermMappingInput `json:"mappings,omitempty"`
}

// SemanticTermResponse represents a catalog semantic term.
type SemanticTermResponse struct {
	ID                  string                `json:"id"`
	CatalogID           string                `json:"catalog_id"`
	Name                string                `json:"name"`
	Slug                string                `json:"slug"`
	Description         string                `json:"description"`
	Synonyms            []string              `json:"synonyms"`
	Source              string                `json:"source"`
	ManagedBy           string                `json:"managed_by"`
	CertificationStatus string                `json:"certification_status"`
	CertifiedBy         string                `json:"certified_by,omitempty"`
	CertifiedAt         string                `json:"certified_at,omitempty"`
	EmbeddingModel      string                `json:"embedding_model,omitempty"`
	HasEmbedding        bool                  `json:"has_embedding"`
	Mappings            []TermMappingResponse `json:"mappings"`
	UpdatedAt           string                `json:"updated_at,omitempty"`
}

// JoinKeySpec specifies a join condition between two tables.
type JoinKeySpec struct {
	LeftColumn  string `json:"left_column,omitempty"`
	RightColumn string `json:"right_column,omitempty"`
	Expression  string `json:"expression,omitempty"`
}

// SemanticRelationshipCreate is the payload for creating a semantic join relationship.
type SemanticRelationshipCreate struct {
	LeftTableID    string        `json:"left_table_id,omitempty"`
	RightTableID   string        `json:"right_table_id,omitempty"`
	LeftTable      string        `json:"left_table,omitempty"`
	RightTable     string        `json:"right_table,omitempty"`
	JoinKeys       []JoinKeySpec `json:"join_keys"`
	Cardinality    string        `json:"cardinality,omitempty"`
	Description    *string       `json:"description,omitempty"`
	VerifiedByData bool          `json:"verified_by_data"`
	IsDefault      bool          `json:"is_default"`
}

// SemanticRelationshipUpdate is the payload for updating a semantic relationship.
type SemanticRelationshipUpdate struct {
	JoinKeys       *[]JoinKeySpec `json:"join_keys,omitempty"`
	Cardinality    *string        `json:"cardinality,omitempty"`
	Description    *string        `json:"description,omitempty"`
	VerifiedByData *bool          `json:"verified_by_data,omitempty"`
	IsDefault      *bool          `json:"is_default,omitempty"`
}

// SemanticRelationshipResponse represents a catalog join relationship.
type SemanticRelationshipResponse struct {
	ID                  string        `json:"id"`
	CatalogID           string        `json:"catalog_id"`
	LeftTableID         string        `json:"left_table_id"`
	LeftTable           string        `json:"left_table"`
	RightTableID        string        `json:"right_table_id"`
	RightTable          string        `json:"right_table"`
	JoinKeys            []JoinKeySpec `json:"join_keys"`
	Cardinality         string        `json:"cardinality"`
	Description         *string       `json:"description,omitempty"`
	VerifiedByData      bool          `json:"verified_by_data"`
	IsDefault           bool          `json:"is_default"`
	ManagedBy           string        `json:"managed_by"`
	CertificationStatus string        `json:"certification_status"`
	CertifiedBy         string        `json:"certified_by,omitempty"`
	CertifiedAt         string        `json:"certified_at,omitempty"`
	UpdatedAt           string        `json:"updated_at,omitempty"`
}

// SemanticMetricCreate is the payload for creating a semantic metric.
type SemanticMetricCreate struct {
	Name            string   `json:"name"`
	Slug            string   `json:"slug,omitempty"`
	Description     string   `json:"description,omitempty"`
	BaseTableID     string   `json:"base_table_id,omitempty"`
	BaseTable       string   `json:"base_table,omitempty"`
	SQLExpression   string   `json:"sql_expression"`
	RequiredFilters []string `json:"required_filters,omitempty"`
	Unit            *string  `json:"unit,omitempty"`
	Tags            []string `json:"tags,omitempty"`
	ExampleSQL      *string  `json:"example_sql,omitempty"`
}

// SemanticMetricUpdate is the payload for updating a semantic metric.
type SemanticMetricUpdate struct {
	Name            *string   `json:"name,omitempty"`
	Description     *string   `json:"description,omitempty"`
	BaseTableID     *string   `json:"base_table_id,omitempty"`
	BaseTable       *string   `json:"base_table,omitempty"`
	SQLExpression   *string   `json:"sql_expression,omitempty"`
	RequiredFilters *[]string `json:"required_filters,omitempty"`
	Unit            *string   `json:"unit,omitempty"`
	Tags            *[]string `json:"tags,omitempty"`
	ExampleSQL      *string   `json:"example_sql,omitempty"`
}

// SemanticMetricResponse represents a catalog semantic metric.
type SemanticMetricResponse struct {
	ID                  string   `json:"id"`
	CatalogID           string   `json:"catalog_id"`
	Name                string   `json:"name"`
	Slug                string   `json:"slug"`
	Description         string   `json:"description"`
	BaseTableID         string   `json:"base_table_id,omitempty"`
	BaseTable           string   `json:"base_table,omitempty"`
	SQLExpression       string   `json:"sql_expression"`
	RequiredFilters     []string `json:"required_filters"`
	Unit                *string  `json:"unit,omitempty"`
	Tags                []string `json:"tags"`
	ExampleSQL          *string  `json:"example_sql,omitempty"`
	ManagedBy           string   `json:"managed_by"`
	CertificationStatus string   `json:"certification_status"`
	CertifiedBy         string   `json:"certified_by,omitempty"`
	CertifiedAt         string   `json:"certified_at,omitempty"`
	EmbeddingModel      string   `json:"embedding_model,omitempty"`
	HasEmbedding        bool     `json:"has_embedding"`
	UpdatedAt           string   `json:"updated_at,omitempty"`
}

// OntologySettingsResponse represents per-catalog ontology profiler/compiler settings.
type OntologySettingsResponse struct {
	CatalogID          string   `json:"catalog_id"`
	ProfilingEnabled   bool     `json:"profiling_enabled"`
	AutoCompileEnabled bool     `json:"auto_compile_enabled"`
	PIIColumnPatterns  []string `json:"pii_column_patterns"`
	LastProfiledAt     string   `json:"last_profiled_at,omitempty"`
	LastCompiledAt     string   `json:"last_compiled_at,omitempty"`
	UpdatedAt          string   `json:"updated_at,omitempty"`
}

// OntologySettingsUpdate represents partial updates to catalog ontology settings.
type OntologySettingsUpdate struct {
	ProfilingEnabled   *bool     `json:"profiling_enabled,omitempty"`
	AutoCompileEnabled *bool     `json:"auto_compile_enabled,omitempty"`
	PIIColumnPatterns  *[]string `json:"pii_column_patterns,omitempty"`
}

// CatalogOntologyPayload is the complete JSON payload returned by GET /{cat}/ontology?format=json.
type CatalogOntologyPayload struct {
	CatalogID     string                         `json:"catalog_id"`
	CatalogSlug   string                         `json:"catalog_slug"`
	CatalogName   string                         `json:"catalog_name"`
	Description   string                         `json:"description,omitempty"`
	AccessLevel   string                         `json:"access_level,omitempty"`
	Settings      OntologySettingsResponse       `json:"settings"`
	Tables        []TableSemanticsResponse       `json:"tables"`
	Terms         []SemanticTermResponse         `json:"terms"`
	Relationships []SemanticRelationshipResponse `json:"relationships"`
	Metrics       []SemanticMetricResponse       `json:"metrics"`
}

// OntologyImportRequest wraps raw YAML/JSON ontology content for POST /{cat}/ontology/import.
type OntologyImportRequest struct {
	Content interface{} `json:"content"`
}

// OntologyImportOptions configures query parameters for importing an ontology.
type OntologyImportOptions struct {
	Format                  string
	Replace                 bool
	ForceOverwriteCertified bool
}

// OntologyImportSummary summarizes the result of POST /{cat}/ontology/import.
type OntologyImportSummary struct {
	OK                      bool     `json:"ok"`
	Catalog                 string   `json:"catalog"`
	ManagedBy               string   `json:"managed_by"`
	Replace                 bool     `json:"replace"`
	ForceOverwriteCertified bool     `json:"force_overwrite_certified"`
	TablesUpserted          int      `json:"tables_upserted"`
	ColumnsUpserted         int      `json:"columns_upserted"`
	TermsUpserted           int      `json:"terms_upserted"`
	RelationshipsUpserted   int      `json:"relationships_upserted"`
	MetricsUpserted         int      `json:"metrics_upserted"`
	SkippedCertified        []string `json:"skipped_certified"`
	Warnings                []string `json:"warnings"`
	ImportedIDs             []string `json:"imported_ids"`
}

// OntologySearchResult represents a ranked match returned by GET /{cat}/ontology/search.
type OntologySearchResult struct {
	Kind                string                 `json:"kind"`
	ID                  string                 `json:"id"`
	Name                string                 `json:"name"`
	Slug                string                 `json:"slug"`
	Description         string                 `json:"description"`
	Score               float64                `json:"score"`
	CertificationStatus string                 `json:"certification_status"`
	Details             map[string]interface{} `json:"details"`
}

// OntologyJoinHop represents one edge in a resolved join path.
type OntologyJoinHop struct {
	RelationshipID      string  `json:"relationship_id"`
	FromTable           string  `json:"from_table"`
	ToTable             string  `json:"to_table"`
	On                  string  `json:"on"`
	Cardinality         string  `json:"cardinality"`
	VerifiedByData      bool    `json:"verified_by_data"`
	CertificationStatus string  `json:"certification_status"`
	Description         *string `json:"description,omitempty"`
}

// OntologyJoinPathResponse is the result of GET /{cat}/ontology/join-paths.
type OntologyJoinPathResponse struct {
	OK                 bool              `json:"ok"`
	Connected          bool              `json:"connected"`
	Error              string            `json:"error,omitempty"`
	DisconnectedTables []string          `json:"disconnected_tables,omitempty"`
	Tables             []string          `json:"tables"`
	Hops               []OntologyJoinHop `json:"hops"`
	JoinClauses        []string          `json:"join_clauses"`
	Notes              []string          `json:"notes,omitempty"`
}

// MetricTestResponse represents the DuckDB dry-run output of POST /{cat}/ontology/metrics/{id}/test.
type MetricTestResponse struct {
	OK          bool            `json:"ok"`
	SQL         string          `json:"sql"`
	Columns     []string        `json:"columns"`
	Rows        [][]interface{} `json:"rows"`
	RowCount    int             `json:"row_count"`
	ExecutionMs float64         `json:"execution_ms"`
	Error       *string         `json:"error,omitempty"`
}

// OntologyProfileRequest is the body for POST /{cat}/ontology/profile.
type OntologyProfileRequest struct {
	TableIDs []string `json:"table_ids,omitempty"`
	DryRun   bool     `json:"dry_run"`
}

// OntologyProfileTableResult represents one table entry in a profile response.
type OntologyProfileTableResult struct {
	TableID            string  `json:"table_id"`
	Table              string  `json:"table"`
	Status             string  `json:"status"`
	SampleRows         int     `json:"sample_rows,omitempty"`
	ColumnsProfiled    int     `json:"columns_profiled"`
	PIIColumnsRedacted int     `json:"pii_columns_redacted"`
	DurationMs         float64 `json:"duration_ms,omitempty"`
	Reason             string  `json:"reason,omitempty"`
}

// OntologyProfileSkipped represents a skipped/failed table in a profile response.
type OntologyProfileSkipped struct {
	TableID string `json:"table_id"`
	Table   string `json:"table"`
	Reason  string `json:"reason"`
}

// OntologyProfileResponse is the response from POST /{cat}/ontology/profile.
type OntologyProfileResponse struct {
	OK                 bool                         `json:"ok"`
	Catalog            string                       `json:"catalog"`
	DryRun             bool                         `json:"dry_run"`
	TablesTotal        int                          `json:"tables_total"`
	TablesProfiled     int                          `json:"tables_profiled"`
	ColumnsProfiled    int                          `json:"columns_profiled"`
	PIIColumnsRedacted int                          `json:"pii_columns_redacted"`
	Skipped            []OntologyProfileSkipped     `json:"skipped"`
	Results            []OntologyProfileTableResult `json:"results"`
	DurationMs         float64                      `json:"duration_ms"`
}

// OntologyCompileRequest is the body for POST /{cat}/ontology/compile.
type OntologyCompileRequest struct {
	TableIDs             []string `json:"table_ids,omitempty"`
	IncludeRelationships *bool    `json:"include_relationships,omitempty"`
	Sync                 bool     `json:"sync"`
}

// OntologyCompileJob represents the response of POST /{cat}/ontology/compile and GET /{cat}/ontology/jobs/{job_id}.
type OntologyCompileJob struct {
	JobID                  string   `json:"job_id"`
	CatalogID              string   `json:"catalog_id,omitempty"`
	CatalogSlug            string   `json:"catalog_slug,omitempty"`
	Status                 string   `json:"status"`
	TablesTotal            int      `json:"tables_total"`
	TablesDone             int      `json:"tables_done"`
	TablesSkippedCertified int      `json:"tables_skipped_certified"`
	TermsDrafted           int      `json:"terms_drafted"`
	MetricsDrafted         int      `json:"metrics_drafted"`
	RelationshipsVerified  int      `json:"relationships_verified"`
	RelationshipsRejected  int      `json:"relationships_rejected"`
	Warnings               []string `json:"warnings,omitempty"`
	Error                  *string  `json:"error,omitempty"`
	StartedAt              string   `json:"started_at,omitempty"`
	FinishedAt             string   `json:"finished_at,omitempty"`
}

// -----------------------------------------------------------------------------
// Client Methods (26 REST Endpoints)
// -----------------------------------------------------------------------------

func ontologyBasePath(catalogSlug string) string {
	return fmt.Sprintf("/api/catalogs/%s/ontology", url.PathEscape(catalogSlug))
}

// 1a. GetCatalogOntology fetches the full structured JSON ontology for a catalog.
func (c *Client) GetCatalogOntology(catalogSlug string) (*CatalogOntologyPayload, error) {
	path := ontologyBasePath(catalogSlug) + "?format=json"
	req, err := c.newRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get catalog ontology: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("get catalog ontology", catalogSlug, resp.StatusCode, body)
	}

	var out CatalogOntologyPayload
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse catalog ontology response: %w", err)
	}
	return &out, nil
}

// 1b. GetCatalogOntologyRaw fetches the catalog ontology in the requested format (json, toon, ossie, yaml).
func (c *Client) GetCatalogOntologyRaw(catalogSlug, format string) (string, error) {
	if format == "" {
		format = "json"
	}
	q := url.Values{}
	q.Set("format", format)
	path := ontologyBasePath(catalogSlug) + "?" + q.Encode()

	req, err := c.newRequest(http.MethodGet, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to get catalog ontology: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", newOntologyAPIError("get catalog ontology", catalogSlug, resp.StatusCode, body)
	}
	return string(body), nil
}

// 2. ExportCatalogOntology exports the catalog ontology in ossie, yaml, toon, or json format.
func (c *Client) ExportCatalogOntology(catalogSlug, format string) (string, error) {
	if format == "" {
		format = "ossie"
	}
	q := url.Values{}
	q.Set("format", format)
	path := ontologyBasePath(catalogSlug) + "/export?" + q.Encode()

	req, err := c.newRequest(http.MethodGet, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to export catalog ontology: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", newOntologyAPIError("export catalog ontology", catalogSlug, resp.StatusCode, body)
	}
	return string(body), nil
}

// 3. ImportCatalogOntology imports an Ossie YAML or JSON ontology payload into a catalog.
func (c *Client) ImportCatalogOntology(catalogSlug string, content interface{}, opts OntologyImportOptions) (*OntologyImportSummary, error) {
	format := opts.Format
	if format == "" {
		format = "ossie"
	}
	q := url.Values{}
	q.Set("format", format)
	q.Set("replace", strconv.FormatBool(opts.Replace))
	q.Set("force_overwrite_certified", strconv.FormatBool(opts.ForceOverwriteCertified))
	path := ontologyBasePath(catalogSlug) + "/import?" + q.Encode()

	req, err := c.newRequest(http.MethodPost, path, OntologyImportRequest{Content: content})
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to import catalog ontology: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, newOntologyAPIError("import catalog ontology", catalogSlug, resp.StatusCode, body)
	}

	var out OntologyImportSummary
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse ontology import summary: %w", err)
	}
	return &out, nil
}

// 4. SearchCatalogOntology performs hybrid semantic + lexical search across terms, metrics, and tables.
func (c *Client) SearchCatalogOntology(catalogSlug, query string, kinds []string, topK int) ([]OntologySearchResult, error) {
	q := url.Values{}
	q.Set("q", query)
	if len(kinds) > 0 {
		q.Set("kinds", strings.Join(kinds, ","))
	}
	if topK > 0 {
		q.Set("top_k", strconv.Itoa(topK))
	}
	path := ontologyBasePath(catalogSlug) + "/search?" + q.Encode()

	req, err := c.newRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to search catalog ontology: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("search catalog ontology", catalogSlug, resp.StatusCode, body)
	}

	var out []OntologySearchResult
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse ontology search results: %w", err)
	}
	return out, nil
}

// 5. GetOntologyJoinPaths resolves shortest verified join paths connecting 2+ tables.
func (c *Client) GetOntologyJoinPaths(catalogSlug string, tables []string) (*OntologyJoinPathResponse, error) {
	q := url.Values{}
	q.Set("tables", strings.Join(tables, ","))
	path := ontologyBasePath(catalogSlug) + "/join-paths?" + q.Encode()

	req, err := c.newRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get ontology join paths: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("get ontology join paths", catalogSlug, resp.StatusCode, body)
	}

	var out OntologyJoinPathResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse ontology join paths: %w", err)
	}
	return &out, nil
}

// 6. GetOntologySettings fetches ontology profiling/compilation settings for a catalog.
func (c *Client) GetOntologySettings(catalogSlug string) (*OntologySettingsResponse, error) {
	path := ontologyBasePath(catalogSlug) + "/settings"
	req, err := c.newRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get ontology settings: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("get ontology settings", catalogSlug, resp.StatusCode, body)
	}

	var out OntologySettingsResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse ontology settings: %w", err)
	}
	return &out, nil
}

// 7. UpdateOntologySettings updates ontology profiling/compilation settings for a catalog.
func (c *Client) UpdateOntologySettings(catalogSlug string, payload OntologySettingsUpdate) (*OntologySettingsResponse, error) {
	path := ontologyBasePath(catalogSlug) + "/settings"
	req, err := c.newRequest(http.MethodPut, path, payload)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to update ontology settings: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("update ontology settings", catalogSlug, resp.StatusCode, body)
	}

	var out OntologySettingsResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse updated ontology settings: %w", err)
	}
	return &out, nil
}

// 8. UpsertTableSemantics updates semantic metadata for a table and its columns.
func (c *Client) UpsertTableSemantics(catalogSlug, schemaSlug, tableSlug string, payload TableSemanticsUpsert) (*TableSemanticsResponse, error) {
	path := fmt.Sprintf("%s/tables/%s/%s",
		ontologyBasePath(catalogSlug),
		url.PathEscape(schemaSlug),
		url.PathEscape(tableSlug),
	)
	req, err := c.newRequest(http.MethodPut, path, payload)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to upsert table semantics: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("upsert table semantics", catalogSlug, resp.StatusCode, body)
	}

	var out TableSemanticsResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse table semantics response: %w", err)
	}
	return &out, nil
}

// 9. ListOntologyTerms lists all semantic terms in a catalog.
func (c *Client) ListOntologyTerms(catalogSlug string) ([]SemanticTermResponse, error) {
	path := ontologyBasePath(catalogSlug) + "/terms"
	req, err := c.newRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to list ontology terms: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("list ontology terms", catalogSlug, resp.StatusCode, body)
	}

	var out []SemanticTermResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse ontology terms: %w", err)
	}
	return out, nil
}

// 10. CreateOntologyTerm creates a new semantic term in a catalog.
func (c *Client) CreateOntologyTerm(catalogSlug string, payload SemanticTermCreate) (*SemanticTermResponse, error) {
	path := ontologyBasePath(catalogSlug) + "/terms"
	req, err := c.newRequest(http.MethodPost, path, payload)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create ontology term: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("create ontology term", catalogSlug, resp.StatusCode, body)
	}

	var out SemanticTermResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse created ontology term: %w", err)
	}
	return &out, nil
}

// 11. UpdateOntologyTerm updates an existing semantic term.
func (c *Client) UpdateOntologyTerm(catalogSlug, termID string, payload SemanticTermUpdate) (*SemanticTermResponse, error) {
	path := fmt.Sprintf("%s/terms/%s", ontologyBasePath(catalogSlug), url.PathEscape(termID))
	req, err := c.newRequest(http.MethodPut, path, payload)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to update ontology term: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("update ontology term", catalogSlug, resp.StatusCode, body)
	}

	var out SemanticTermResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse updated ontology term: %w", err)
	}
	return &out, nil
}

// 12. DeleteOntologyTerm deletes a semantic term by ID.
func (c *Client) DeleteOntologyTerm(catalogSlug, termID string) error {
	path := fmt.Sprintf("%s/terms/%s", ontologyBasePath(catalogSlug), url.PathEscape(termID))
	req, err := c.newRequest(http.MethodDelete, path, nil)
	if err != nil {
		return err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to delete ontology term: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return newOntologyAPIError("delete ontology term", catalogSlug, resp.StatusCode, body)
	}
	return nil
}

// 13. ListOntologyRelationships lists all semantic relationships in a catalog.
func (c *Client) ListOntologyRelationships(catalogSlug string) ([]SemanticRelationshipResponse, error) {
	path := ontologyBasePath(catalogSlug) + "/relationships"
	req, err := c.newRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to list ontology relationships: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("list ontology relationships", catalogSlug, resp.StatusCode, body)
	}

	var out []SemanticRelationshipResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse ontology relationships: %w", err)
	}
	return out, nil
}

// 14. CreateOntologyRelationship creates a new semantic relationship in a catalog.
func (c *Client) CreateOntologyRelationship(catalogSlug string, payload SemanticRelationshipCreate) (*SemanticRelationshipResponse, error) {
	path := ontologyBasePath(catalogSlug) + "/relationships"
	req, err := c.newRequest(http.MethodPost, path, payload)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create ontology relationship: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("create ontology relationship", catalogSlug, resp.StatusCode, body)
	}

	var out SemanticRelationshipResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse created ontology relationship: %w", err)
	}
	return &out, nil
}

// 15. UpdateOntologyRelationship updates an existing semantic relationship.
func (c *Client) UpdateOntologyRelationship(catalogSlug, relID string, payload SemanticRelationshipUpdate) (*SemanticRelationshipResponse, error) {
	path := fmt.Sprintf("%s/relationships/%s", ontologyBasePath(catalogSlug), url.PathEscape(relID))
	req, err := c.newRequest(http.MethodPut, path, payload)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to update ontology relationship: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("update ontology relationship", catalogSlug, resp.StatusCode, body)
	}

	var out SemanticRelationshipResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse updated ontology relationship: %w", err)
	}
	return &out, nil
}

// 16. DeleteOntologyRelationship deletes a semantic relationship by ID.
func (c *Client) DeleteOntologyRelationship(catalogSlug, relID string) error {
	path := fmt.Sprintf("%s/relationships/%s", ontologyBasePath(catalogSlug), url.PathEscape(relID))
	req, err := c.newRequest(http.MethodDelete, path, nil)
	if err != nil {
		return err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to delete ontology relationship: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return newOntologyAPIError("delete ontology relationship", catalogSlug, resp.StatusCode, body)
	}
	return nil
}

// 17. ListOntologyMetrics lists all semantic metrics in a catalog.
func (c *Client) ListOntologyMetrics(catalogSlug string) ([]SemanticMetricResponse, error) {
	path := ontologyBasePath(catalogSlug) + "/metrics"
	req, err := c.newRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to list ontology metrics: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("list ontology metrics", catalogSlug, resp.StatusCode, body)
	}

	var out []SemanticMetricResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse ontology metrics: %w", err)
	}
	return out, nil
}

// 18. CreateOntologyMetric creates a new semantic metric in a catalog.
func (c *Client) CreateOntologyMetric(catalogSlug string, payload SemanticMetricCreate) (*SemanticMetricResponse, error) {
	path := ontologyBasePath(catalogSlug) + "/metrics"
	req, err := c.newRequest(http.MethodPost, path, payload)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create ontology metric: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("create ontology metric", catalogSlug, resp.StatusCode, body)
	}

	var out SemanticMetricResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse created ontology metric: %w", err)
	}
	return &out, nil
}

// 19. UpdateOntologyMetric updates an existing semantic metric.
func (c *Client) UpdateOntologyMetric(catalogSlug, metricID string, payload SemanticMetricUpdate) (*SemanticMetricResponse, error) {
	path := fmt.Sprintf("%s/metrics/%s", ontologyBasePath(catalogSlug), url.PathEscape(metricID))
	req, err := c.newRequest(http.MethodPut, path, payload)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to update ontology metric: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("update ontology metric", catalogSlug, resp.StatusCode, body)
	}

	var out SemanticMetricResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse updated ontology metric: %w", err)
	}
	return &out, nil
}

// 20. DeleteOntologyMetric deletes a semantic metric by ID.
func (c *Client) DeleteOntologyMetric(catalogSlug, metricID string) error {
	path := fmt.Sprintf("%s/metrics/%s", ontologyBasePath(catalogSlug), url.PathEscape(metricID))
	req, err := c.newRequest(http.MethodDelete, path, nil)
	if err != nil {
		return err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to delete ontology metric: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return newOntologyAPIError("delete ontology metric", catalogSlug, resp.StatusCode, body)
	}
	return nil
}

// 21. TestOntologyMetric executes a dry-run DuckDB SQL test for a semantic metric.
func (c *Client) TestOntologyMetric(catalogSlug, metricID string) (*MetricTestResponse, error) {
	path := fmt.Sprintf("%s/metrics/%s/test", ontologyBasePath(catalogSlug), url.PathEscape(metricID))
	req, err := c.newRequest(http.MethodPost, path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to test ontology metric: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("test ontology metric", catalogSlug, resp.StatusCode, body)
	}

	var out MetricTestResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse metric test response: %w", err)
	}
	return &out, nil
}

// 22. CertifyOntologyItem certifies an ontology item (table, term, relationship, metric).
func (c *Client) CertifyOntologyItem(catalogSlug, kind, itemID string) (map[string]interface{}, error) {
	path := fmt.Sprintf("%s/%s/%s/certify",
		ontologyBasePath(catalogSlug),
		url.PathEscape(kind),
		url.PathEscape(itemID),
	)
	req, err := c.newRequest(http.MethodPost, path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to certify ontology item: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("certify ontology item", catalogSlug, resp.StatusCode, body)
	}

	var out map[string]interface{}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse certify response: %w", err)
	}
	return out, nil
}

// 23. UncertifyOntologyItem reverts an ontology item's certification back to draft.
func (c *Client) UncertifyOntologyItem(catalogSlug, kind, itemID string) (map[string]interface{}, error) {
	path := fmt.Sprintf("%s/%s/%s/uncertify",
		ontologyBasePath(catalogSlug),
		url.PathEscape(kind),
		url.PathEscape(itemID),
	)
	req, err := c.newRequest(http.MethodPost, path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to uncertify ontology item: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("uncertify ontology item", catalogSlug, resp.StatusCode, body)
	}

	var out map[string]interface{}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse uncertify response: %w", err)
	}
	return out, nil
}

// 24. ProfileCatalogOntology runs deterministic column profiling on a catalog or subset of table IDs.
func (c *Client) ProfileCatalogOntology(catalogSlug string, payload OntologyProfileRequest) (*OntologyProfileResponse, error) {
	path := ontologyBasePath(catalogSlug) + "/profile"
	req, err := c.newRequest(http.MethodPost, path, payload)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to profile catalog ontology: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("profile catalog ontology", catalogSlug, resp.StatusCode, body)
	}

	var out OntologyProfileResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse ontology profile response: %w", err)
	}
	return &out, nil
}

// 25. CompileCatalogOntology starts (or synchronously runs) LLM ontology auto-compilation.
func (c *Client) CompileCatalogOntology(catalogSlug string, payload OntologyCompileRequest) (*OntologyCompileJob, error) {
	path := ontologyBasePath(catalogSlug) + "/compile"
	req, err := c.newRequest(http.MethodPost, path, payload)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to compile catalog ontology: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return nil, newOntologyAPIError("compile catalog ontology", catalogSlug, resp.StatusCode, body)
	}

	var out OntologyCompileJob
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse ontology compile response: %w", err)
	}
	return &out, nil
}

// 26. GetOntologyCompileJob fetches the status of an async ontology compile job.
func (c *Client) GetOntologyCompileJob(catalogSlug, jobID string) (*OntologyCompileJob, error) {
	path := fmt.Sprintf("%s/jobs/%s", ontologyBasePath(catalogSlug), url.PathEscape(jobID))
	req, err := c.newRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get ontology compile job: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, newOntologyAPIError("get ontology compile job", catalogSlug, resp.StatusCode, body)
	}

	var out OntologyCompileJob
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("failed to parse ontology compile job: %w", err)
	}
	return &out, nil
}
