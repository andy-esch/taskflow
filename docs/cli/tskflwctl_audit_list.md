## tskflwctl audit list

List audits (open by default)

### Synopsis

List audits with a segmented progress bar per row.

The headline number is the SETTLED share — findings that have reached a terminal
disposition, however they got there — with complete parsing, 100% is the point an open audit
becomes `✔ ready to close`. The bar says how it settled, grouping the seven statuses
into four bands so the shape reads at a glance:

  █ green   settled here         fixed · tracked
  ▓ yellow  still being worked   in-progress
  ▒ gray    settled by dropping  deferred · superseded · wontfix
  ░ dim     still open           open

The glyphs differ as well as the colors, so the bands survive --color=never.
Unparsed finding-like headers are reported separately, never counted as findings;
use audit lint <audit> to inspect them. The optional unparsed_findings column
(alias unparsed) is blank when the optional JSON count is absent.

```
tskflwctl audit list [flags]
```

### Examples

```
  tskflwctl audit list
  tskflwctl audit list --all -o table -c slug,open
  tskflwctl audit list --closed -o json
```

### Options

```
      --all[=true|false]        all buckets
      --closed[=true|false]     closed audits only
  -c, --columns strings         select columns for -o table/csv/json, comma-separated (-o table when no format is pinned); available: slug,bucket,area,date,findings,open_findings,id,unparsed_findings,location
      --cursor string           resume page.next_cursor with the same filters, sort, and limit; restart if results changed
      --deferred[=true|false]   deferred audits only
  -h, --help[=true|false]       help for list
      --limit string            maximum returned rows (integer 1-1000; omitted means unbounded)
  -o, --output string           output format: human|json|name|table|csv
  -q, --quiet[=true|false]      concise command handles, one per line (alias for -o name)
      --search string           case-insensitive substring in list metadata, not full bodies (maximum 256 UTF-8 bytes)
      --sort string             sort by id|name|created|updated; prefix with - for descending (findings: id|name only)
      --updated-since string    own updated date >= YYYY-MM-DD, falling back to creation; not a complete change feed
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

