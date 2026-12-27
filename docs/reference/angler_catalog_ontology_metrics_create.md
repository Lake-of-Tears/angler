## angler catalog ontology metrics create

Create a semantic metric

```
angler catalog ontology metrics create <catalog> [flags]
```

### Options

```
      --base-table string             Base table (schema.table)
      --description string            Metric business definition
      --example-sql string            Example SQL query using this metric
  -h, --help                          help for create
      --name string                   Metric display name (required)
      --required-filter stringArray   Required SQL WHERE predicate (repeatable)
      --slug string                   Optional metric slug
      --sql string                    Metric SQL expression (required)
      --tag strings                   Metric tag (repeatable)
      --unit string                   Measurement unit (e.g., USD, %, hours)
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

* [angler catalog ontology metrics](angler_catalog_ontology_metrics.md)	 - List, create, update, delete, and test semantic metrics

