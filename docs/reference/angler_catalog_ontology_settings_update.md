## angler catalog ontology settings update

Update ontology settings for a catalog (only specified flags are modified)

```
angler catalog ontology settings update <catalog> [flags]
```

### Options

```
      --auto-compile-enabled      Enable or disable automatic LLM ontology compilation
  -h, --help                      help for update
      --pii-pattern stringArray   Custom PII column regex pattern (repeatable)
      --profiling-enabled         Enable or disable automatic catalog profiling (default true)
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

* [angler catalog ontology settings](angler_catalog_ontology_settings.md)	 - Get or update per-catalog ontology profiling and auto-compile settings

