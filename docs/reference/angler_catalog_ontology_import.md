## angler catalog ontology import

Import an Ossie YAML or JSON ontology into a catalog (use -f - for stdin)

```
angler catalog ontology import <catalog> [flags]
```

### Options

```
  -f, --file string                 Path to ontology file to import (use - for stdin)
      --force-overwrite-certified   Allow overwriting UI-certified items
      --format string               Input format: ossie, yaml, json (auto-detected from file extension by default)
  -h, --help                        help for import
      --replace                     Replace existing ontology items not present in import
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

