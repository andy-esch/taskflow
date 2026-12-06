---
schema: 1
id: 6gmshzxvgagj
status: ready-to-start
epic: 18-tui-bubble-tea-interactive-planning-browser
description: Record an audit finding's disposition, with any required reason or destination task, from the TUI without the CLI or hand-editing managed sections.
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
# Manage audit finding dispositions from the TUI

## Objective

Let a human reviewing an audit record a finding disposition and any required reason or destination task without dropping to CLI or hand-editing managed sections.

## Scope

Expose structured finding selection and the existing canonical status/disposition operations. Keep finding prose authoring in the external editor and preserve the audit's managed candidate rows and settlement rules.

## Acceptance criteria

- [ ] Select a concrete finding and apply an existing valid disposition; show its code/title, current state and selected audit context.
- [ ] Collect required resolution/reason/destination-task inputs and route writes through existing core finding/settlement policy rather than raw Markdown manipulation.
- [ ] Tracked findings retain a verified destination task and managed candidate projection; partial errors and terminal-audit refusals are explicit.
- [ ] A refreshed/reordered or renamed finding/audit cannot redirect a pending action; bind the displayed child intent and originating Service and refuse stale targets.
- [ ] Updated audit progress/selection survives watching, and focused selected-target/validation tests, help/docs and normal gates pass.

## Design attention

Review the structured-child action contract with the design task. A finding code or array index alone may not prove the same displayed finding still exists.

## Out of scope

New finding grammar, audit policy redesign, automatic task creation, bulk settlement, or a full finding-body editor.

## Related

- [Authoring capability boundary and sequencing](../threads/6gmshnmnew7p-enable-routine-planning-and-workspace-management-in-the-tui.md).
- [Owning finding.go](../../internal/core/finding.go).
- [Owning detail.go](../../internal/tui/detail.go).

## Sweep verification (2026-12-06)

Automated weekly sweep against `main` @ 432b8a9. Not started; no criterion is met and
nothing was ticked. The gate has been clear since the prerequisite action contract
(`6gmshzw7we0m`) completed on 2026-10-18.

- **Finding writes are reference-only.** `SetFindingStatus(slug, code, …)` and
  `EditFinding(slug, code, …)` (`internal/core/finding.go:188,237`) address the audit by
  human reference and the finding by code. There is no selected-audit/selected-finding
  variant. The audit-level precedent is `MoveSelectedAudit(AuditMutationTarget, …)`
  (`internal/core/service_audit.go:131`), which the TUI already uses for audit
  lifecycle (`internal/tui/audit_action_test.go`). Criterion 4 still needs a bounded
  child-intent seam (audit ID plus the displayed finding's code and evidence).
- **The TUI detail re-parses findings in the adapter.** `internal/tui/detail.go:1756`
  calls `domain.ParseFindings(body)` directly. The ready-to-start
  `carry-parsed-audit-findings-and-near-misses-through-showaudit` task would hand the
  core-parsed findings to adapters. Doing that first, or together with this task, would
  let the disposition picker bind to the same parsed snapshot it displays.
- **The CLI receipt has a second read by label.** After `EditFinding`, `audit finding`
  re-reads with `ShowAudit(a.Slug)` (`internal/cli/audit.go:294`). This is the gap
  recorded in `6g77rn6hvmh8` (close the remaining audit body write-guard gaps). A TUI
  path should not copy that second read.
- Cited `finding.go` and `detail.go` exist; links verified accurate (2026-12-06).

## Progress Log

- 2026-12-06: automated weekly sweep — gate clear since 2026-10-18; finding writes still lack a selected-target seam; noted overlap with the ShowAudit parsed-findings task and the audit receipt gap.
