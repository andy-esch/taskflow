## tskflwctl task edit

Open a task in your editor (whole file; re-validated on save)

### Synopsis

Open the task's markdown file in $VISUAL/$EDITOR (falling back to vi). On
save the file is re-parsed: a frontmatter break (or a value the loader can't
read) reopens the editor with the error rather than landing on disk — deeper
field checks remain `lint`'s job. Graph-owned dependency fields are preservation-
only here: a semantic change is rejected, and a malformed dependency baseline
must be repaired deliberately before any edited candidate can land. Status is also
preservation-only: save content changes first, then use a task lifecycle verb.

The human counterpart to `task set`; agents
and scripts should drive `set` (deterministic) instead.

```
tskflwctl task edit <task> [flags]
```

### Examples

```
  tskflwctl task edit add-retry-backoff
  tskflwctl task edit   # pick from a list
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

* [tskflwctl task](tskflwctl_task.md)	 - Work with tasks

