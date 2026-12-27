## angler catalog ontology compile

Run LLM ontology auto-compilation for a catalog (async by default; use --watch to poll)

```
angler catalog ontology compile <catalog> [flags]
```

### Options

```
  -h, --help                     help for compile
      --no-relationships         Skip LLM relationship inference during compile
      --poll-interval duration   Polling interval when --watch is enabled (default 2s)
      --sync                     Run compilation synchronously in the request
      --table-id strings         Specific table UUID(s) to compile (repeatable)
      --watch                    Poll compile job status until completed or failed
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

