## angler catalog ontology

Inspect, export, import, profile, compile, search, edit, and certify catalog ontologies (alias: ont)

### Synopsis

Manage Lake of Tears Native Semantic & Ontology Layer metadata for a catalog.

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
  angler catalog ontology certify tmd_291_dev metric <metric-id>

### Options

```
  -h, --help   help for ontology
```

### Options inherited from parent commands

```
      --config string         config file (default is $HOME/.angler/config.yaml)
  -c, --context string        context profile to use
      --endpoint string       Lake of Tears API endpoint
      --force                 bypass confirmation prompts
      --json                  output results in JSON format
      --non-interactive       disable interactive prompts
      --on-behalf-of string   impersonate target user email via trusted superadmin service token (X-On-Behalf-Of)
  -o, --output string         output format: table, json, yaml, toon
  -t, --token string          API authentication token
      --toon                  output results in TOON format
  -w, --workspace string      Lake of Tears workspace slug or name
      --workspace-id string   explicit Lake of Tears workspace ID
      --yaml                  output results in YAML format
  -y, --yes                   automatic yes to prompts; run non-interactively
```

### SEE ALSO

* [angler catalog](angler_catalog.md)	 - Unity Catalog-style metadata discovery and management (alias: net)
* [angler catalog ontology certify](angler_catalog_ontology_certify.md)	 - Certify an ontology item (kind: table, term, relationship, metric)
* [angler catalog ontology compile](angler_catalog_ontology_compile.md)	 - Run LLM ontology auto-compilation for a catalog (async by default; use --watch to poll)
* [angler catalog ontology export](angler_catalog_ontology_export.md)	 - Export a catalog's ontology in ossie, yaml, toon, or json format
* [angler catalog ontology get](angler_catalog_ontology_get.md)	 - Inspect a catalog's semantic ontology summary or raw format (json, toon, ossie, yaml)
* [angler catalog ontology import](angler_catalog_ontology_import.md)	 - Import an Ossie YAML or JSON ontology into a catalog (use -f - for stdin)
* [angler catalog ontology job](angler_catalog_ontology_job.md)	 - Inspect or watch an asynchronous ontology compile job
* [angler catalog ontology join-paths](angler_catalog_ontology_join-paths.md)	 - Find shortest verified join paths connecting two or more tables
* [angler catalog ontology metrics](angler_catalog_ontology_metrics.md)	 - List, create, update, delete, and test semantic metrics
* [angler catalog ontology profile](angler_catalog_ontology_profile.md)	 - Run deterministic column profiling on a catalog (batched by default to prevent gateway timeouts)
* [angler catalog ontology relationships](angler_catalog_ontology_relationships.md)	 - List, create, update, and delete semantic join relationships
* [angler catalog ontology search](angler_catalog_ontology_search.md)	 - Search terms, metrics, and tables in a catalog ontology
* [angler catalog ontology settings](angler_catalog_ontology_settings.md)	 - Get or update per-catalog ontology profiling and auto-compile settings
* [angler catalog ontology table-semantics](angler_catalog_ontology_table-semantics.md)	 - Manage semantic metadata for catalog tables
* [angler catalog ontology terms](angler_catalog_ontology_terms.md)	 - List, create, update, and delete semantic glossary terms
* [angler catalog ontology uncertify](angler_catalog_ontology_uncertify.md)	 - Revert an ontology item's certification back to draft (kind: table, term, relationship, metric)

