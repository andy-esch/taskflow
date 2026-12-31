## tskflwctl schema

Describe the tool's contract + per-kind authoring guidance (for agents)

### Synopsis

For triage, lead with the terse path: `epic show <id>` for an epic's task
roster, and `task list -o table -c slug,status,description` for a compact,
byte-stable table. --json is compact and also takes -c to project just the
fields you need; reach for full --json (no -c) when you need every frontmatter
field. A --json -c projection uses raw string values; canonical selectors use
wire keys while explicit legacy aliases retain their requested compatibility key. Only
full --json validates against --json-schema.

With no argument, emit the machine contract — statuses, the epic/bucket
enums, the task field registry with types, active/reserved process exits,
and every runnable command's enforced read-only/mutating safety capability
with stable names and meanings — so an
agent can drive the tool without parsing --help prose. With a kind, emit how
to author that document: the body section template, per-field guidance, and
conventions. With --json-schema, emit a JSON Schema for the full --json output
envelopes so an agent can validate the tool's output. Everything is derived
from the tool's own types and data.

```
tskflwctl schema [task|epic|audit|research|thread] [flags]
```

### Examples

```
  # Triage first: cheap, scannable views
  tskflwctl epic show <id>
  tskflwctl task list -o table -c slug,status,description
  # Full frontmatter only when you need every field:
  tskflwctl schema --json
  tskflwctl schema task
  tskflwctl schema --json-schema
```

### Options

```
  -h, --help[=true|false]          help for schema
      --json-schema[=true|false]   emit a JSON Schema (Draft 2020-12) for the --json output envelopes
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

