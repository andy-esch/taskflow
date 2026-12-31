## tskflwctl space forget

Drop an entry point from the registry (the repo itself is untouched)

### Synopsis

Remove an entry from the registry.

This never touches the repo on disk — forgetting is a registry edit, not a
deletion, so a space can always be re-added with `space add`.

```
tskflwctl space forget <id> [flags]
```

### Examples

```
  tskflwctl space forget old-thing
```

### Options

```
  -h, --help[=true|false]   help for forget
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

* [tskflwctl space](tskflwctl_space.md)	 - Manage planning spaces and their registered entry points

