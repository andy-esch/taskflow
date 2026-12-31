## tskflwctl task set

Set one or more frontmatter fields (validated, single atomic write)

### Synopsis

Set one or more task frontmatter fields in a single validated atomic write.
Graph-owned dependency fields (depends_on and the legacy blocked_by, dependencies,
and blocks fields) cannot be changed or removed here, including with --force.
They require the guarded dependency operations introduced by the dependency roadmap.

```
tskflwctl task set <task> [flags]
```

### Examples

```
  tskflwctl task set add-retry-backoff --priority high
  tskflwctl task set --priority high   # pick the task from a list
```

### Options

```
      --autonomy int         autonomy level 1-5
      --body string          replace the markdown body (its own call — not combined with field flags)
      --body-file string     replace the markdown body from a file (or - for stdin)
      --description string   one-line description (<=200 chars)
      --effort string        effort estimate
      --epic string          epic id
      --force[=true|false]   allow --set of a field tskflwctl doesn't know
  -h, --help[=true|false]    help for set
      --priority string      high|medium|low
      --set stringArray      key=value (repeatable); known fields are typed+validated, unknown keys need --force
      --tags strings         comma-separated tags
      --tier int             tier 1-5
      --unset stringArray    remove a frontmatter key (repeatable)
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

* [tskflwctl task](tskflwctl_task.md)	 - Work with tasks

