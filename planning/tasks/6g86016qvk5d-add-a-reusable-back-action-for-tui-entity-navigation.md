---
schema: 1
id: 6g86016qvk5d
status: next-up
epic: 18-tui-bubble-tea-interactive-planning-browser
description: Make cross-entity navigation reversibly discoverable through one shell-owned Back action, including task jumps from Thread graphs.
effort: 1-2 days
tier: 2
priority: high
autonomy_level: 3
tags: [tui, navigation, ux, threads]
created: "2026-09-08"
depends_on: [6g6dw5js81f3, 6g8vxcnezktm]
updated_at: "2026-12-27"
audit_sources: [2026-10-18-weekly-task-sweep, 2026-12-20-weekly-task-sweep, 2026-12-27-weekly-task-sweep]
audited: "2026-12-27"
---

# Add a reusable Back action for TUI entity navigation

## Objective

Make following an entity in the TUI explicitly and consistently reversible. Introduce one
discoverable shell-owned Back action that works after opening a task from a Thread graph and across
the other cross-entity navigation surfaces, without making individual detail renderers own history.
Reconcile the new action with the existing `ctrl+o` jump history and contextual `Esc`/`h` behavior
instead of creating competing stacks.

## Acceptance criteria

- [ ] A documented Back binding returns from a Thread graph task jump to the same Thread
  presentation and selected canonical task identity.
- [ ] The action is owned by shared TUI navigation/history infrastructure and is reusable by every
  entity type rather than special-cased in the Thread renderer.
- [ ] Existing `ctrl+o`, contextual `Esc`, and `h` behavior have an explicit compatibility rule;
  the footer/help makes the preferred Back action discoverable where it is available.
- [ ] Cross-entity, reload, removed-target, empty-history, and repeated-back behavior is covered by
  focused tests.
- [ ] A bounded pass applies the shared action to existing cross-entity jumps and records any
  intentionally different local retreat behavior.

## Out of scope

- Browser-style forward history, persistence across process restarts, or changing entity-specific
  selection and scrolling semantics unrelated to returning from a jump.

## Related

- Epic [18-tui-bubble-tea-interactive-planning-browser](../epics/18-tui-bubble-tea-interactive-planning-browser.md)
- Discovered while dogfooding the
  [two-dimensional Thread graph prototype](6g6dw5js81f3-prototype-a-two-dimensional-navigable-thread-graph-view.md)
- Thread [Refine Thread and TUI navigation](../threads/6g90h4pg0q7n-refine-thread-and-tui-navigation.md)

## Sequencing

Follow the spatial Thread graph prototype so its real task-jump behavior supplies the first pinned
case, but keep this as general TUI navigation hardening. The prototype may continue using the
existing `ctrl+o` history while this task chooses and applies the reusable, discoverable contract.

## Sweep refresh (2026-10-18)

2026-10-18: automated weekly sweep — the Back action itself is still unbuilt, but
part of the infrastructure AC 2 asks for landed after this task was last updated,
and the Sequencing section is now out of date.

**Drift found — the restore machinery AC 1 describes already exists, under
`ctrl+o`.** When this task was written (last updated 2026-09-13) the follow stack
remembered only *where* a jump came from. `internal/tui/nav.go:32-38` now defines
`detailNavigationRestore{kind, key, view, selection, context}`, and
`internal/tui/model.go:103` holds `pendingDetailNavigation` to "restore
presentation/selection after an async `ctrl+o` return". That is precisely AC 1's
"returns ... to the same Thread presentation and selected canonical task
identity" — the capability exists; what is missing is the *discoverable, shared
Back action* that AC 2 and AC 3 are really about. The task is now less about
building history and more about naming, binding, and generalising history that
already works. Scope deliberately left unchanged; this is a framing note for
whoever picks it up.

**Verified accurate (2026-10-18).**

- `ctrl+o` is still the only jump-back binding (`internal/tui/keys.go:36,80`,
  `JumpBack`), still described as the vim jumplist, and the footer still
  advertises it as a breadcrumb rather than a Back affordance
  (`internal/tui/view.go:523-524`). AC 3's compatibility rule is still unwritten.
- `navStack` is still a shell-owned `[]navLoc` on the model
  (`internal/tui/model.go:102`) and `internal/tui/nav.go:211,253` still describe
  the shell as the owner of history — so AC 2's "not special-cased in the Thread
  renderer" premise holds today and is a property to preserve, not to create.

**Sequencing is satisfied but unrevised.** The Sequencing section says to follow
the spatial Thread graph prototype. That prototype (`6g6dw5js81f3`) is
`completed`, so the stated precondition is met and the pinned case it was meant
to supply is available. Left in place rather than rewritten, per sweep policy.

**Dependency state (2026-10-18).** `gate: blocked`, `eligible: false`,
`role: queued`. Of the two `depends_on` edges, `6g6dw5js81f3` is `completed` and
`6g8vxcnezktm` (`reassess-tui-navigation-and-information-architecture-at-current-scale`)
is `next-up` / `not-started` — that second edge is the sole remaining blocker.
The prose does not mention it: Sequencing discusses only the prototype. Not a
wrong edge (the reassessment's own AC 7 explicitly re-scopes "existing Back,
structured-target, and alternate-view tasks", so the edge is sound) — just a
Sequencing section that predates the edge and no longer tells the whole story.

## Sweep refresh (2026-12-27)

The Back action is still unbuilt; the 2026-10-18 framing (restore machinery exists under `ctrl+o`, and the missing piece is a discoverable, shared Back action) still holds. Citations re-pointed below. One new retreat surface has shipped since then and is in scope for AC 3 and AC 5.

**Reference drift (verified 2026-12-27).**

- `detailNavigationRestore{kind, key, view, selection, context}`: still `internal/tui/nav.go:32-38`.
- `navStack` / `pendingDetailNavigation`: `internal/tui/model.go:102-103` → `:103-104`.
- `JumpBack`: `internal/tui/keys.go:36,80` → `:37,82`. Still bound only to `ctrl+o`, still described as the "vim jumplist".
- Footer breadcrumb: `internal/tui/view.go:523-524` → `:545-546`. It still renders `↩ ctrl+o <label> (n)`, a breadcrumb rather than a named Back affordance.
- Shell ownership of history: only `internal/tui/nav.go:210` (the `openDetailSelection` comment) still says this. The old `:253` citation now points at `pushLoc`, which does not use the word "shell". The AC 2 premise still holds in code; one of its two citations has gone.

**New retreat surface: staged creation forms (shipped 2026-10-21..24).** Task, epic, audit, research and Thread creation now run through `creationHost` (`internal/tui/creation_host.go`) and the shared staged form (`internal/tui/staged_creation.go`). The form has a two-level `esc`: from a field editor, `esc` returns to the fields list (`:228`); from the fields list, `esc` cancels creation (`:240`). `q` also cancels when the cursor is not on a text field. AC 3's compatibility rule and AC 5's "intentionally different local retreat" record should cover this surface, which did not exist when the ACs were written. Documented at `docs/architecture/tui.md#epic-creation-and-shared-staging`.

**Dependency state (2026-12-27).** Unchanged: `gate: blocked`, `eligible: false`, `role: queued`. The sole blocker is still `6g8vxcnezktm` (reassess TUI navigation, `next-up`, not started).

## Progress Log

- 2026-12-20: automated weekly sweep — still unbuilt, still gated by the navigation reassessment; citations re-anchored (superseded by the 2026-12-27 block above).
- 2026-12-27: automated weekly sweep — still unbuilt; line drift re-pointed in nav/model/keys/view; the new staged-creation `esc`/`q` retreat surface flagged for AC 3/AC 5; still blocked only on the navigation reassessment.
