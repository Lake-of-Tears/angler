## angler catalog ontology terms update

Update an existing semantic glossary term

```
angler catalog ontology terms update <catalog> <term-id> [flags]
```

### Options

```
      --description string    Updated term description
  -h, --help                  help for update
      --map strings           Updated mappings in schema.table[.col] format (repeatable)
      --name string           Updated term name
      --synonym stringArray   Updated synonym list (repeatable)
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

* [angler catalog ontology terms](angler_catalog_ontology_terms.md)	 - List, create, update, and delete semantic glossary terms

