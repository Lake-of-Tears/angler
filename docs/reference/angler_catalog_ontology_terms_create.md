## angler catalog ontology terms create

Create a semantic glossary term

```
angler catalog ontology terms create <catalog> [flags]
```

### Options

```
      --description string    Term definition
  -h, --help                  help for create
      --map strings           Table or column mapping in schema.table[.col] format (repeatable)
      --name string           Term display name (required)
      --slug string           Optional URL-safe slug
      --source string         Term source: manual, bundle, auto, ossie (default "manual")
      --synonym stringArray   Synonym phrase (repeatable)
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

