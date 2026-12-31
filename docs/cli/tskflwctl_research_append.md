## tskflwctl research append

Append a section to a research doc's body (atomic; agent-facing)

### Synopsis

Append markdown to the end of a research doc's body in one atomic, validated write —
the scriptable counterpart to `research edit`. Content comes from --body, --body-file,
or stdin (--body-file -); a blank line separates it from the existing body.

Stamps updated_at. `created` stays immutable — the id is minted from it.

```
tskflwctl research append <research> [flags]
```

### Examples

```
  tskflwctl research append theming-libs --body "## Addendum\n\nlipgloss v2 shipped."
  cat notes.md | tskflwctl research append theming-libs --body-file -
```

### Options

```
      --body string         markdown to append
      --body-file string    read the markdown to append from a file (or - for stdin)
  -h, --help[=true|false]   help for append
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

* [tskflwctl research](tskflwctl_research.md)	 - Work with research docs

