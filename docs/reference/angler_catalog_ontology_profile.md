## angler catalog ontology profile

Run deterministic column profiling on a catalog (batched by default to prevent gateway timeouts)

### Synopsis

Profiles tables in a catalog to populate distinct_values, null_rate, distinct_ratio, and PII redaction.

By default, profiling chunks tables into batches of --batch-size (default 5) and retries individual
tables if a batch fails (e.g., HTTP 504 gateway timeout) so large 80+ table catalogs complete reliably.
Pass --batch-size 0 to send a single unbatched POST /ontology/profile request.

```
angler catalog ontology profile <catalog> [flags]
```

### Options

```
      --batch-size int     Number of tables per profile request (0 = single unbatched request) (default 5)
      --dry-run            Profile without persisting results
  -h, --help               help for profile
      --only-unprofiled    Only profile tables that have not been profiled yet
      --schema strings     Filter profiling to specific schema slug(s) (repeatable)
      --table-id strings   Specific table UUID(s) to profile (repeatable)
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

