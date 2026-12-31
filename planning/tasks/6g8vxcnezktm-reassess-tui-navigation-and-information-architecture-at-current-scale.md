---
schema: 1
id: 6g8vxcnezktm
status: next-up
epic: 18-tui-bubble-tea-interactive-planning-browser
description: Reassess the TUI's entity, view, focus, history, and mode hierarchy now that hidden states and tabs are straining navigation.
effort: 1-2 days
tier: 1
priority: high
autonomy_level: 2
tags: [tui, ux, navigation, information-architecture, research, design]
created: "2026-09-10"
updated_at: "2026-12-27"
depends_on: [6g86c7y6hn41]
audited: "2026-12-27"
audit_sources: [2026-12-20-weekly-task-sweep, 2026-12-27-weekly-task-sweep]
---
# Reassess TUI navigation and information architecture at current scale

## Objective

Re-evaluate the TUI's navigation model now that the original entity tabs, alternate detail views,
structured child selections, immersive modes, history, and Atlas have accumulated into a real
application. Produce a concise interaction architecture that makes location, available
destinations, action targets, and escape routes understandable without requiring memorized keys.

## Acceptance criteria

- [ ] A current-state inventory maps entity switching, tabs, pane focus, detail views, zoom,
  overlays, filters, structured child selection, cross-entity jumps, and history, identifying key
  collisions, hidden modes, unclear state, and inconsistent retreat behavior.
- [ ] The review distinguishes primary entities, filtered collections, alternate presentations,
  local graph focus, and transient overlays, then proposes a visible hierarchy and vocabulary for
  each rather than presenting all of them as equivalent tabs or modes.
- [ ] At least two coherent navigation models are compared against novice discovery, expert speed,
  narrow terminals, keyboard accessibility, future entities, and eventual web-adapter concepts.
- [ ] A binding and affordance contract defines how users discover destinations, identify the
  current view and active action target, move locally, open an entity, go Back, retreat from a mode,
  and reach help without context-dependent surprises.
- [ ] Existing shell-owned extension seams are assessed before proposing a rewrite; renderer-local
  shortcuts, core leakage, and entity-specific duplication are called out explicitly.
- [ ] The recommendation is tested through compact wireframes or state-transition examples and a
  maintainer feedback checkpoint, including the current Threads and Atlas experiences.
- [ ] A migration map re-scopes and sequences existing Back, structured-target, and alternate-view
  tasks, filing only the additional bounded implementation slices needed.

## Design attention

The original TUI deliberately chose a thin entity tab strip plus command jumps, but the number of
entities and nested presentations has grown. Treat that decision as evidence, not an immutable
constraint. Prefer one teachable system over more footer text, and preserve fast keyboard paths
without making hidden bindings the only way to discover functionality.

## Out of scope

- Implementing the redesign, changing planning-domain semantics, adding mouse support, or treating
  a web interface as a substitute for a coherent shared interaction model.

## Dogfood evidence: the spatial graph is a graph engine without a reading hierarchy

A 185-column capture of the 15-node navigation Thread makes the current scale problem concrete.
Before the first node, six dense rows mix Thread identity, topology completeness, selection layer,
dependency rank, boundary role, direction, health, viewport inventory, task status, node role, route
focus, and fan counts. The bottom inspector is semantically useful but can sit dozens of rows from
the selected node. Healthy evidence consumes the same prominence as a problem, while terms such as
`gate` and `fan` require graph-domain knowledge that the screen does not teach.

The `?` overlay already has section machinery and more than key bindings, but it is titled `Keys`,
fixed to a narrow key-reference layout, and receives only the active entity kind. It cannot know
whether Thread summary, dependency ranks, the full graph, or one-hop focus is active. Evaluate a
spatial-specific graph guide that leads with how to read the current view, defines Thread task and
external prerequisite concepts in plain language, explains multiple-route and crossing marks, then
lists navigation controls. Use that guide to remove permanent legend density rather than adding a
second wall of explanations.

The redesign should compare at least these concrete moves: a small mode/title strip; healthy state
collapsed while degraded evidence stays loud; selected-task context adjacent to the graph instead
of a distant bottom chasm; overflow cues shown only when relevant; plain-language node and route
vocabulary; and a shorter footer that makes `?` discoverable as the graph guide. Preserve exact
projection evidence and keyboard speed, but do not require users to decode renderer implementation
terms before they can answer what is active, what blocks it, and what it unlocks.

## Related

- Epic [18-tui-bubble-tea-interactive-planning-browser](../epics/18-tui-bubble-tea-interactive-planning-browser.md)
- Inform the
  [alternate-view and Thread identity discoverability task](6g87qn72901g-make-alternate-tui-views-and-thread-identity-discoverable.md)
- Coordinate with the reusable Back and structured-detail action-target tasks.
- Coordinate with the
  [large-Thread graph navigation investigation](6g8vxbv3d4xn-explore-progressive-disclosure-and-navigation-for-large-thread-graphs.md).
- Thread [Refine Thread and TUI navigation](../threads/6g90h4pg0q7n-refine-thread-and-tui-navigation.md)

## Lifecycle feedback evidence (2026-10-10)

The Thread-only lifecycle feedback fix (6ggkdbg0816h) retains the exact core remedy, independently summarizes task and Thread impacts, and preserves committed-cleanup warnings and reloads. The existing footer still truncates the entire flash to one terminal row and clears it on the next key: at 120 columns, a sole-member reopen can hide part of the recovery text, and long task labels or cleanup errors consume more of the budget. This is a presentation limitation, not a missing core receipt or a failed transition.

Include consequential mutation feedback in the navigation/help design: make committed versus refused outcomes, warning severity, and complete core recovery instructions discoverable on narrow terminals. Compare a bounded expandable result/help surface with other approaches before choosing a persistent notification system; do not invent adapter-owned repair advice. The small receipt-rendering fix does not claim to solve this layout problem.

The [selected-action review](../audits/6gm337aba0bh-2026-10-15-selected-tui-task-actions-implementation-claude.md)
also identified a feedback-policy boundary: the stale `mutationResultMsg` handler
reloads but preserves the newer selection's flash/editor, discarding any committed
cleanup warning carried by the old result. Session-stale results are dropped too.
Evaluate how consequential durable warnings remain discoverable without applying
old selection state, overwriting newer feedback, or suggesting an already-committed
write should be retried. This is design follow-up, not a reproduced wrong-target
write or a change to cancellation policy.

## Sweep refresh (2026-10-18)

2026-10-18: automated weekly sweep — re-verified every citation; no drift. The
task's premise and all of its evidence still hold against current `internal/tui/`.

**Verified accurate (2026-10-18).**

- The `?` overlay is still titled `Keys` and still rendered from a single
  key-reference heading (`internal/tui/help.go:307`), with `internal/tui/model_test.go:1338`
  asserting that title. The "cannot know whether Thread summary, dependency ranks,
  the full graph, or one-hop focus is active" observation is unchanged.
- The stale-result behaviour described under "Lifecycle feedback evidence" is exactly
  what the code does: `internal/tui/model.go:448-460` compares `kind`, `selectedRef()`,
  and `loadGen`, then reloads without applying the old result's flash/editor state,
  dropping any committed cleanup warning it carried. The audit this section cites
  (`planning/audits/6gm337aba0bh-...`) exists and is unchanged.
- All four cross-referenced task/thread links under "Related" resolve.

**Dependency state (2026-10-18).** `gate: clear`, `eligible: true`, `role: queued`.
The single `depends_on` edge (`6g86c7y6hn41`, the one-hop focus subgraph mode) is
`completed` with 6/6 criteria met, so nothing gates this task any more. Three
tier-2/high TUI tasks now wait on it — `add-a-reusable-back-action-for-tui-entity-navigation`
names it directly in `depends_on`. This is the head of the TUI navigation queue.

## Sweep refresh (2026-12-27)

The premise holds and the evidence still matches the code, after line drift. The TUI gained a whole authoring surface after the last audit, so the AC 1 inventory now has more to cover.

**Reference drift (verified 2026-12-27).**

- The `?` overlay heading is still `Keys`: `internal/tui/help.go:307` → `:308`. `internal/tui/model_test.go:1338` still asserts it.
- The stale-result handler in "Lifecycle feedback evidence": `internal/tui/model.go:448-460` → `:480-493`. It still compares `kind`, `selectedRef()` and `listGen`, and never applies the old result's flash/editor. It now reloads for `movedMsg`/`editedMsg` and for `editorClosedMsg` only when `err == nil`. Any other result is dropped without a reload, so a committed cleanup warning still disappears.

**New surfaces for the AC 1 inventory (shipped 2026-10-21..24, after the last audit).**

- Staged creation for all five creatable kinds (task, epic, audit, research, Thread), owned by `creationHost` (`internal/tui/creation_host.go:20-33`) and the shared form in `internal/tui/staged_creation.go`.
- A two-level `esc` retreat inside those forms (field editor → fields list → cancel), plus `q`-to-cancel outside text fields (`staged_creation.go:228,240`). This is another context-dependent retreat rule of the kind AC 1 and AC 4 target.
- One metadata owner for "create" discovery in the palette and footer (`pageCreationHint` / `pageCreationAction`, `creation_host.go:13-40`), hidden on the dashboard and Atlas. This is an existing shell-owned seam that AC 5 should assess.
- Contract doc: `docs/architecture/tui.md#epic-creation-and-shared-staging`.

**Dependency state (2026-12-27).** `gate: clear`, `eligible: true`, `role: queued`, unchanged. Four tasks are now `gate: blocked` on this one alone: `add-a-reusable-back-action-for-tui-entity-navigation`, `define-consistent-action-targets-for-structured-tui-detail-selections`, `make-alternate-tui-views-and-thread-identity-discoverable` and `refresh-the-threads-demo-after-the-tui-navigation-redesign`. It has sat eligible and unstarted since at least 2026-10-18.

## Progress Log

- 2026-12-20: automated weekly sweep — first flagged staged creation as new AC 1 inventory (`d3b53ff`, `68b29a1`, `7300ef1`, `f3979b0`, `02608ca`; host contracts in `0962cfb`); its result-feedback paths also widen the "consequential mutation feedback" design note.
- 2026-12-27: automated weekly sweep — premise and evidence re-verified with line drift; staged-creation forms and their retreat/discovery seams added as AC 1/AC 5 inventory inputs; still the sole blocker of four tier-2 TUI tasks.
