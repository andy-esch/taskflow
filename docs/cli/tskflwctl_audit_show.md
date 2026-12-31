## tskflwctl audit show

Show an audit's metadata and body

### Synopsis

Show an audit's metadata and body. Unparsed finding-like headers qualify the
parsed counts even with --frontmatter-only; use audit lint <audit> for details.

```
tskflwctl audit show <audit> [flags]
```

### Examples

```
  tskflwctl audit show 2026-06-20-api-gateway
  tskflwctl audit show 2026-06-20-api-gateway --section findings
  tskflwctl audit show 2026-06-20-api-gateway --frontmatter-only
```

### Options

```
      --frontmatter-only[=true|false]   show only the metadata, skipping the body
  -h, --help[=true|false]               help for show
      --raw[=true|false]                print the raw markdown body (skip rendering)
      --section string                  show only the body section whose heading matches this name (e.g. acceptance, progress)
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

