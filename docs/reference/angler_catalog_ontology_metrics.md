## angler catalog ontology metrics

List, create, update, delete, and test semantic metrics

### Options

```
  -h, --help   help for metrics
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

* [angler catalog ontology](angler_catalog_ontology.md)	 - Inspect, export, import, profile, compile, search, edit, and certify catalog ontologies (alias: ont)
* [angler catalog ontology metrics create](angler_catalog_ontology_metrics_create.md)	 - Create a semantic metric
* [angler catalog ontology metrics delete](angler_catalog_ontology_metrics_delete.md)	 - Delete a semantic metric
* [angler catalog ontology metrics list](angler_catalog_ontology_metrics_list.md)	 - List semantic metrics in a catalog
* [angler catalog ontology metrics test](angler_catalog_ontology_metrics_test.md)	 - Dry-run a semantic metric's SQL expression via DuckDB
* [angler catalog ontology metrics update](angler_catalog_ontology_metrics_update.md)	 - Update an existing semantic metric

