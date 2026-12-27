## angler catalog

Unity Catalog-style metadata discovery and management (alias: net)

### Synopsis

Inspect datasets, catalogs, database schemas, tables, soft-delete trash, TOON projections,
cross-workspace sharing, and data anomalies in Lake of Tears.
Modeled after Databricks Unity Catalog (catalogs, schemas, tables).

Aliases:
  angler catalog  - Unity Catalog standard command suite
  angler net      - Nautical Lake of Tears dataset inspect alias

Examples:
  angler catalog list
  angler catalog get main
  angler catalog update main --description "Production Lakehouse"
  angler catalog schemas list main
  angler catalog tables list main default
  angler catalog tables get main default users
  angler catalog tables migrate main default users --dry-run
  angler catalog tables rollback main default users -y
  angler catalog migrate main --to-iceberg -y
  angler catalog rollback main -y
  angler catalog toon main default users
  angler catalog trash list
  angler catalog undrop <asset_id>
  angler catalog directory
  angler catalog access list main
  angler catalog manifest
  angler catalog anomalies detect --table users
  angler catalog ontology get main
  angler catalog ontology export main --format ossie --out ontology.yaml
  angler catalog ontology profile main --batch-size 5
  angler catalog ontology compile main --watch
  angler catalog ontology search main "net sales"

```
angler catalog [flags]
```

### Options

```
  -h, --help   help for catalog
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

* [angler](angler.md)	 - The official CLI for Lake of Tears data lakehouse
* [angler catalog access](angler_catalog_access.md)	 - Manage user-scoped and cross-workspace catalog access requests and shares
* [angler catalog anomalies](angler_catalog_anomalies.md)	 - Data and table anomaly detection suite
* [angler catalog create](angler_catalog_create.md)	 - Register a new catalog in the workspace
* [angler catalog delete](angler_catalog_delete.md)	 - Delete or purge a catalog
* [angler catalog directory](angler_catalog_directory.md)	 - List all discoverable catalogs across the organization with caller access status
* [angler catalog get](angler_catalog_get.md)	 - Inspect catalog metadata, schemas, and workspace ownership
* [angler catalog ls](angler_catalog_ls.md)	 - List all registered catalogs in the active workspace
* [angler catalog manifest](angler_catalog_manifest.md)	 - Export catalog manifest projection JSON
* [angler catalog migrate](angler_catalog_migrate.md)	 - Batch migrate an entire catalog's tables between Parquet and Iceberg
* [angler catalog ontology](angler_catalog_ontology.md)	 - Inspect, export, import, profile, compile, search, edit, and certify catalog ontologies (alias: ont)
* [angler catalog rollback](angler_catalog_rollback.md)	 - Batch roll back an entire catalog's Iceberg tables to Parquet
* [angler catalog schemas](angler_catalog_schemas.md)	 - Manage and inspect catalog database schemas
* [angler catalog tables](angler_catalog_tables.md)	 - Manage and inspect catalog tables
* [angler catalog toon](angler_catalog_toon.md)	 - Export token-efficient TOON (Token-Oriented Object Notation) schema or table projection
* [angler catalog trash](angler_catalog_trash.md)	 - Manage soft-deleted catalogs, schemas, and tables in the workspace trash
* [angler catalog undrop](angler_catalog_undrop.md)	 - Restore a soft-deleted catalog, schema, or table from trash (alias for 'trash restore')
* [angler catalog update](angler_catalog_update.md)	 - Update catalog description or name

