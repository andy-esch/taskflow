## tskflwctl task depend

Change repository-global task dependencies through the graph guard

### Synopsis

Change repository-global task dependencies through the graph guard.

Mutation receipts carry core-owned impact warnings and recovery guidance. With
--dry-run, impacts describe proposed changes, not persisted state. After a failed
multi-file write, inspect the current graph and applied/remaining task IDs before
resuming; a planned impact does not prove its task file was written.

### Options

```
  -h, --help[=true|false]   help for depend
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
* [tskflwctl task depend add](tskflwctl_task_depend_add.md)	 - Add one or more hard prerequisites
* [tskflwctl task depend migrate](tskflwctl_task_depend_migrate.md)	 - Convert all safe legacy dependency fields to canonical depends_on IDs
* [tskflwctl task depend remove](tskflwctl_task_depend_remove.md)	 - Remove one or more hard prerequisites
* [tskflwctl task depend repair](tskflwctl_task_depend_repair.md)	 - Diagnose or repair broken graph-owned declarations

