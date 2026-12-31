## tskflwctl

Local-first planning CLI (tasks, Threads, epics, audits, research) over markdown

### Options

```
  -C, --chdir string            anchor to the planning repo at this path (conflicts with --space)
      --color string            colorize output: auto|always|never (default "auto")
      --dry-run[=true|false]    preview the mutation without writing (validation still runs)
  -h, --help[=true|false]       help for tskflwctl
      --json[=true|false]       machine-readable JSON output
      --no-color[=true|false]   disable colored output (alias for --color=never)
      --no-input[=true|false]   never prompt; missing required input is an error (for scripts/agents; also TSKFLW_NO_INPUT)
      --no-pager[=true|false]   do not pipe long human output through a pager
      --paginate[=true|false]   page long human output through $PAGER (on a TTY), even if disabled in config
      --space string            select a registered entry point by label (also TSKFLW_SPACE; conflicts with -C)
      --theme string            color theme name (overrides TSKFLW_THEME and [theme].name in config)
```

### SEE ALSO

* [tskflwctl audit](tskflwctl_audit.md)	 - Work with code audits
* [tskflwctl board](tskflwctl_board.md)	 - Active-work board: tasks by status (next-up → ready-to-start → in-progress)
* [tskflwctl completion](tskflwctl_completion.md)	 - Generate the autocompletion script for the specified shell
* [tskflwctl config](tskflwctl_config.md)	 - Inspect, migrate, diagnose, and edit configuration
* [tskflwctl epic](tskflwctl_epic.md)	 - Work with epics
* [tskflwctl init](tskflwctl_init.md)	 - Scaffold a planning tree here, or point at an external planning repo
* [tskflwctl lint](tskflwctl_lint.md)	 - Validate planning entities, audit projections, and task-dependency graph integrity
* [tskflwctl research](tskflwctl_research.md)	 - Work with research docs
* [tskflwctl schema](tskflwctl_schema.md)	 - Describe the tool's contract + per-kind authoring guidance (for agents)
* [tskflwctl space](tskflwctl_space.md)	 - Manage planning spaces and their registered entry points
* [tskflwctl status](tskflwctl_status.md)	 - At-a-glance project dashboard (counts, in-progress, epic progress)
* [tskflwctl task](tskflwctl_task.md)	 - Work with tasks
* [tskflwctl template](tskflwctl_template.md)	 - List and inspect the body scaffolds `new --template` can use
* [tskflwctl theme](tskflwctl_theme.md)	 - Inspect color themes
* [tskflwctl thread](tskflwctl_thread.md)	 - Work with initiative Threads over the task DAG
* [tskflwctl ui](tskflwctl_ui.md)	 - Launch the interactive TUI (Bubble Tea)
* [tskflwctl version](tskflwctl_version.md)	 - Print the tskflwctl version
* [tskflwctl workspace](tskflwctl_workspace.md)	 - Print the planning tree this directory resolves to

