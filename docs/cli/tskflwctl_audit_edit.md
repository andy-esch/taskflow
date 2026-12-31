## tskflwctl audit edit

Open an audit in your editor (whole file; re-validated on save)

### Synopsis

Open the audit's markdown file in $VISUAL/$EDITOR (falling back to vi). On save
the file is re-parsed: a frontmatter break reopens the editor with the error rather
than landing on disk. Findings and managed candidate rows are then lint-checked,
with any issues surfaced as a warning. The human counterpart
to `audit append` (scriptable).

```
tskflwctl audit edit <audit> [flags]
```

### Examples

```
  tskflwctl audit edit 2026-06-20-api-gateway
  tskflwctl audit edit   # pick from a list
```

### Options

```
  -h, --help[=true|false]   help for edit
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

