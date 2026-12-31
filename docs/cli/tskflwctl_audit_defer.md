## tskflwctl audit defer

Move audit(s) to the deferred bucket

### Synopsis

Move audit(s) to the deferred bucket. Close/defer require every parsed finding to have a terminal status:
fixed, tracked, deferred, superseded, or wontfix. Open, in-progress, missing, or
invalid statuses and unparsed finding-like headers (including ambiguous headings)
block. Inspect with audit findings <audit> and audit lint <audit>; no --force bypass. Reopen is available
for repair. Empty audits may close/defer. Dry-run applies the same validation.

```
tskflwctl audit defer <audit>... [flags]
```

### Examples

```
  tskflwctl audit defer 2026-06-06-schemas-scripts
  tskflwctl audit defer   # pick from a list
```

### Options

```
  -h, --help[=true|false]   help for defer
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

