## tskflwctl audit append

Add a narrative section to an audit (atomic; agent-facing)

### Synopsis

Add markdown to an audit's narrative in one atomic, validated write — the
scriptable counterpart to `audit edit`. A trailing managed Candidate tasks section
remains final, so ordinary prose cannot become malformed projection content. Content
comes from --body, --body-file, or stdin (--body-file -); a blank line separates it
from adjacent sections. Use `audit finding new` for findings. A heading that reads as
a finding but would parse to nothing is still refused here, with the canonical
replacement; `audit lint` and `lint --fix` cover drift already in the file.

```
tskflwctl audit append <audit> [flags]
```

### Examples

```
  tskflwctl audit append my-audit --body '## Review context'
  tskflwctl audit append my-audit --body-file - <<'EOF'
## Validation notes

Cache hit rate fell to 40%.
EOF
  cat follow-up.md | tskflwctl audit append my-audit --body-file -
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

* [tskflwctl audit](tskflwctl_audit.md)	 - Work with code audits

