---
schema: 1
id: 6gmshzxchdzc
status: ready-to-start
epic: 18-tui-bubble-tea-interactive-planning-browser
description: Curate Thread membership and lifecycle from the existing TUI list/detail/graph views instead of a CLI round trip for every change.
effort: 1-2 days
tier: 2
priority: medium
autonomy_level: 3
tags: [tui, authoring, ux]
created: "2026-10-17"
depends_on: [6gmshzw7we0m]
updated_at: "2026-12-06"
audited: "2026-12-06"
---
# Manage Thread membership and lifecycle from the TUI

## Objective

Allow routine Thread curation from the existing list/detail/graph presentations instead of requiring CLI round trips for every membership or lifecycle change.

## Scope

Add/remove existing task members through searchable, identity-aware selection and expose the established start/complete/cancel/reopen lifecycle as applicable. Reuse core Thread projections and guarded mutation services.

## Acceptance criteria

- [ ] Thread detail exposes discoverable add/remove-member and applicable lifecycle actions with human labels and canonical identity disambiguation.
- [ ] Membership updates preserve repository-global dependency edges; external prerequisites remain visibly distinct from members.
- [ ] Lifecycle eligibility and completion/cancellation rules come from core, with refusals, impacts and partial/finalization receipts shown without a second UI policy.
- [ ] Selected Thread/task endpoints cannot be rebound by rename, deletion, impostor labels, refreshed selections or workspace switching; supply bounded selected-entry seams if necessary.
- [ ] Watcher refresh preserves the intended Thread/node selection, and tests/help/docs plus normal gates cover successful, refused, stale and partial outcomes.

## Design attention

The [creation slice](6gp1ytgea8dt-create-threads-from-the-tui-with-guarded-per-kind-intent.md)
deliberately creates empty Threads. Resolve the member-selection, confirmation
and refresh/recovery interaction with the owner before implementing this curation
flow; no picker or combined authoring design was approved as part of creation.
Task sequencing belongs to the [dependency-editing task](6gmshzxksjcn-edit-task-dependencies-from-the-tui-with-guarded-graph-feedback.md),
not an implicit side effect of adding members.

No drag-to-link graph editing is required. Adding a task to a Thread is not a dependency declaration, and cancelling a Thread does not cancel its tasks.

## Out of scope

Creating/deleting tasks as a side effect, graph layout changes, bulk manifests, automatic edge cleanup, or new Thread semantics.

## Related

- [Authoring capability boundary and sequencing](../threads/6gmshnmnew7p-enable-routine-planning-and-workspace-management-in-the-tui.md).
- [Owning service_thread.go](../../internal/core/service_thread.go).
- [Owning thread_mutation.go](../../internal/core/thread_mutation.go).
- [Owning thread_projection.go](../../internal/tui/thread_projection.go).

## Sweep verification (2026-12-06)

Automated weekly sweep against `main` @ 432b8a9. Not started; no criterion is met and
nothing was ticked. The gate has been clear since the prerequisite action contract
(`6gmshzw7we0m`) completed on 2026-10-18.

- **Creation slice shipped.** [`6gp1ytgea8dt`](6gp1ytgea8dt-create-threads-from-the-tui-with-guarded-per-kind-intent.md)
  completed 2026-10-24 (`f3979b0`, `internal/tui/thread_create.go`) and creates empty
  unstarted Threads through `Service.NewThread`. The Design-attention prerequisite of
  resolving member selection, confirmation and refresh/recovery with the owner **is
  still open**. No owner decision is recorded here or in the Thread.
- **Thread writes are reference-only.** `AddThreadMembers` / `RemoveThreadMembers`
  (`internal/core/service_thread.go:126,132`) and `Start/Complete/Cancel/ReopenThread`
  (`:163–175`) all take string references. There is no `ThreadMutationTarget` beside
  the task/epic/audit targets in `internal/core/store.go:27–42`, so criterion 4's
  "supply bounded selected-entry seams" is required work, not optional.
- No TUI code calls any Thread mutation besides `NewThread`. The dependency-editing
  sibling (`6gmshzxksjcn`) is still `ready-to-start`. Cited `service_thread.go`,
  `thread_mutation.go` and `internal/tui/thread_projection.go` exist; links verified
  accurate (2026-12-06).

## Progress Log

- 2026-12-06: automated weekly sweep — creation slice shipped 2026-10-24, but the owner checkpoint on member selection is still unrecorded and Thread mutations have no selected-identity seam.
