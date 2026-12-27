package cmd

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Lake-of-Tears/angler/internal/client"
	"github.com/Lake-of-Tears/angler/internal/ui"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func resetFlagsRecursive(cmd *cobra.Command) {
	resetFlagSet := func(fs *pflag.FlagSet) {
		fs.VisitAll(func(f *pflag.Flag) {
			f.Changed = false
			if sv, ok := f.Value.(pflag.SliceValue); ok {
				_ = sv.Replace(nil)
			} else {
				_ = f.Value.Set(f.DefValue)
			}
		})
	}
	resetFlagSet(cmd.Flags())
	resetFlagSet(cmd.PersistentFlags())
	for _, sub := range cmd.Commands() {
		resetFlagsRecursive(sub)
	}
}

func executeOntologyCommand(t *testing.T, endpointURL string, tty bool, stdin io.Reader, args ...string) (string, string, int) {
	t.Helper()
	var outBuf, errBuf bytes.Buffer
	origOut := ui.OutWriter
	origErr := ui.ErrWriter
	ui.OutWriter = &outBuf
	ui.ErrWriter = &errBuf
	ui.SetTTYOverrides(&tty, &tty)

	resetFlagsRecursive(catalogOntologyCmd)
	jsonOutput = false
	yamlOutput = false
	toonOutput = false
	outputFlag = ""
	nonInteractive = false
	assumeYes = false
	forceExec = false

	if stdin != nil {
		rootCmd.SetIn(stdin)
	} else {
		rootCmd.SetIn(strings.NewReader(""))
	}

	defer func() {
		ui.OutWriter = origOut
		ui.ErrWriter = origErr
		ui.SetTTYOverrides(nil, nil)
		rootCmd.SetArgs(nil)
		rootCmd.SetIn(os.Stdin)
		endpoint = ""
		token = ""
	}()

	cmdArgs := []string{"--endpoint", endpointURL, "--token", "test-token"}
	cmdArgs = append(cmdArgs, args...)
	rootCmd.SetArgs(cmdArgs)
	code := ExecuteRoot()
	return outBuf.String(), errBuf.String(), code
}

func TestOntologyCommandsRegistered(t *testing.T) {
	var ontCmd *cobra.Command
	for _, c := range catalogCmd.Commands() {
		if c.Name() == "ontology" {
			ontCmd = c
			break
		}
	}
	if ontCmd == nil {
		t.Fatal("expected 'ontology' command under catalogCmd")
	}

	hasAlias := false
	for _, a := range ontCmd.Aliases {
		if a == "ont" {
			hasAlias = true
		}
	}
	if !hasAlias {
		t.Errorf("expected alias 'ont' on catalogOntologyCmd")
	}

	subMap := map[string]*cobra.Command{}
	for _, sc := range ontCmd.Commands() {
		subMap[sc.Name()] = sc
	}

	expectedTop := []string{
		"get", "export", "import", "profile", "compile", "job",
		"settings", "search", "join-paths", "table-semantics",
		"terms", "relationships", "metrics", "certify", "uncertify",
	}
	for _, name := range expectedTop {
		if _, ok := subMap[name]; !ok {
			t.Errorf("expected subcommand %q under catalog ontology", name)
		}
	}

	checkNested := func(parent string, children []string) {
		p := subMap[parent]
		if p == nil {
			return
		}
		m := map[string]bool{}
		for _, c := range p.Commands() {
			m[c.Name()] = true
		}
		for _, child := range children {
			if !m[child] {
				t.Errorf("expected subcommand %q under %q", child, parent)
			}
		}
	}

	checkNested("settings", []string{"get", "update"})
	checkNested("table-semantics", []string{"set"})
	checkNested("terms", []string{"list", "create", "update", "delete"})
	checkNested("relationships", []string{"list", "create", "update", "delete"})
	checkNested("metrics", []string{"list", "create", "update", "delete", "test"})
}

func TestOntologyGetFormatsAndTable(t *testing.T) {
	desc := "Daily store POS sales"
	grain := "One row per store per day"
	unit := "USD"

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/catalogs/tmd_291_dev/ontology" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		switch r.URL.Query().Get("format") {
		case "json":
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(client.CatalogOntologyPayload{
				CatalogID:   "cat-1",
				CatalogSlug: "tmd_291_dev",
				CatalogName: "TMD 291 Dev",
				AccessLevel: "owner",
				Settings: client.OntologySettingsResponse{
					CatalogID:      "cat-1",
					LastProfiledAt: "2026-12-27T10:00:00Z",
					LastCompiledAt: "2026-12-27T11:00:00Z",
				},
				Tables: []client.TableSemanticsResponse{
					{
						TableID:             "tbl-1",
						SchemaSlug:          "silver",
						TableSlug:           "fact_pos_daily_sales",
						TableName:           "fact_pos_daily_sales",
						Description:         &desc,
						Grain:               &grain,
						Priority:            1,
						CertificationStatus: "certified",
						Columns: []client.ColumnProfileResponse{
							{ID: "c1", TableID: "tbl-1", ColumnName: "channel", DistinctValues: []interface{}{"dine_in", "delivery"}},
						},
					},
				},
				Metrics: []client.SemanticMetricResponse{
					{
						ID:                  "m-1",
						Name:                "True Labor Cost",
						Slug:                "true_labor_cost",
						SQLExpression:       "SUM(hourly_cost) + 151.10",
						Unit:                &unit,
						CertificationStatus: "certified",
					},
				},
			})
		case "toon":
			w.Header().Set("Content-Type", "text/plain")
			io.WriteString(w, "catalog: tmd_291_dev\ntables[1]: silver.fact_pos_daily_sales\n")
		case "ossie", "yaml":
			w.Header().Set("Content-Type", "application/x-yaml")
			io.WriteString(w, "version: ossie/v1\ncatalog: tmd_291_dev\n")
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer ts.Close()

	// Table output (TTY)
	stdout, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ont", "get", "tmd_291_dev")
	if code != ui.ExitOK {
		t.Fatalf("table get failed: code=%d stderr=%s", code, stderr)
	}
	if !strings.Contains(stdout, "tmd_291_dev") || !strings.Contains(stdout, "1 total (1 certified)") || !strings.Contains(stdout, "1 profiled") || !strings.Contains(stdout, "true_labor_cost") {
		t.Errorf("unexpected table summary output:\n%s", stdout)
	}

	// Global --json output
	stdout, stderr, code = executeOntologyCommand(t, ts.URL, false, nil, "catalog", "ontology", "get", "tmd_291_dev", "--json")
	if code != ui.ExitOK {
		t.Fatalf("json get failed: code=%d stderr=%s", code, stderr)
	}
	var parsed client.CatalogOntologyPayload
	if err := json.Unmarshal([]byte(stdout), &parsed); err != nil {
		t.Fatalf("expected clean JSON stdout, got error %v\nstdout=%s", err, stdout)
	}
	if parsed.CatalogSlug != "tmd_291_dev" {
		t.Errorf("unexpected catalog_slug %q", parsed.CatalogSlug)
	}

	// Global --toon output (raw backend TOON, zero banner noise)
	stdout, stderr, code = executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "get", "tmd_291_dev", "--toon")
	if code != ui.ExitOK {
		t.Fatalf("toon get failed: code=%d stderr=%s", code, stderr)
	}
	if stdout != "catalog: tmd_291_dev\ntables[1]: silver.fact_pos_daily_sales\n" {
		t.Errorf("expected raw TOON output without noise, got %q", stdout)
	}

	// Global --yaml output (raw backend YAML)
	stdout, stderr, code = executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "get", "tmd_291_dev", "--yaml")
	if code != ui.ExitOK {
		t.Fatalf("yaml get failed: code=%d stderr=%s", code, stderr)
	}
	if stdout != "version: ossie/v1\ncatalog: tmd_291_dev\n" {
		t.Errorf("expected raw YAML output, got %q", stdout)
	}

	// Explicit --format ossie
	stdout, stderr, code = executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "get", "tmd_291_dev", "--format", "ossie")
	if code != ui.ExitOK || !strings.Contains(stdout, "version: ossie/v1") {
		t.Fatalf("--format ossie failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestOntologyExportAndImport(t *testing.T) {
	var lastImportQuery string
	var lastImportContent interface{}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/main/ontology/export":
			w.Header().Set("Content-Type", "application/x-yaml")
			io.WriteString(w, "version: ossie/v1\ncatalog: main\n")
		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/main/ontology/import":
			lastImportQuery = r.URL.RawQuery
			var body client.OntologyImportRequest
			json.NewDecoder(r.Body).Decode(&body)
			lastImportContent = body.Content
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(client.OntologyImportSummary{
				OK:                    true,
				Catalog:               "main",
				ManagedBy:             "ui",
				Replace:               r.URL.Query().Get("replace") == "true",
				TablesUpserted:        2,
				ColumnsUpserted:       8,
				TermsUpserted:         3,
				RelationshipsUpserted: 1,
				MetricsUpserted:       2,
				SkippedCertified:      []string{"metric:true_labor"},
				Warnings:              []string{"unknown column silver.sales.legacy_col"},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	// Export to stdout
	stdout, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "export", "main")
	if code != ui.ExitOK || stdout != "version: ossie/v1\ncatalog: main\n" {
		t.Fatalf("export stdout failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	// Export to file (--out) — stdout must remain clean, confirmation goes to stderr
	outPath := filepath.Join(t.TempDir(), "nested", "main_ossie.yaml")
	stdout, stderr, code = executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "export", "main", "--out", outPath)
	if code != ui.ExitOK {
		t.Fatalf("export --out failed: code=%d stderr=%s", code, stderr)
	}
	if stdout != "" {
		t.Errorf("expected empty stdout when exporting to file, got %q", stdout)
	}
	if !strings.Contains(stderr, outPath) {
		t.Errorf("expected confirmation on stderr mentioning %s, got %q", outPath, stderr)
	}
	fileBytes, err := os.ReadFile(outPath)
	if err != nil || string(fileBytes) != "version: ossie/v1\ncatalog: main\n" {
		t.Fatalf("exported file mismatch: err=%v content=%q", err, string(fileBytes))
	}

	// Import from file with --replace -y and verify skipped_certified + warnings in table mode
	stdout, stderr, code = executeOntologyCommand(t, ts.URL, true, nil,
		"catalog", "ontology", "import", "main", "-f", outPath, "--replace", "-y",
	)
	if code != ui.ExitOK {
		t.Fatalf("import file failed: code=%d stderr=%s", code, stderr)
	}
	if !strings.Contains(lastImportQuery, "format=ossie") || !strings.Contains(lastImportQuery, "replace=true") {
		t.Errorf("unexpected import query: %s", lastImportQuery)
	}
	if !strings.Contains(stdout, "metric:true_labor") || !strings.Contains(stdout, "unknown column silver.sales.legacy_col") {
		t.Errorf("expected skipped_certified and warnings in table output, got:\n%s", stdout)
	}

	// Import from stdin (-f -) with JSON auto-detection
	stdinJSON := `{"tables": [], "terms": []}`
	stdout, stderr, code = executeOntologyCommand(t, ts.URL, false, strings.NewReader(stdinJSON),
		"catalog", "ontology", "import", "main", "-f", "-", "--json",
	)
	if code != ui.ExitOK {
		t.Fatalf("import stdin failed: code=%d stderr=%s", code, stderr)
	}
	if !strings.Contains(lastImportQuery, "format=json") {
		t.Errorf("expected auto-detected format=json for JSON stdin, got %s", lastImportQuery)
	}
	if _, ok := lastImportContent.(map[string]interface{}); !ok {
		t.Errorf("expected decoded JSON object content, got %T", lastImportContent)
	}
}

func TestOntologyProfileBatchedRetryAndFilters(t *testing.T) {
	var mu sync.Mutex
	var batchCalls [][]string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/bigcat/ontology":
			json.NewEncoder(w).Encode(client.CatalogOntologyPayload{
				CatalogID:   "cat-big",
				CatalogSlug: "bigcat",
				Tables: []client.TableSemanticsResponse{
					{TableID: "t1", SchemaSlug: "silver", TableSlug: "a"},
					{TableID: "t2", SchemaSlug: "silver", TableSlug: "b", ProfiledAt: "2026-12-20T00:00:00Z"},
					{TableID: "t3", SchemaSlug: "silver", TableSlug: "c"},
					{TableID: "t4", SchemaSlug: "silver", TableSlug: "bad_table"},
					{TableID: "t5", SchemaSlug: "silver", TableSlug: "e"},
					{TableID: "t6", SchemaSlug: "bronze", TableSlug: "raw_x"},
				},
			})

		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/bigcat/ontology/profile":
			var req client.OntologyProfileRequest
			json.NewDecoder(r.Body).Decode(&req)

			mu.Lock()
			batchCalls = append(batchCalls, req.TableIDs)
			mu.Unlock()

			// Simulate 504 timeout whenever bad_table (t4) is in the request
			for _, id := range req.TableIDs {
				if id == "t4" {
					w.WriteHeader(http.StatusGatewayTimeout)
					io.WriteString(w, "504 Gateway Time-out")
					return
				}
			}

			json.NewEncoder(w).Encode(client.OntologyProfileResponse{
				OK:              true,
				Catalog:         "bigcat",
				DryRun:          req.DryRun,
				TablesTotal:     len(req.TableIDs),
				TablesProfiled:  len(req.TableIDs),
				ColumnsProfiled: len(req.TableIDs) * 4,
			})

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	// Filter --schema silver --only-unprofiled --batch-size 2:
	// Eligible tables: t1, t3, t4, t5 (t2 already profiled, t6 in bronze).
	// Batch 1: [t1, t3] -> ok (2 tables, 8 cols)
	// Batch 2: [t4, t5] -> 504 -> retries [t4] (504 -> failed) and [t5] (ok -> 1 table, 4 cols)
	stdout, stderr, code := executeOntologyCommand(t, ts.URL, false, nil,
		"catalog", "ontology", "profile", "bigcat",
		"--schema", "silver", "--only-unprofiled", "--batch-size", "2", "--json",
	)
	if code == ui.ExitOK {
		t.Fatalf("expected non-zero exit code when one table fails, got 0")
	}
	if !strings.Contains(stderr, "Profiling batch 1/2") || !strings.Contains(stderr, "retrying 2 tables individually") {
		t.Errorf("expected batch progress & retry messages on stderr, got:\n%s", stderr)
	}

	var agg OntologyProfileAggregate
	if err := json.Unmarshal([]byte(stdout), &agg); err != nil {
		t.Fatalf("expected clean JSON aggregate on stdout, err=%v\nstdout=%s", err, stdout)
	}
	if agg.TablesTotal != 4 || agg.TablesProfiled != 3 || agg.ColumnsProfiled != 12 || len(agg.FailedTables) != 1 || agg.FailedTables[0].TableID != "t4" {
		t.Errorf("unexpected profile aggregate: %+v", agg)
	}
	if len(batchCalls) != 4 {
		t.Errorf("expected 4 POST /profile calls ([t1,t3], [t4,t5], [t4], [t5]), got %v", batchCalls)
	}

	// Unbatched mode (--batch-size 0)
	batchCalls = nil
	stdout, stderr, code = executeOntologyCommand(t, ts.URL, false, nil,
		"catalog", "ontology", "profile", "bigcat", "--table-id", "t1", "--batch-size", "0", "--dry-run", "--json",
	)
	if code != ui.ExitOK {
		t.Fatalf("unbatched profile failed: code=%d stderr=%s", code, stderr)
	}
	if len(batchCalls) != 1 || len(batchCalls[0]) != 1 || batchCalls[0][0] != "t1" {
		t.Errorf("expected single unbatched call for [t1], got %v", batchCalls)
	}
}

func TestOntologyCompileWatchAndJobAnd503(t *testing.T) {
	pollCount := 0
	failMode := false
	errText := "LLM rate limit exceeded"

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/main/ontology/compile":
			json.NewEncoder(w).Encode(client.OntologyCompileJob{
				JobID:       "job-1",
				CatalogSlug: "main",
				Status:      "queued",
				TablesTotal: 2,
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/main/ontology/jobs/job-1":
			pollCount++
			if failMode {
				json.NewEncoder(w).Encode(client.OntologyCompileJob{
					JobID:       "job-1",
					CatalogSlug: "main",
					Status:      "failed",
					Error:       &errText,
				})
				return
			}
			switch pollCount {
			case 1:
				json.NewEncoder(w).Encode(client.OntologyCompileJob{JobID: "job-1", Status: "queued", TablesTotal: 2, TablesDone: 0})
			case 2:
				json.NewEncoder(w).Encode(client.OntologyCompileJob{JobID: "job-1", Status: "running", TablesTotal: 2, TablesDone: 1})
			default:
				json.NewEncoder(w).Encode(client.OntologyCompileJob{JobID: "job-1", Status: "completed", TablesTotal: 2, TablesDone: 2, TermsDrafted: 4})
			}
		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/nollm/ontology/compile":
			w.WriteHeader(http.StatusServiceUnavailable)
			io.WriteString(w, `{"detail":"No LLM provider configured"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	// compile --watch (queued -> running -> completed)
	stdout, stderr, code := executeOntologyCommand(t, ts.URL, true, nil,
		"catalog", "ontology", "compile", "main", "--watch", "--poll-interval", "1ms",
	)
	if code != ui.ExitOK {
		t.Fatalf("compile --watch failed: code=%d stderr=%s", code, stderr)
	}
	if pollCount != 3 || !strings.Contains(stdout, "completed") || !strings.Contains(stdout, "Terms Drafted:            4") {
		t.Errorf("unexpected watch result: polls=%d stdout=%s stderr=%s", pollCount, stdout, stderr)
	}

	// compile --watch failing job returns non-zero exit code
	failMode = true
	_, stderr, code = executeOntologyCommand(t, ts.URL, false, nil,
		"catalog", "ontology", "compile", "main", "--watch", "--poll-interval", "1ms", "--json",
	)
	if code == ui.ExitOK || !strings.Contains(stderr, "LLM rate limit exceeded") {
		t.Errorf("expected non-zero exit and error message on failed compile job, code=%d stderr=%s", code, stderr)
	}

	// job inspect directly
	failMode = false
	stdout, stderr, code = executeOntologyCommand(t, ts.URL, false, nil,
		"catalog", "ontology", "job", "main", "job-1", "--json",
	)
	if code != ui.ExitOK || !strings.Contains(stdout, `"status": "completed"`) {
		t.Errorf("job inspect failed: code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}

	// 503 actionable error
	_, stderr, code = executeOntologyCommand(t, ts.URL, true, nil,
		"catalog", "ontology", "compile", "nollm",
	)
	if code == ui.ExitOK || !strings.Contains(stderr, "LLM provider") || !strings.Contains(stderr, "auto_compile_enabled") {
		t.Errorf("expected actionable 503 error, code=%d stderr=%s", code, stderr)
	}
}

func TestOntologySearchJoinPathsSettingsAndTableSemantics(t *testing.T) {
	var lastSettingsBody map[string]interface{}
	var lastTableSemBody client.TableSemanticsUpsert

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/main/ontology/search":
			json.NewEncoder(w).Encode([]client.OntologySearchResult{
				{Kind: "metric", ID: "m1", Name: "True Labor", Slug: "true_labor", Description: "Hourly + GM salary", Score: 0.95, CertificationStatus: "certified"},
			})

		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/main/ontology/join-paths":
			json.NewEncoder(w).Encode(client.OntologyJoinPathResponse{
				OK:        true,
				Connected: true,
				Tables:    strings.Split(r.URL.Query().Get("tables"), ","),
				Hops: []client.OntologyJoinHop{
					{FromTable: "silver.sales", ToTable: "silver.labor", Cardinality: "1:N", On: "silver.sales.dt = silver.labor.dt", VerifiedByData: true, CertificationStatus: "certified"},
				},
				JoinClauses: []string{"JOIN silver.labor ON silver.sales.dt = silver.labor.dt"},
				Notes:       []string{"Caution: 1:N join"},
			})

		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/main/ontology/settings":
			json.NewEncoder(w).Encode(client.OntologySettingsResponse{
				CatalogID:          "cat-1",
				ProfilingEnabled:   true,
				AutoCompileEnabled: false,
				PIIColumnPatterns:  []string{"ssn"},
			})

		case r.Method == http.MethodPut && r.URL.Path == "/api/catalogs/main/ontology/settings":
			lastSettingsBody = map[string]interface{}{}
			json.NewDecoder(r.Body).Decode(&lastSettingsBody)
			json.NewEncoder(w).Encode(client.OntologySettingsResponse{
				CatalogID:          "cat-1",
				ProfilingEnabled:   true,
				AutoCompileEnabled: true,
				PIIColumnPatterns:  []string{"ssn", "dob"},
			})

		case r.Method == http.MethodPut && r.URL.Path == "/api/catalogs/main/ontology/tables/silver/sales":
			lastTableSemBody = client.TableSemanticsUpsert{}
			json.NewDecoder(r.Body).Decode(&lastTableSemBody)
			json.NewEncoder(w).Encode(client.TableSemanticsResponse{
				TableID:             "tbl-1",
				SchemaSlug:          "silver",
				TableSlug:           "sales",
				TableName:           "sales",
				Description:         lastTableSemBody.Description,
				Priority:            1,
				CertificationStatus: "certified",
			})

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	// Search: table, --yaml, --toon
	stdout, stderr, code := executeOntologyCommand(t, ts.URL, true, nil,
		"catalog", "ontology", "search", "main", "true labor", "--kinds", "metric,term", "--top-k", "5",
	)
	if code != ui.ExitOK || !strings.Contains(stdout, "true_labor") || !strings.Contains(stdout, "0.950") {
		t.Fatalf("search table failed: code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	stdout, _, code = executeOntologyCommand(t, ts.URL, true, nil,
		"catalog", "ontology", "search", "main", "true labor", "--yaml",
	)
	if code != ui.ExitOK || !strings.Contains(stdout, "slug: true_labor") {
		t.Fatalf("search --yaml failed: code=%d stdout=%s", code, stdout)
	}
	stdout, _, code = executeOntologyCommand(t, ts.URL, true, nil,
		"catalog", "ontology", "search", "main", "true labor", "--toon",
	)
	if code != ui.ExitOK || !strings.Contains(stdout, "true_labor") {
		t.Fatalf("search --toon failed: code=%d stdout=%s", code, stdout)
	}

	// Join paths: multi-arg & comma-separated + validation error for 1 table
	stdout, stderr, code = executeOntologyCommand(t, ts.URL, true, nil,
		"catalog", "ontology", "join-paths", "main", "silver.sales", "silver.labor",
	)
	if code != ui.ExitOK || !strings.Contains(stdout, "JOIN silver.labor") || !strings.Contains(stdout, "1:N") {
		t.Fatalf("join-paths multi-arg failed: code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	_, stderr, code = executeOntologyCommand(t, ts.URL, true, nil,
		"catalog", "ontology", "join-paths", "main", "silver.only_one",
	)
	if code != ui.ExitUsageError || !strings.Contains(stderr, "at least 2 tables") {
		t.Errorf("expected usage error for <2 tables, code=%d stderr=%s", code, stderr)
	}

	// Settings get & partial update
	stdout, _, code = executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "settings", "get", "main")
	if code != ui.ExitOK || !strings.Contains(stdout, "Profiling Enabled") {
		t.Fatalf("settings get failed: code=%d stdout=%s", code, stdout)
	}
	_, stderr, code = executeOntologyCommand(t, ts.URL, false, nil,
		"catalog", "ontology", "settings", "update", "main", "--auto-compile-enabled=true", "--pii-pattern", "ssn", "--pii-pattern", "dob",
	)
	if code != ui.ExitOK {
		t.Fatalf("settings update failed: code=%d stderr=%s", code, stderr)
	}
	if _, hasProf := lastSettingsBody["profiling_enabled"]; hasProf {
		t.Errorf("did not expect unmodified profiling_enabled in partial update: %+v", lastSettingsBody)
	}
	if lastSettingsBody["auto_compile_enabled"] != true {
		t.Errorf("expected auto_compile_enabled=true, got %+v", lastSettingsBody)
	}

	// Table semantics: partial flags + --file + priority validation
	stdout, stderr, code = executeOntologyCommand(t, ts.URL, true, nil,
		"catalog", "ontology", "table-semantics", "set", "main", "silver", "sales",
		"--description", "POS daily sales", "--priority", "1", "--business-rule", "Exclude voids, refunds", "--certify",
	)
	if code != ui.ExitOK || !strings.Contains(stdout, "silver.sales") {
		t.Fatalf("table-semantics set failed: code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	if lastTableSemBody.BusinessRules == nil || len(*lastTableSemBody.BusinessRules) != 1 || (*lastTableSemBody.BusinessRules)[0] != "Exclude voids, refunds" {
		t.Errorf("expected business-rule with comma preserved intact, got %+v", lastTableSemBody.BusinessRules)
	}

	// Table semantics from YAML file
	yamlPath := filepath.Join(t.TempDir(), "table_sem.yaml")
	os.WriteFile(yamlPath, []byte("description: From YAML\npriority: 1\ncolumns:\n  - column_name: net_sales\n    unit: USD\n"), 0644)
	_, stderr, code = executeOntologyCommand(t, ts.URL, false, nil,
		"catalog", "ontology", "table-semantics", "set", "main", "silver", "sales", "-f", yamlPath,
	)
	if code != ui.ExitOK || len(lastTableSemBody.Columns) != 1 || lastTableSemBody.Columns[0].ColumnName != "net_sales" {
		t.Fatalf("table-semantics --file failed: code=%d stderr=%s body=%+v", code, stderr, lastTableSemBody)
	}

	// Invalid priority client-side validation
	_, stderr, code = executeOntologyCommand(t, ts.URL, true, nil,
		"catalog", "ontology", "table-semantics", "set", "main", "silver", "sales", "--priority", "9",
	)
	if code != ui.ExitUsageError || !strings.Contains(stderr, "invalid priority") {
		t.Errorf("expected usage error for invalid priority, code=%d stderr=%s", code, stderr)
	}
}

func TestOntologyTermsRelationshipsMetricsAndCertify(t *testing.T) {
	metricTestFail := false
	duckErr := "Binder Error: Referenced column missing_col not found"

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		// Terms
		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/main/ontology/terms":
			json.NewEncoder(w).Encode([]client.SemanticTermResponse{{ID: "t1", Slug: "cogs", Name: "COGS", CertificationStatus: "certified"}})
		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/main/ontology/terms":
			var req client.SemanticTermCreate
			json.NewDecoder(r.Body).Decode(&req)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(client.SemanticTermResponse{ID: "t2", Slug: "net_sales", Name: req.Name})
		case r.Method == http.MethodPut && r.URL.Path == "/api/catalogs/main/ontology/terms/t2":
			json.NewEncoder(w).Encode(client.SemanticTermResponse{ID: "t2", Slug: "net_sales", Name: "Net Sales v2"})
		case r.Method == http.MethodDelete && r.URL.Path == "/api/catalogs/main/ontology/terms/t2":
			w.WriteHeader(http.StatusNoContent)

		// Relationships
		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/main/ontology/relationships":
			json.NewEncoder(w).Encode([]client.SemanticRelationshipResponse{{ID: "r1", LeftTable: "silver.a", RightTable: "silver.b", Cardinality: "1:N", JoinKeys: []client.JoinKeySpec{{LeftColumn: "id", RightColumn: "a_id"}}}})
		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/main/ontology/relationships":
			var req client.SemanticRelationshipCreate
			json.NewDecoder(r.Body).Decode(&req)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(client.SemanticRelationshipResponse{ID: "r2", LeftTable: req.LeftTable, RightTable: req.RightTable, Cardinality: req.Cardinality, JoinKeys: req.JoinKeys})
		case r.Method == http.MethodPut && r.URL.Path == "/api/catalogs/main/ontology/relationships/r2":
			json.NewEncoder(w).Encode(client.SemanticRelationshipResponse{ID: "r2", LeftTable: "silver.a", RightTable: "silver.b", Cardinality: "1:1"})
		case r.Method == http.MethodDelete && r.URL.Path == "/api/catalogs/main/ontology/relationships/r2":
			w.WriteHeader(http.StatusNoContent)

		// Metrics
		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/main/ontology/metrics":
			json.NewEncoder(w).Encode([]client.SemanticMetricResponse{{ID: "m1", Slug: "prime_cost", Name: "Prime Cost", SQLExpression: "SUM(labor+cogs)"}})
		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/main/ontology/metrics":
			var req client.SemanticMetricCreate
			json.NewDecoder(r.Body).Decode(&req)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(client.SemanticMetricResponse{ID: "m2", Slug: "food_cost", Name: req.Name, SQLExpression: req.SQLExpression})
		case r.Method == http.MethodPut && r.URL.Path == "/api/catalogs/main/ontology/metrics/m2":
			json.NewEncoder(w).Encode(client.SemanticMetricResponse{ID: "m2", Slug: "food_cost", Name: "Food Cost %", SQLExpression: "SUM(food)/SUM(sales)"})
		case r.Method == http.MethodDelete && r.URL.Path == "/api/catalogs/main/ontology/metrics/m2":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/main/ontology/metrics/m2/test":
			if metricTestFail {
				json.NewEncoder(w).Encode(client.MetricTestResponse{
					OK:          false,
					SQL:         "SELECT SUM(missing_col) FROM silver.sales",
					ExecutionMs: 3.1,
					Error:       &duckErr,
				})
				return
			}
			json.NewEncoder(w).Encode(client.MetricTestResponse{
				OK:          true,
				SQL:         "SELECT SUM(food) AS food_cost FROM silver.sales LIMIT 10",
				Columns:     []string{"food_cost"},
				Rows:        [][]interface{}{{420.5}},
				RowCount:    1,
				ExecutionMs: 9.4,
			})

		// Certify / Uncertify
		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/main/ontology/metric/m2/certify":
			json.NewEncoder(w).Encode(map[string]interface{}{"id": "m2", "certification_status": "certified"})
		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/main/ontology/metric/m2/uncertify":
			json.NewEncoder(w).Encode(map[string]interface{}{"id": "m2", "certification_status": "draft"})

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	// Terms CRUD
	if stdout, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "terms", "list", "main"); code != ui.ExitOK || !strings.Contains(stdout, "COGS") {
		t.Fatalf("terms list failed: code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	if _, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "terms", "create", "main", "--name", "Net Sales", "--synonym", "revenue", "--map", "silver.sales.net_sales"); code != ui.ExitOK {
		t.Fatalf("terms create failed: code=%d stderr=%s", code, stderr)
	}
	if _, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "terms", "update", "main", "t2", "--name", "Net Sales v2"); code != ui.ExitOK {
		t.Fatalf("terms update failed: code=%d stderr=%s", code, stderr)
	}
	if _, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "terms", "delete", "main", "t2", "-y"); code != ui.ExitOK {
		t.Fatalf("terms delete failed: code=%d stderr=%s", code, stderr)
	}

	// Relationships CRUD + validation
	if stdout, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "relationships", "list", "main"); code != ui.ExitOK || !strings.Contains(stdout, "silver.a") {
		t.Fatalf("relationships list failed: code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	if _, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "relationships", "create", "main", "--left", "silver.a", "--right", "silver.b", "--on", "id=a_id", "--on", "store_id", "--cardinality", "1:N", "--verified"); code != ui.ExitOK {
		t.Fatalf("relationships create failed: code=%d stderr=%s", code, stderr)
	}
	if _, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "relationships", "create", "main", "--left", "silver.a", "--right", "silver.b", "--on", "bad=", "--cardinality", "1:N"); code != ui.ExitUsageError || !strings.Contains(stderr, "invalid --on") {
		t.Errorf("expected invalid --on usage error, code=%d stderr=%s", code, stderr)
	}
	if _, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "relationships", "create", "main", "--left", "silver.a", "--right", "silver.b", "--on", "id", "--cardinality", "2:5"); code != ui.ExitUsageError || !strings.Contains(stderr, "invalid cardinality") {
		t.Errorf("expected invalid cardinality usage error, code=%d stderr=%s", code, stderr)
	}
	if _, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "relationships", "update", "main", "r2", "--cardinality", "1:1"); code != ui.ExitOK {
		t.Fatalf("relationships update failed: code=%d stderr=%s", code, stderr)
	}
	if _, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "relationships", "delete", "main", "r2", "-y"); code != ui.ExitOK {
		t.Fatalf("relationships delete failed: code=%d stderr=%s", code, stderr)
	}

	// Metrics CRUD + test (ok & fail)
	if stdout, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "metrics", "list", "main"); code != ui.ExitOK || !strings.Contains(stdout, "prime_cost") {
		t.Fatalf("metrics list failed: code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	if _, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "metrics", "create", "main", "--name", "Food Cost", "--sql", "SUM(food)", "--base-table", "silver.sales", "--unit", "USD", "--required-filter", "status IN ('paid', 'settled')"); code != ui.ExitOK {
		t.Fatalf("metrics create failed: code=%d stderr=%s", code, stderr)
	}
	if _, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "metrics", "update", "main", "m2", "--name", "Food Cost %"); code != ui.ExitOK {
		t.Fatalf("metrics update failed: code=%d stderr=%s", code, stderr)
	}
	if stdout, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "metrics", "test", "main", "m2"); code != ui.ExitOK || !strings.Contains(stdout, "420.5") || !strings.Contains(stdout, "9.4 ms") {
		t.Fatalf("metrics test ok failed: code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	metricTestFail = true
	if _, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "metrics", "test", "main", "m2"); code == ui.ExitOK || !strings.Contains(stderr, "Binder Error") {
		t.Errorf("expected non-zero exit & DuckDB error on failed metric test, code=%d stderr=%s", code, stderr)
	}
	if _, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "metrics", "delete", "main", "m2", "-y"); code != ui.ExitOK {
		t.Fatalf("metrics delete failed: code=%d stderr=%s", code, stderr)
	}

	// Certify & uncertify + invalid kind validation
	if stdout, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "certify", "main", "metric", "m2"); code != ui.ExitOK || !strings.Contains(stdout, "certified") {
		t.Fatalf("certify failed: code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	if stdout, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "uncertify", "main", "metric", "m2"); code != ui.ExitOK || !strings.Contains(stdout, "draft") {
		t.Fatalf("uncertify failed: code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	if _, stderr, code := executeOntologyCommand(t, ts.URL, true, nil, "catalog", "ontology", "certify", "main", "widget", "m2"); code != ui.ExitUsageError || !strings.Contains(stderr, "invalid ontology kind") {
		t.Errorf("expected usage error for invalid kind, code=%d stderr=%s", code, stderr)
	}
}
