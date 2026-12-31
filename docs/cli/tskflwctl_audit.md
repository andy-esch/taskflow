## tskflwctl audit

Work with code audits

### Options

```
  -h, --help[=true|false]   help for audit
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
* [tskflwctl audit append](tskflwctl_audit_append.md)	 - Add a narrative section to an audit (atomic; agent-facing)
* [tskflwctl audit close](tskflwctl_audit_close.md)	 - Move audit(s) to the closed bucket
* [tskflwctl audit defer](tskflwctl_audit_defer.md)	 - Move audit(s) to the deferred bucket
* [tskflwctl audit edit](tskflwctl_audit_edit.md)	 - Open an audit in your editor (whole file; re-validated on save)
* [tskflwctl audit finding](tskflwctl_audit_finding.md)	 - Set one finding's status, resolution, and candidate row (validated, atomic)
* [tskflwctl audit findings](tskflwctl_audit_findings.md)	 - Query findings across audits (or one) by status/effort/urgency/component
* [tskflwctl audit info](tskflwctl_audit_info.md)	 - Show an audit's metadata, finding tally, and local path when available (no body)
* [tskflwctl audit lint](tskflwctl_audit_lint.md)	 - Validate audit findings, managed candidate rows, and bucket↔state
* [tskflwctl audit list](tskflwctl_audit_list.md)	 - List audits (open by default)
* [tskflwctl audit new](tskflwctl_audit_new.md)	 - Create a new audit (open bucket, scaffolded findings)
* [tskflwctl audit path](tskflwctl_audit_path.md)	 - Print the absolute path to an audit's file
* [tskflwctl audit reopen](tskflwctl_audit_reopen.md)	 - Move audit(s) to the open bucket
* [tskflwctl audit show](tskflwctl_audit_show.md)	 - Show an audit's metadata and body

