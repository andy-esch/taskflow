## tskflwctl config migrate

Apply safe, idempotent configuration upgrades

### Synopsis

Apply safe configuration upgrades such as minting a missing planning-repo id
or recording planning_repo_id on a legacy external pointer. The edit is atomic
and preserves comments, ordering, relative path spelling, and unknown keys.

```
tskflwctl config migrate [flags]
```

### Examples

```
  tskflwctl config migrate --dry-run
  tskflwctl config migrate --json
```

### Options

```
  -h, --help[=true|false]   help for migrate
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

* [tskflwctl config](tskflwctl_config.md)	 - Inspect, migrate, diagnose, and edit configuration

