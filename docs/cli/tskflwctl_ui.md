## tskflwctl ui

Launch the interactive TUI (Bubble Tea)

### Synopsis

Browse and update planning entities without restarting the full-screen TUI.
Inside a planning repo it opens that repo; run it anywhere else and it opens the
atlas of registered spaces instead. Press `a` or run `:atlas` to switch between the
two; `o` changes atlas ordering and `O` reverses it. Open the shared
Config/About editor from Overview, with `:config`, or from the command palette; writes
use the same typed application service as `tskflwctl config edit`.
Press `c` on an entity page to stage creation. New Threads are empty and unstarted;
Thread membership and lifecycle changes remain CLI-only.

```
tskflwctl ui [flags]
```

### Examples

```
  tskflwctl ui
```

### Options

```
  -h, --help[=true|false]   help for ui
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

