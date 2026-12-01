---
schema: 1
status: ready-to-start
epic: 18-tui-bubble-tea-interactive-planning-browser
description: Unreadable records show only as TUI counts; make them inspectable and openable in $EDITOR via the local repair capability, not via Location.
effort: Unknown
tier: 3
priority: medium
autonomy_level: 3
tags: [tui]
created: "2026-06-24"
id: 6ffdv9g01q40
audited: "2026-11-29"
updated_at: "2026-11-29"
---
# Edit unreadable files from the TUI

## Objective

Turn unreadable-record counts into an actionable diagnostic surface. A user should
be able to inspect an error and, when an authorized local repair capability is
available, open that exact record in $EDITOR and reload it after repair.

## Scope and implementation constraints

Offer a discoverable problems list or overlay without mixing invalid records into
ordinary typed entity rows. Include task, epic, audit and research load problems,
plus the separate unreadable Thread channel. Dashboard counts should route to the
owning diagnostic surface rather than imply the CLI is the only repair route.

The current portable diagnostic type is `core.LoadProblem`. Its opaque Location,
a filename, or an untrusted declared ID is not identity or permission to open a
path. Use an explicit local repair/path capability bound to the selected source
and active session; extend the application capability narrowly if malformed
records cannot safely use the existing editor handoff. Pathless adapters still
show actionable diagnostics without pretending a local editor is available.

Retain selection and generation checks across delayed replies, workspace changes,
explicit reloads and watcher events. Repaired records enter the normal list;
persisting errors remain inspectable. Duplicate or missing identities must not
open an unrelated file.

## Superseded assumptions

The original path-returning pseudo-row sketch and FileProblem/List* citations
predated portable reads. They are retired, not a recipe to bypass capability
authorization. This is an editor-assisted repair surface, not graph repair or raw
filesystem administration.

## Acceptance criteria

- [ ] Unreadable files (`problems`) are reachable in the TUI — e.g. a "problems"
      view/list or a footer affordance that jumps to them — without disturbing the
      normal browse flow.
- [ ] A selected unreadable record can open in the external editor only through
  an explicit authorized local repair/path capability; reloading promotes
  repaired records or retains actionable errors, without guessing authority from
  Location.
- [ ] The parse error is visible (detail pane or row) so you know what to fix
      before opening the editor.
- [ ] Normal code gates pass; update the README TUI entry point and
  docs/architecture/tui.md for new navigation or asynchronous behavior. Binding
  details stay in owning help sections rather than copied key inventories.
- [ ] Cover task, epic, audit, research and Thread diagnostics,
  duplicate/missing source identity, pathless adapters, delayed results and
  workspace activation without opening an unrelated file.

## Out of scope

A built-in text editor, reconstructing local authority from diagnostic strings,
graph-repair policy changes, or a new machine-output diagnostic format.

## Related

- [Authoring Thread](../threads/6gmshnmnew7p-enable-routine-planning-and-workspace-management-in-the-tui.md).
- [TUI asynchronous work and editor handoff](../../docs/architecture/tui.md).
- [Planning-data capability and identity contracts](../../docs/architecture/planning-data.md).
- [Portable read contracts](../../internal/core/store.go).

## Sweep verification (2026-11-29)

Automated weekly sweep against `main` @ `998481d`. No acceptance criterion is met — there
is still no TUI problems list — but the capability this task asks for has partly landed
underneath it since the last audit (2026-09-13):

- **The local repair handle now exists on the diagnostic.** `core.LoadProblem`
  (`internal/core/entity_read.go:67`) gained a `LocalPath` field documented as *"an
  independently optional repair handle for local adapters"*, alongside the rule that
  *"Location alone never authorizes repair"* (`:50–54`). The local store populates it
  (`internal/store/entity_read.go:55`, `:140`; `internal/store/danglers.go:64`;
  `internal/core/service_task.go:329`). That is the "explicit local repair/path
  capability" this task's second acceptance criterion requires — the open work is wiring
  it to a selectable diagnostic, not inventing it. Pathless adapters leave it empty, which
  matches the "pathless adapters still show diagnostics" constraint.
- **The TUI already has a guarded editor-handoff flow for typed rows**:
  `resolveLocalPath` / `recheckLocalPath` (`internal/tui/commands.go:23`, `:30`), used by
  edit/yank in `internal/tui/model.go:1632`, `:1649`, with a stable-ID recheck after the
  first result. Whether diagnostics reuse this flow (keyed by recovered identity, which
  `LoadProblem` may lack) or read `LoadProblem.LocalPath` directly is the design question
  now — left for the implementer.
- **Surfaces still count-only.** The dashboard still reads
  `"%d unreadable planning record(s) (run lint)"` (`internal/tui/dashboard.go:243`) —
  the CLI-only repair hint the Scope section wants replaced. Thread read problems are a
  separate `core.ThreadReadProblem` channel (`internal/tui/thread_projection.go:18`)
  shown as a count in `internal/tui/view.go:225`, `:553`. The TUI holds
  `problems []core.LoadProblem` per entity list (`internal/tui/entity.go:197`).

`effort` left as `Unknown`: the capability landing shrinks the design surface, but the
multi-kind coverage and stale-selection criteria are unchanged.

## Progress Log

- 2026-11-29: automated weekly sweep — `LoadProblem.LocalPath` repair handle has shipped; TUI still exposes problems only as counts; description tightened to ≤150 chars.
