---
schema: 1
id: 6gmshzwxxce3
status: ready-to-start
epic: 18-tui-bubble-tea-interactive-planning-browser
description: Close the routine task-field gaps in the existing inline editor, especially epic reassignment and autonomy, without raw frontmatter editing.
effort: 1 day
tier: 2
priority: medium
autonomy_level: 3
tags: [tui, authoring, ux]
created: "2026-10-17"
depends_on: [6gmshzw7we0m]
updated_at: "2026-12-06"
audited: "2026-12-06"
audit_sources: [2026-12-06-weekly-task-sweep]
---
# Expose remaining routine task metadata through TUI pickers

## Objective

Close the routine task-field gaps in the existing inline editor, especially epic reassignment and autonomy, without introducing raw frontmatter editing.

## Scope

Audit existing editableFields against routine core task fields, then add the justified missing fields with typed widgets and contextual help. Preserve existing description, priority, tags, effort, tier and revisit behavior.

## Acceptance criteria

- [ ] Record the concrete supported field set and deliberately excluded tool-owned/graph/lifecycle fields against current core contracts.
- [ ] An existing task can select a valid epic and change autonomy through discoverable native actions with current values and field meanings visible.
- [ ] Writes retain selected task and chosen epic intent across rename, deletion, duplicate labels and workspace switching; add bounded core support where a fresh-reference API cannot guarantee that.
- [ ] Save/cancel and validation behavior follows the reviewed action contract, preserves failed input, and retains partial/finalization feedback without blind replay.
- [ ] Focused interaction/identity/watch tests, normal code gates and owning help/architecture updates pass.

## Design attention

Keep lifecycle transitions, dependencies and title/cascade rename in their dedicated actions. Do not copy descriptor arrays or invent a second validation policy.

## Out of scope

Custom/unknown field editing, raw IDs/timestamps, schema controls, a full replacement for the existing editor, or cross-space batch edits.

## Related

- [Authoring capability boundary and sequencing](../threads/6gmshnmnew7p-enable-routine-planning-and-workspace-management-in-the-tui.md).
- [Owning edit.go](../../internal/tui/edit.go).
- [Owning service_task.go](../../internal/core/service_task.go).

## Sweep verification (2026-12-06)

Automated weekly sweep against `main` @ 432b8a9. Not started; no criterion is met and
nothing was ticked. The prerequisite action contract (`6gmshzw7we0m`) completed
2026-10-18, so the dependency gate has been clear since the day after this task was
created; the body never claimed it was blocked, so there is no prose drift.

- **Field set unchanged.** `editableFields` (`internal/tui/edit.go:55`) still offers
  description, priority, tags, effort, tier, plus `revisit_at` only while deferred.
  Neither `epic` nor `autonomy_level` is editable on an existing task. Gap verified.
- **Autonomy selector already exists.** Since 2026-10-21 (`2fd69c6`),
  `editEnumOptions` (`internal/tui/edit.go:95`) returns the bounded `1–5` choices for
  `autonomy_level`, shared with staged task creation (`internal/tui/task_create.go:81`).
  The autonomy half is mostly wiring an existing selector into the edit form.
- **Epic reassignment has no selected-epic seam.** `SetSelectedTaskFields`
  (`internal/core/service_task.go:774`) binds the *task* by identity, but an `epic`
  value goes through `prepareTaskFieldUpdates`, which resolves it as a human reference
  (`epicExists` / `canonicalEpic`, `:838–851`) from a separate `ReadEpics` before the
  guarded write. The selected-parent precedent for creation,
  `SelectedEpicTaskCreationStore` / `NewTaskForSelectedEpic`
  (`internal/core/selected_task_creation.go:23,46`, shipped 2026-10-20), revalidates the
  epic in the same guarded snapshot. Criterion 3's "add bounded core support" clause
  applies here. Recorded as a finding, not a scope change.
- Cited `internal/tui/edit.go` and `internal/core/service_task.go` exist; links verified
  accurate (2026-12-06).

## Progress Log

- 2026-10-25: automated weekly sweep — AC 2's field meanings already come from
  `domain.AuthoringFields` through `fieldDescs("task")` (`internal/tui/edit.go`), so no new
  descriptor array is needed; `SetSelectedTaskFields` / `SetSelectedEpicFields` are the
  selected-intent precedents for AC 3. The 2026-12-06 epic-reference finding above still
  applies to epic reassignment.
- 2026-12-06: automated weekly sweep — gate clear since 2026-10-18; the autonomy selector now exists for creation; epic reassignment still lacks a selected-epic write seam comparable to `NewTaskForSelectedEpic`.
