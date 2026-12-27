package client

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Lake-of-Tears/angler/internal/config"
)

func newOntologyTestClient(endpoint string) *Client {
	return NewClient(config.Context{
		Endpoint:  endpoint,
		Token:     "test-token",
		Workspace: "test-ws",
	})
}

func TestOntologyClient_GetExportImportSearchJoinPaths(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("missing bearer token header")
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/tmd_291_dev/ontology":
			switch r.URL.Query().Get("format") {
			case "json":
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(CatalogOntologyPayload{
					CatalogID:   "cat-1",
					CatalogSlug: "tmd_291_dev",
					CatalogName: "TMD 291 Dev",
					AccessLevel: "owner",
					Settings:    OntologySettingsResponse{CatalogID: "cat-1", ProfilingEnabled: true},
					Tables: []TableSemanticsResponse{
						{TableID: "tbl-1", SchemaSlug: "silver", TableSlug: "sales", TableName: "sales", CertificationStatus: "certified"},
					},
				})
			case "toon":
				w.Header().Set("Content-Type", "text/plain")
				w.Write([]byte("ontology:\n  catalog: tmd_291_dev\n"))
			case "ossie", "yaml":
				w.Header().Set("Content-Type", "application/x-yaml")
				w.Write([]byte("version: ossie/v1\ncatalog: tmd_291_dev\n"))
			default:
				w.WriteHeader(http.StatusBadRequest)
			}

		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/tmd_291_dev/ontology/export":
			if r.URL.Query().Get("format") != "ossie" {
				t.Errorf("expected format=ossie, got %q", r.URL.Query().Get("format"))
			}
			w.Header().Set("Content-Type", "application/x-yaml")
			w.Header().Set("Content-Disposition", `attachment; filename="tmd_291_dev_ossie.yaml"`)
			w.Write([]byte("version: ossie/v1\n"))

		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/tmd_291_dev/ontology/import":
			if r.URL.Query().Get("format") != "ossie" ||
				r.URL.Query().Get("replace") != "true" ||
				r.URL.Query().Get("force_overwrite_certified") != "false" {
				t.Errorf("unexpected import query params: %s", r.URL.RawQuery)
			}
			var body OntologyImportRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("failed to decode import body: %v", err)
			}
			if body.Content != "version: ossie/v1\n" {
				t.Errorf("unexpected import content: %#v", body.Content)
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(OntologyImportSummary{
				OK:                    true,
				Catalog:               "tmd_291_dev",
				ManagedBy:             "ui",
				Replace:               true,
				TablesUpserted:        3,
				ColumnsUpserted:       15,
				TermsUpserted:         2,
				RelationshipsUpserted: 1,
				MetricsUpserted:       4,
				SkippedCertified:      []string{"metric:true_labor"},
				Warnings:              []string{"table silver.old not found"},
			})

		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/tmd_291_dev/ontology/search":
			if r.URL.Query().Get("q") != "true labor" {
				t.Errorf("expected q='true labor', got %q", r.URL.Query().Get("q"))
			}
			if r.URL.Query().Get("kinds") != "term,metric" {
				t.Errorf("expected kinds='term,metric', got %q", r.URL.Query().Get("kinds"))
			}
			if r.URL.Query().Get("top_k") != "5" {
				t.Errorf("expected top_k=5, got %q", r.URL.Query().Get("top_k"))
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode([]OntologySearchResult{
				{
					Kind:                "metric",
					ID:                  "m-1",
					Name:                "True Labor Cost",
					Slug:                "true_labor_cost",
					Description:         "Hourly labor plus salaried GM",
					Score:               0.97,
					CertificationStatus: "certified",
				},
			})

		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/tmd_291_dev/ontology/join-paths":
			if r.URL.Query().Get("tables") != "silver.sales,silver.labor" {
				t.Errorf("unexpected tables param: %q", r.URL.Query().Get("tables"))
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(OntologyJoinPathResponse{
				OK:        true,
				Connected: true,
				Tables:    []string{"silver.sales", "silver.labor"},
				Hops: []OntologyJoinHop{
					{
						RelationshipID:      "rel-1",
						FromTable:           "silver.sales",
						ToTable:             "silver.labor",
						On:                  "silver.sales.business_date = silver.labor.business_date",
						Cardinality:         "1:N",
						VerifiedByData:      true,
						CertificationStatus: "certified",
					},
				},
				JoinClauses: []string{"JOIN silver.labor ON silver.sales.business_date = silver.labor.business_date"},
			})

		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	c := newOntologyTestClient(ts.URL)

	// 1a. Get JSON
	payload, err := c.GetCatalogOntology("tmd_291_dev")
	if err != nil {
		t.Fatalf("GetCatalogOntology failed: %v", err)
	}
	if payload.CatalogSlug != "tmd_291_dev" || len(payload.Tables) != 1 {
		t.Errorf("unexpected ontology payload: %+v", payload)
	}

	// 1b. Get Raw (toon & yaml)
	toonOut, err := c.GetCatalogOntologyRaw("tmd_291_dev", "toon")
	if err != nil || !strings.Contains(toonOut, "tmd_291_dev") {
		t.Fatalf("GetCatalogOntologyRaw(toon) failed: %v, out=%q", err, toonOut)
	}
	yamlOut, err := c.GetCatalogOntologyRaw("tmd_291_dev", "yaml")
	if err != nil || !strings.Contains(yamlOut, "ossie/v1") {
		t.Fatalf("GetCatalogOntologyRaw(yaml) failed: %v, out=%q", err, yamlOut)
	}

	// 2. Export
	exported, err := c.ExportCatalogOntology("tmd_291_dev", "ossie")
	if err != nil || !strings.Contains(exported, "ossie/v1") {
		t.Fatalf("ExportCatalogOntology failed: %v", err)
	}

	// 3. Import
	summary, err := c.ImportCatalogOntology("tmd_291_dev", "version: ossie/v1\n", OntologyImportOptions{
		Format:  "ossie",
		Replace: true,
	})
	if err != nil {
		t.Fatalf("ImportCatalogOntology failed: %v", err)
	}
	if !summary.OK || summary.TablesUpserted != 3 || len(summary.SkippedCertified) != 1 {
		t.Errorf("unexpected import summary: %+v", summary)
	}

	// 4. Search
	results, err := c.SearchCatalogOntology("tmd_291_dev", "true labor", []string{"term", "metric"}, 5)
	if err != nil || len(results) != 1 || results[0].Slug != "true_labor_cost" {
		t.Fatalf("SearchCatalogOntology failed: err=%v, results=%+v", err, results)
	}

	// 5. Join Paths
	jp, err := c.GetOntologyJoinPaths("tmd_291_dev", []string{"silver.sales", "silver.labor"})
	if err != nil || !jp.Connected || len(jp.Hops) != 1 {
		t.Fatalf("GetOntologyJoinPaths failed: err=%v, jp=%+v", err, jp)
	}
}

func TestOntologyClient_SettingsAndTableSemantics(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/main/ontology/settings":
			json.NewEncoder(w).Encode(OntologySettingsResponse{
				CatalogID:          "cat-1",
				ProfilingEnabled:   true,
				AutoCompileEnabled: false,
				PIIColumnPatterns:  []string{"ssn", "email"},
			})

		case r.Method == http.MethodPut && r.URL.Path == "/api/catalogs/main/ontology/settings":
			var raw map[string]interface{}
			json.NewDecoder(r.Body).Decode(&raw)
			if _, ok := raw["auto_compile_enabled"]; !ok {
				t.Errorf("expected auto_compile_enabled in update body")
			}
			if _, ok := raw["profiling_enabled"]; ok {
				t.Errorf("did not expect profiling_enabled in partial update body")
			}
			json.NewEncoder(w).Encode(OntologySettingsResponse{
				CatalogID:          "cat-1",
				ProfilingEnabled:   true,
				AutoCompileEnabled: true,
				PIIColumnPatterns:  []string{"ssn", "phone"},
			})

		case r.Method == http.MethodPut && r.URL.Path == "/api/catalogs/main/ontology/tables/silver/fact_sales":
			var body TableSemanticsUpsert
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode table semantics: %v", err)
			}
			if body.Description == nil || *body.Description != "Daily POS sales" || body.Priority == nil || *body.Priority != 1 {
				t.Errorf("unexpected table semantics upsert body: %+v", body)
			}
			desc := "Daily POS sales"
			json.NewEncoder(w).Encode(TableSemanticsResponse{
				TableID:             "tbl-1",
				SchemaSlug:          "silver",
				TableSlug:           "fact_sales",
				TableName:           "fact_sales",
				Description:         &desc,
				Priority:            1,
				CertificationStatus: "certified",
			})

		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	c := newOntologyTestClient(ts.URL)

	// 6. Get settings
	s, err := c.GetOntologySettings("main")
	if err != nil || !s.ProfilingEnabled || s.AutoCompileEnabled {
		t.Fatalf("GetOntologySettings failed: %v, %+v", err, s)
	}

	// 7. Update settings
	autoCompile := true
	patterns := []string{"ssn", "phone"}
	s2, err := c.UpdateOntologySettings("main", OntologySettingsUpdate{
		AutoCompileEnabled: &autoCompile,
		PIIColumnPatterns:  &patterns,
	})
	if err != nil || !s2.AutoCompileEnabled || len(s2.PIIColumnPatterns) != 2 {
		t.Fatalf("UpdateOntologySettings failed: %v, %+v", err, s2)
	}

	// 8. Upsert table semantics
	desc := "Daily POS sales"
	prio := 1
	cert := true
	tbl, err := c.UpsertTableSemantics("main", "silver", "fact_sales", TableSemanticsUpsert{
		Description: &desc,
		Priority:    &prio,
		Certify:     &cert,
	})
	if err != nil || tbl.CertificationStatus != "certified" || tbl.Priority != 1 {
		t.Fatalf("UpsertTableSemantics failed: %v, %+v", err, tbl)
	}
}

func TestOntologyClient_TermsRelationshipsMetricsCRUDAndTest(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		// Terms (9-12)
		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/main/ontology/terms":
			json.NewEncoder(w).Encode([]SemanticTermResponse{{ID: "t-1", Name: "Net Sales", Slug: "net_sales"}})
		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/main/ontology/terms":
			var req SemanticTermCreate
			json.NewDecoder(r.Body).Decode(&req)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(SemanticTermResponse{ID: "t-2", Name: req.Name, Slug: "cogs", Synonyms: req.Synonyms})
		case r.Method == http.MethodPut && r.URL.Path == "/api/catalogs/main/ontology/terms/t-2":
			json.NewEncoder(w).Encode(SemanticTermResponse{ID: "t-2", Name: "COGS Updated", Slug: "cogs"})
		case r.Method == http.MethodDelete && r.URL.Path == "/api/catalogs/main/ontology/terms/t-2":
			w.WriteHeader(http.StatusNoContent)

		// Relationships (13-16)
		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/main/ontology/relationships":
			json.NewEncoder(w).Encode([]SemanticRelationshipResponse{{ID: "r-1", LeftTable: "silver.a", RightTable: "silver.b", Cardinality: "1:N"}})
		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/main/ontology/relationships":
			var req SemanticRelationshipCreate
			json.NewDecoder(r.Body).Decode(&req)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(SemanticRelationshipResponse{
				ID:          "r-2",
				LeftTable:   req.LeftTable,
				RightTable:  req.RightTable,
				JoinKeys:    req.JoinKeys,
				Cardinality: req.Cardinality,
			})
		case r.Method == http.MethodPut && r.URL.Path == "/api/catalogs/main/ontology/relationships/r-2":
			json.NewEncoder(w).Encode(SemanticRelationshipResponse{ID: "r-2", Cardinality: "N:1"})
		case r.Method == http.MethodDelete && r.URL.Path == "/api/catalogs/main/ontology/relationships/r-2":
			w.WriteHeader(http.StatusNoContent)

		// Metrics (17-21)
		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/main/ontology/metrics":
			json.NewEncoder(w).Encode([]SemanticMetricResponse{{ID: "m-1", Name: "Gross Margin", Slug: "gross_margin", SQLExpression: "SUM(rev - cost)"}})
		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/main/ontology/metrics":
			var req SemanticMetricCreate
			json.NewDecoder(r.Body).Decode(&req)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(SemanticMetricResponse{ID: "m-2", Name: req.Name, Slug: "prime_cost", SQLExpression: req.SQLExpression})
		case r.Method == http.MethodPut && r.URL.Path == "/api/catalogs/main/ontology/metrics/m-2":
			json.NewEncoder(w).Encode(SemanticMetricResponse{ID: "m-2", Name: "Prime Cost %", Slug: "prime_cost", SQLExpression: "SUM(labor + cogs)"})
		case r.Method == http.MethodDelete && r.URL.Path == "/api/catalogs/main/ontology/metrics/m-2":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/main/ontology/metrics/m-2/test":
			json.NewEncoder(w).Encode(MetricTestResponse{
				OK:          true,
				SQL:         "SELECT SUM(labor + cogs) AS prime_cost FROM silver.daily LIMIT 10",
				Columns:     []string{"prime_cost"},
				Rows:        [][]interface{}{{1234.56}},
				RowCount:    1,
				ExecutionMs: 14.2,
			})

		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	c := newOntologyTestClient(ts.URL)

	// Terms 9-12
	terms, err := c.ListOntologyTerms("main")
	if err != nil || len(terms) != 1 {
		t.Fatalf("ListOntologyTerms: %v", err)
	}
	term, err := c.CreateOntologyTerm("main", SemanticTermCreate{Name: "COGS", Synonyms: []string{"food cost"}})
	if err != nil || term.ID != "t-2" {
		t.Fatalf("CreateOntologyTerm: %v", err)
	}
	newName := "COGS Updated"
	termUpd, err := c.UpdateOntologyTerm("main", "t-2", SemanticTermUpdate{Name: &newName})
	if err != nil || termUpd.Name != "COGS Updated" {
		t.Fatalf("UpdateOntologyTerm: %v", err)
	}
	if err := c.DeleteOntologyTerm("main", "t-2"); err != nil {
		t.Fatalf("DeleteOntologyTerm: %v", err)
	}

	// Relationships 13-16
	rels, err := c.ListOntologyRelationships("main")
	if err != nil || len(rels) != 1 {
		t.Fatalf("ListOntologyRelationships: %v", err)
	}
	rel, err := c.CreateOntologyRelationship("main", SemanticRelationshipCreate{
		LeftTable:   "silver.a",
		RightTable:  "silver.b",
		JoinKeys:    []JoinKeySpec{{LeftColumn: "id", RightColumn: "a_id"}},
		Cardinality: "1:N",
		IsDefault:   true,
	})
	if err != nil || rel.ID != "r-2" {
		t.Fatalf("CreateOntologyRelationship: %v", err)
	}
	card := "N:1"
	relUpd, err := c.UpdateOntologyRelationship("main", "r-2", SemanticRelationshipUpdate{Cardinality: &card})
	if err != nil || relUpd.Cardinality != "N:1" {
		t.Fatalf("UpdateOntologyRelationship: %v", err)
	}
	if err := c.DeleteOntologyRelationship("main", "r-2"); err != nil {
		t.Fatalf("DeleteOntologyRelationship: %v", err)
	}

	// Metrics 17-21
	metrics, err := c.ListOntologyMetrics("main")
	if err != nil || len(metrics) != 1 {
		t.Fatalf("ListOntologyMetrics: %v", err)
	}
	metric, err := c.CreateOntologyMetric("main", SemanticMetricCreate{Name: "Prime Cost", SQLExpression: "SUM(labor + cogs)"})
	if err != nil || metric.ID != "m-2" {
		t.Fatalf("CreateOntologyMetric: %v", err)
	}
	mName := "Prime Cost %"
	metricUpd, err := c.UpdateOntologyMetric("main", "m-2", SemanticMetricUpdate{Name: &mName})
	if err != nil || metricUpd.Name != "Prime Cost %" {
		t.Fatalf("UpdateOntologyMetric: %v", err)
	}
	testRes, err := c.TestOntologyMetric("main", "m-2")
	if err != nil || !testRes.OK || testRes.RowCount != 1 {
		t.Fatalf("TestOntologyMetric: %v, %+v", err, testRes)
	}
	if err := c.DeleteOntologyMetric("main", "m-2"); err != nil {
		t.Fatalf("DeleteOntologyMetric: %v", err)
	}
}

func TestOntologyClient_CertifyProfileCompileJobs(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		// 22. Certify
		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/main/ontology/metric/m-1/certify":
			json.NewEncoder(w).Encode(map[string]interface{}{"id": "m-1", "certification_status": "certified"})

		// 23. Uncertify
		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/main/ontology/metric/m-1/uncertify":
			json.NewEncoder(w).Encode(map[string]interface{}{"id": "m-1", "certification_status": "draft"})

		// 24. Profile
		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/main/ontology/profile":
			var req OntologyProfileRequest
			json.NewDecoder(r.Body).Decode(&req)
			json.NewEncoder(w).Encode(OntologyProfileResponse{
				OK:              true,
				Catalog:         "main",
				DryRun:          req.DryRun,
				TablesTotal:     len(req.TableIDs),
				TablesProfiled:  len(req.TableIDs),
				ColumnsProfiled: 12,
			})

		// 25. Compile
		case r.Method == http.MethodPost && r.URL.Path == "/api/catalogs/main/ontology/compile":
			var req OntologyCompileRequest
			json.NewDecoder(r.Body).Decode(&req)
			if req.IncludeRelationships == nil || *req.IncludeRelationships != false {
				t.Errorf("expected include_relationships=false, got %+v", req.IncludeRelationships)
			}
			json.NewEncoder(w).Encode(OntologyCompileJob{
				JobID:       "job-123",
				CatalogSlug: "main",
				Status:      "queued",
				TablesTotal: 4,
			})

		// 26. Get Compile Job
		case r.Method == http.MethodGet && r.URL.Path == "/api/catalogs/main/ontology/jobs/job-123":
			json.NewEncoder(w).Encode(OntologyCompileJob{
				JobID:          "job-123",
				CatalogSlug:    "main",
				Status:         "completed",
				TablesTotal:    4,
				TablesDone:     4,
				TermsDrafted:   5,
				MetricsDrafted: 2,
			})

		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	c := newOntologyTestClient(ts.URL)

	// 22. Certify
	certRes, err := c.CertifyOntologyItem("main", "metric", "m-1")
	if err != nil || certRes["certification_status"] != "certified" {
		t.Fatalf("CertifyOntologyItem failed: %v, %+v", err, certRes)
	}

	// 23. Uncertify
	uncertRes, err := c.UncertifyOntologyItem("main", "metric", "m-1")
	if err != nil || uncertRes["certification_status"] != "draft" {
		t.Fatalf("UncertifyOntologyItem failed: %v, %+v", err, uncertRes)
	}

	// 24. Profile
	prof, err := c.ProfileCatalogOntology("main", OntologyProfileRequest{TableIDs: []string{"t1", "t2"}, DryRun: true})
	if err != nil || !prof.OK || prof.TablesProfiled != 2 || !prof.DryRun {
		t.Fatalf("ProfileCatalogOntology failed: %v, %+v", err, prof)
	}

	// 25. Compile
	incRel := false
	job, err := c.CompileCatalogOntology("main", OntologyCompileRequest{IncludeRelationships: &incRel, Sync: false})
	if err != nil || job.JobID != "job-123" || job.Status != "queued" {
		t.Fatalf("CompileCatalogOntology failed: %v, %+v", err, job)
	}

	// 26. Get Compile Job
	jobStatus, err := c.GetOntologyCompileJob("main", "job-123")
	if err != nil || jobStatus.Status != "completed" || jobStatus.TermsDrafted != 5 {
		t.Fatalf("GetOntologyCompileJob failed: %v, %+v", err, jobStatus)
	}
}

func TestOntologyClient_URLEscapingAndErrors(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.RawPath, "cat%20one") || r.URL.Path == "/api/catalogs/cat one/ontology/settings":
			json.NewEncoder(w).Encode(OntologySettingsResponse{CatalogID: "c1", ProfilingEnabled: true})
		case r.URL.Path == "/api/catalogs/bad-req/ontology/import":
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, `{"detail":"Invalid Ossie YAML payload"}`)
		case r.URL.Path == "/api/catalogs/forbidden/ontology/settings":
			w.WriteHeader(http.StatusForbidden)
			io.WriteString(w, `{"detail":"Requires 'owner' access to catalog 'forbidden' (current: 'read')"}`)
		case r.URL.Path == "/api/catalogs/missing/ontology":
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, `{"detail":"Catalog 'missing' not found"}`)
		case r.URL.Path == "/api/catalogs/old-server/ontology":
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, `{"detail":"Not Found"}`)
		case r.URL.Path == "/api/catalogs/no-llm/ontology/compile":
			w.WriteHeader(http.StatusServiceUnavailable)
			io.WriteString(w, `{"detail":"No LLM provider configured in workspace"}`)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer ts.Close()

	c := newOntologyTestClient(ts.URL)

	// Path escaping
	if _, err := c.GetOntologySettings("cat one"); err != nil {
		t.Fatalf("expected URL-escaped catalog slug to succeed, got %v", err)
	}

	// 400 Bad Request
	_, err := c.ImportCatalogOntology("bad-req", "bad", OntologyImportOptions{Format: "ossie"})
	if err == nil || !strings.Contains(err.Error(), "HTTP 400") || !strings.Contains(err.Error(), "Invalid Ossie YAML") {
		t.Errorf("expected 400 error with detail, got %v", err)
	}

	// 403 Forbidden (verbatim detail)
	_, err = c.GetOntologySettings("forbidden")
	if err == nil || !strings.Contains(err.Error(), "HTTP 403") || !strings.Contains(err.Error(), "Requires 'owner' access") {
		t.Errorf("expected 403 error with verbatim detail, got %v", err)
	}

	// 404 Catalog not found
	_, err = c.GetCatalogOntology("missing")
	if err == nil || !strings.Contains(err.Error(), "Catalog 'missing' not found") {
		t.Errorf("expected catalog-not-found error, got %v", err)
	}

	// 404 Older LOT server without ontology API
	_, err = c.GetCatalogOntology("old-server")
	if err == nil || !strings.Contains(err.Error(), "Ontology API not available") || !strings.Contains(err.Error(), "v1.0.0-build.852") {
		t.Errorf("expected older-server guidance error, got %v", err)
	}

	// 503 LLM provider not configured
	_, err = c.CompileCatalogOntology("no-llm", OntologyCompileRequest{})
	var apiErr *OntologyAPIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusServiceUnavailable || !strings.Contains(err.Error(), "No LLM provider configured") {
		t.Errorf("expected typed 503 OntologyAPIError, got %v", err)
	}
}
