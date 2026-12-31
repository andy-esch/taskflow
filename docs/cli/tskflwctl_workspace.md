## tskflwctl workspace

Print the planning tree this directory resolves to

### Synopsis

Print the planning tree a command run from here would read and write.

External-planning routing is deliberately transparent: a repo whose
.tskflwctl.toml carries a planning_repo resolves into ANOTHER repo, so the
directory you are standing in is not necessarily the tree you would change.
This reports the resolved root, the config that selected it, and which
mechanism won — cheaply, before a mutation rather than after.

EXPERIMENTAL: this command and the `workspace` object on mutation receipts
may change shape while the multi-space work settles. Pin `schema_version`
if you script against it.

```
tskflwctl workspace [flags]
```

### Examples

```
  tskflwctl workspace
  tskflwctl workspace --json
```

### Options

```
  -h, --help[=true|false]   help for workspace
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

