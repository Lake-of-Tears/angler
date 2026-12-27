## angler catalog ontology relationships create

Create a semantic join relationship between two tables

```
angler catalog ontology relationships create <catalog> [flags]
```

### Options

```
      --cardinality string   Join cardinality: 1:1, 1:N, N:1, M:N (default "N:1")
      --default              Mark as default join path between these tables (default true)
      --description string   Relationship description
  -h, --help                 help for create
      --left string          Left table (schema.table, required)
      --on strings           Join key specification: col or left_col=right_col (repeatable, required)
      --right string         Right table (schema.table, required)
      --verified             Mark relationship as verified by data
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

* [angler catalog ontology relationships](angler_catalog_ontology_relationships.md)	 - List, create, update, and delete semantic join relationships

