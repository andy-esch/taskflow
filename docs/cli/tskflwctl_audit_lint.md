## tskflwctl audit lint

Validate audit findings, managed candidate rows, and bucket↔state

### Synopsis

Lint audit findings — the audit analog of `lint` (which covers tasks, epics, and research).
Checks every finding has a legal **Status:** (catching typos a free-text edit
allows), every `candidate-tasks:v1` row still matches its finding, and a non-open
audit has only terminal parsed findings (open, in-progress, missing, and invalid
statuses are unsettled). Legacy unversioned candidate prose is ignored. With no argument
it lints every audit; with a slug, just that one. Exit 11 when issues are found.

```
tskflwctl audit lint [audit] [flags]
```

### Examples

```
  tskflwctl audit lint
  tskflwctl audit lint 2026-06-14-gateway --json
```

### Options

```
  -h, --help[=true|false]   help for lint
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

* [tskflwctl audit](tskflwctl_audit.md)	 - Work with code audits

