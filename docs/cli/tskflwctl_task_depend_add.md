## tskflwctl task depend add

Add one or more hard prerequisites

```
tskflwctl task depend add <task> [flags]
```

### Examples

```
  tskflwctl task depend add deploy --on build --on verify
```

### Options

```
  -h, --help[=true|false]   help for add
      --on strings          prerequisite task reference (repeat or comma-separate)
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

