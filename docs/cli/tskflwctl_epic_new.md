## tskflwctl epic new

Create a new epic (auto-numbered NN-slug)

```
tskflwctl epic new <title> [flags]
```

### Examples

```
  tskflwctl epic new "Billing overhaul" --description "Replace the legacy pipeline"
```

### Options

```
      --body string          override the default body scaffold
      --body-file string     read the body from a file, or - for stdin (replaces --body)
      --description string   one-line description (required, <=200 chars)
  -h, --help[=true|false]    help for new
      --priority string      high|medium|low (default "medium")
      --status string        epic status: active|retired|deprecated (default "active")
      --tags strings         comma-separated tags
      --template string      body scaffold to use (default "default"); completes the available names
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

* [tskflwctl epic](tskflwctl_epic.md)	 - Work with epics

