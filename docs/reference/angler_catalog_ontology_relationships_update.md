## angler catalog ontology relationships update

Update an existing semantic join relationship

```
angler catalog ontology relationships update <catalog> <rel-id> [flags]
```

### Options

```
      --cardinality string   Updated join cardinality: 1:1, 1:N, N:1, M:N
      --default              Whether relationship is the default join path (default true)
      --description string   Updated relationship description
  -h, --help                 help for update
      --on strings           Updated join keys: col or left_col=right_col (repeatable)
      --verified             Whether relationship is verified by data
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

