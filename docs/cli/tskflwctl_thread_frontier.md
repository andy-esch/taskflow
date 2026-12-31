## tskflwctl thread frontier

Show active work and graph-clear pending members

### Synopsis

Show in-flight context, then graph-clear next-up and ready-to-start members. Candidates show status, priority, tier, and effort; order stays by stable ID, not priority. Missing values display as unset; --json retains raw planning values (empty strings or tier 0). Literal Unknown effort is preserved. In-flight work is not frontier membership. Unhealthy projections suppress dispatchable tasks and retain diagnostics.

```
tskflwctl thread frontier <thread> [flags]
```

### Options

```
  -h, --help[=true|false]   help for frontier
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

