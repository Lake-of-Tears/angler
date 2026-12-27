## angler catalog ontology metrics update

Update an existing semantic metric

```
angler catalog ontology metrics update <catalog> <metric-id> [flags]
```

### Options

```
      --base-table string             Updated base table (schema.table)
      --description string            Updated description
      --example-sql string            Updated example SQL
  -h, --help                          help for update
      --name string                   Updated metric name
      --required-filter stringArray   Updated required SQL WHERE predicate (repeatable)
      --sql string                    Updated metric SQL expression
      --tag strings                   Updated tags (repeatable)
      --unit string                   Updated unit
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

