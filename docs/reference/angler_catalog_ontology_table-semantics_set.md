## angler catalog ontology table-semantics set

Set semantic metadata for a table via flags or a JSON/YAML payload file

```
angler catalog ontology table-semantics set <catalog> <schema> <table> [flags]
```

### Options

```
      --business-rule stringArray   Business rule note for the table (repeatable)
      --certify                     Certify the table semantics (requires owner access)
      --deprecated                  Mark table as deprecated
      --description string          Table business description
  -f, --file string                 JSON or YAML file containing full TableSemanticsUpsert payload (use - for stdin)
      --grain string                Table row grain (e.g., 'one row per order')
  -h, --help                        help for set
      --primary-key strings         Primary key column name(s) (repeatable)
      --priority int                Table priority ranking (1=highest, 2=default, 3=low) (default 2)
      --use-instead string          Recommended replacement table when deprecated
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

* [angler catalog ontology table-semantics](angler_catalog_ontology_table-semantics.md)	 - Manage semantic metadata for catalog tables

