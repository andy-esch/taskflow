## tskflwctl task

Work with tasks

### Options

```
  -h, --help[=true|false]   help for task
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

* [tskflwctl](tskflwctl.md)	 - Local-first planning CLI (tasks, Threads, epics, audits, research) over markdown
* [tskflwctl task ac](tskflwctl_task_ac.md)	 - List a task's acceptance criteria, or check/uncheck one by index
* [tskflwctl task append](tskflwctl_task_append.md)	 - Append a section to a task's body (atomic; agent-facing)
* [tskflwctl task blockers](tskflwctl_task_blockers.md)	 - Explain the actionable blockers for a task
* [tskflwctl task complete](tskflwctl_task_complete.md)	 - Move task(s) to completed
* [tskflwctl task defer](tskflwctl_task_defer.md)	 - Move task(s) to deferred (optionally with a revisit date)
* [tskflwctl task depend](tskflwctl_task_depend.md)	 - Change repository-global task dependencies through the graph guard
* [tskflwctl task deprecate](tskflwctl_task_deprecate.md)	 - Move task(s) to deprecated
* [tskflwctl task edit](tskflwctl_task_edit.md)	 - Open a task in your editor (whole file; re-validated on save)
* [tskflwctl task info](tskflwctl_task_info.md)	 - Show a task's metadata, acceptance tally, and local path when available (no body)
* [tskflwctl task list](tskflwctl_task_list.md)	 - List tasks (active by default)
* [tskflwctl task move](tskflwctl_task_move.md)	 - Transition task(s) to <status> (generic escape hatch)
* [tskflwctl task new](tskflwctl_task_new.md)	 - Create a new task (validated, handoff-ready scaffold)
* [tskflwctl task next](tskflwctl_task_next.md)	 - Move task(s) to next-up
* [tskflwctl task path](tskflwctl_task_path.md)	 - Print the absolute path to a task's file
* [tskflwctl task ready](tskflwctl_task_ready.md)	 - Move task(s) to ready-to-start
* [tskflwctl task rename](tskflwctl_task_rename.md)	 - Re-title a task (new slug, id kept) and cascade its inbound body links
* [tskflwctl task set](tskflwctl_task_set.md)	 - Set one or more frontmatter fields (validated, single atomic write)
* [tskflwctl task show](tskflwctl_task_show.md)	 - Show a task's metadata and body
* [tskflwctl task start](tskflwctl_task_start.md)	 - Move task(s) to in-progress
* [tskflwctl task unblocks](tskflwctl_task_unblocks.md)	 - Show every task transitively downstream of this task

