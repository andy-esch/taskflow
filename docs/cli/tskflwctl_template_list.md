## tskflwctl template list

List available body templates (kind, name, description)

```
tskflwctl template list [flags]
```

### Examples

```
  tskflwctl template list
  tskflwctl template list --kind audit --json
```

### Options

```
  -h, --help[=true|false]   help for list
      --kind string         restrict to one kind (task|epic|audit|research|thread)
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

* [tskflwctl template](tskflwctl_template.md)	 - List and inspect the body scaffolds `new --template` can use

