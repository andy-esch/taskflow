## tskflwctl task depend migrate

Convert all safe legacy dependency fields to canonical depends_on IDs

### Synopsis

Convert every legacy blocked_by, dependencies, and blocks field occurrence to canonical depends_on IDs and remove the legacy keys. Present-but-empty legacy keys are also removed. The repository-wide plan writes dependents before legacy blocks owners so every durable prefix remains conservative and a retry converges after interruption.

```
tskflwctl task depend migrate [flags]
```

### Examples

```
  tskflwctl task depend migrate --dry-run --json
  tskflwctl task depend migrate
```

### Options

```
  -h, --help[=true|false]   help for migrate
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

* [tskflwctl task depend](tskflwctl_task_depend.md)	 - Change repository-global task dependencies through the graph guard

