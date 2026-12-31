## tskflwctl theme

Inspect color themes

### Synopsis

Inspect color themes. Select one with --theme, the TSKFLW_THEME env, or the
[theme] table in .tskflwctl.toml, or the same table in the user config at
~/.config/tskflwctl/config.toml (precedence: flag > env > repo config >
user config).

On a truecolor terminal the theme drives every colored surface — status glyphs,
bars, the TUI, and the picker. On a 16-color terminal the semantic colors fall
back to your terminal's own palette (so they look the same across themes there).

### Options

```
  -h, --help[=true|false]   help for theme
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
* [tskflwctl theme list](tskflwctl_theme_list.md)	 - List the available color themes
* [tskflwctl theme preview](tskflwctl_theme_preview.md)	 - Preview a theme's palette (color swatches + a sample bar)

