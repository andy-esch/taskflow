## tskflwctl thread list

List Threads with nominal and sound progress

```
tskflwctl thread list [flags]
```

### Examples

```
  tskflwctl thread list
  tskflwctl thread list -o table -c slug,status,done,total,frontier
  tskflwctl thread list --json -c id,slug,graph_health,projection_health
```

### Options

```
  -c, --columns strings        select columns for -o table/csv/json, comma-separated (-o table when no format is pinned); available: slug,status,done,total,drained,deprecated,frontier,graph_health,projection_health,inconsistent,description,id
      --cursor string          resume page.next_cursor with the same filters, sort, and limit; restart if results changed
  -h, --help[=true|false]      help for list
      --limit string           maximum returned rows (integer 1-1000; omitted means unbounded)
  -o, --output string          output format: human|json|name|table|csv
  -q, --quiet[=true|false]     concise command handles, one per line (alias for -o name)
      --search string          case-insensitive substring in list metadata, not full bodies (maximum 256 UTF-8 bytes)
      --sort string            sort by id|name|created|updated; prefix with - for descending (findings: id|name only)
      --status string          filter by Thread status
      --updated-since string   own updated date >= YYYY-MM-DD, falling back to creation; not a complete change feed
```

### Options inherited from parent commands

```
  -C, --chdir string            anchor to the planning repo at this path (conflicts with --space)
      --color string            colorize output: auto|always|never (default "auto")
      --dry-run[=true|false]    preview the mutation without writing (validation still runs)
      --json[=true|false]       machine-readable JSON output
      --no-color[=true|false]   disable colored output (alias for --color=never)
      --no-input[=true|false]   never prompt; missing required input is an error (for scripts/agents; also TSKFLW_NO_INPUT)
      --no-pager[=true|false]   do not pipe long human output through a pager
      --paginate[=true|false]   page long human output through $PAGER (on a TTY), even if disabled in config
      --space string            select a registered entry point by label (also TSKFLW_SPACE; conflicts with -C)
      --theme string            color theme name (overrides TSKFLW_THEME and [theme].name in config)
```

### SEE ALSO

* [tskflwctl thread](tskflwctl_thread.md)	 - Work with initiative Threads over the task DAG

