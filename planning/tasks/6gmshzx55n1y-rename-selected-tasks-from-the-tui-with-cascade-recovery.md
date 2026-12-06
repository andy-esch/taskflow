---
schema: 1
id: 6gmshzx55n1y
status: ready-to-start
epic: 18-tui-bubble-tea-interactive-planning-browser
description: Make task retitling a native, deliberate TUI operation that keeps stable identity and the existing rename/cascade recovery contract.
effort: 1 day
tier: 2
priority: medium
autonomy_level: 3
tags: [tui, authoring, ux]
created: "2026-10-17"
depends_on: [6gmshzw7we0m]
updated_at: "2026-12-06"
audited: "2026-12-06"
---
# Rename selected tasks from the TUI with cascade recovery

## Objective

Make task title changes a native, deliberate operation that preserves stable identity and the existing multi-document rename/cascade recovery contract.

## Scope

Offer a discoverable rename form showing current and proposed title in the active planning space. Invoke a selected-identity application path, with bounded core/store changes if the existing reference-based RenameTask cannot safely consume a prior TUI selection.

## Acceptance criteria

- [ ] A task can be renamed from the TUI without invoking the CLI or editing its filename manually; the same stable task remains selected afterward.
- [ ] Deleted/renamed sources, ID-shaped impostor slugs and workspace switching cannot redirect the selected action.
- [ ] Display affected-link/cascade context where available and preserve the exact core receipt on conflicts or committed-but-incomplete outcomes.
- [ ] Do not report partial completion as success or blindly retry/remint; render inspection/reconciliation guidance and reload coherent task/Thread views.
- [ ] Cancellation, duplicate submission, watcher refresh, successful/no-op rename and hostile identity/partial-failure paths have focused tests and updated help/docs.

## Design attention

Rename is not an ordinary title field setter: it may change a path and multiple inbound links. Keep semantic policy and recovery in core and persistence.

## Out of scope

Renaming other entity kinds, changing stable IDs, generic file moves, or automatic rollback/reconciliation.

## Related

- [Authoring capability boundary and sequencing](../threads/6gmshnmnew7p-enable-routine-planning-and-workspace-management-in-the-tui.md).
- [Owning task_rename.go](../../internal/core/task_rename.go).
- [Owning service_task.go](../../internal/core/service_task.go).
- [Owning rename.go](../../internal/store/rename.go).

## Sweep verification (2026-12-06)

Automated weekly sweep against `main` @ 432b8a9. Not started; no criterion is met and
nothing was ticked. The gate has been clear since the prerequisite action contract
(`6gmshzw7we0m`) completed on 2026-10-18.

- **Rename is still reference-only.** `Service.RenameTask(slug, newTitle, dryRun)`
  (`internal/core/service_task.go:1039`) and the store port
  `RenameTask(slug, …)` (`internal/core/store.go:84`, `internal/store/rename.go:34`)
  take a human reference. There is no `TaskMutationTarget` / selected-identity variant,
  so the Scope's "bounded core/store changes" clause is still needed. Precedents for
  that seam are `SetSelectedTaskFields` (`service_task.go:774`) and
  `NewTaskForSelectedEpic` (`internal/core/selected_task_creation.go:46`).
- **Committed-failure contract tightened after creation.** `127ca64` (2026-10-17)
  made the CLI require reconciliation after a rename's destination commit
  (`internal/core/task_rename.go`, `TaskRenameFailure` / `taskRenameFailureRemedy`,
  documented in `docs/architecture/persistence.md`). That is the receipt/remedy this
  task's criteria 3–4 should render, not re-derive.
- No TUI code calls `RenameTask` yet. Cited `task_rename.go`, `service_task.go` and
  `store/rename.go` exist; links verified accurate (2026-12-06).

## Progress Log

- 2026-12-06: automated weekly sweep — gate clear since 2026-10-18; rename remains slug-addressed in core and store, so a selected-identity rename seam is still prerequisite work inside this task.
