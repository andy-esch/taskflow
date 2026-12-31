## tskflwctl task new

Create a new task (validated, handoff-ready scaffold)

```
tskflwctl task new <title> [flags]
```

### Examples

```
  tskflwctl task new "Add retry backoff" --epic 17-pm-go-cli --tags net
  tskflwctl task new "Triage flaky test" --epic 17-pm-go-cli --next
```

### Options

```
      --autonomy int         autonomy level 1-5 (default 3)
      --body string          override the default body scaffold
      --body-file string     read the body from a file, or - for stdin (replaces --body)
      --description string   one-line description (<=200 chars)
      --effort string        effort estimate (default "Unknown")
      --epic string          epic id (required)
  -h, --help[=true|false]    help for new
      --next[=true|false]    create in next-up instead of ready-to-start
      --priority string      high|medium|low (default "medium")
      --start[=true|false]   create directly in in-progress
      --tags strings         comma-separated tags (at least one required)
      --template string      body scaffold to use (default "default"); completes the available names
      --tier int             tier 1-5 (default 3)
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

