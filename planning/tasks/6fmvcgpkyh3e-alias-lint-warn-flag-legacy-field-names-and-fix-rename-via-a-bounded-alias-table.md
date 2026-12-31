---
schema: 1
id: 6fmvcgpkyh3e
status: ready-to-start
epic: 26-frontmatter-schema-declared-validation-contract
description: Flag legacy frontmatter keys (e.g. deprecated_date) in lint and rename them under --fix from a frozen alias table; needs a raw-keys lint path.
effort: Unknown
tier: 3
priority: medium
autonomy_level: 3
tags: [lint, schema, frontmatter, core]
created: "2026-07-10"
updated_at: "2026-12-27"
audited: "2026-12-27"
audit_sources: [2026-09-20-weekly-task-sweep, 2026-12-13-weekly-task-sweep, 2026-12-20-weekly-task-sweep, 2026-12-27-weekly-task-sweep]
---
# Alias lint-warn: flag legacy field names + `--fix` rename via a bounded alias table

Implements epic 26's **Q3** decision (auto-migrate legacy field names under
`--fix`, bounded to a fixed alias table) and the **Q2** "misspelled known field"
path. Gated on ADR-0005 ratifying the two foundations below.

## The gap (researched 2026-07-10)

A legacy/misspelled key like `deprecated_date` (vs recognized `deprecated_at`)
today **sails through lint silently**: it's preserved in the file text but dropped
on unmarshal, and the reader uses `deprecated_at` — so the value is effectively
ignored with no signal. `KnownTaskField` exists (`internal/domain/fields.go`) and
`task set --set` already rejects unknown keys, but `lint` has no equivalent guard.

## Why it's a real (small) feature, not a bolt-on

`Service.Lint` (`internal/core/service.go:216`) operates on parsed `Task`/`Epic`
**structs**, which have already dropped unknown keys. So there is **no current
path that surfaces raw frontmatter keys to the reporter** — only the `--fix` text
walk (`fixFrontmatterText`, `internal/store/fix.go`) sees them. Flagging an alias
needs a new "raw keys → lint" path, which is the **same foundation every future
epic-26 field check needs** — so build it once, deliberately, not bolted on.

## Proposed change

1. **Alias table (domain).** Add `fieldAliases map[string]string` beside
   `taskFields` in `internal/domain/fields.go` (seed: `deprecated_date →
   deprecated_at`) + an `AliasFor(key) (canonical string, ok bool)` accessor.
   Frozen/append-only, like the field registry.
2. **Raw-key surfacing (the foundation).** Give lint access to each file's raw
   top-level frontmatter keys. Two candidate shapes — pick in review:
   - carry a `RawKeys []string` (or an `Unknown`/alias slice) off the store read
     alongside the parsed struct, or
   - a store-side scan that returns alias findings as `FileProblem`s (an alias is
     a file-level defect; `FileProblem` is the existing vehicle).
3. **Detect (domain).** `AliasIssues(rawKeys []string) []Issue` → "legacy field
   `deprecated_date` — use `deprecated_at` (`lint --fix` renames it)". Wire into
   `Service.Lint`; coordinate with the audit-lint roster task (`6fm8p1cj11qf`) so
   audits get it too.
4. **Repair (`--fix`).** Rename alias keys at the text level in `fixFrontmatterText`
   (it already iterates raw `key: value` lines) — a bounded key rewrite that
   preserves value, comments, and key order. Only for keys in the alias table.

## Severity — sidestep Q6

Ride the **existing binary lint** as a *fixable issue* (same class as
`MissingIDIssue`/`IDDriftIssue`: hard-but-`--fix`-repairs), so this lands without
waiting on Q6's `error|warn|info` decision. If Q6 later adds a `warn` tier, demote
then. (A silently-ignored field is arguably a real defect, so fixable-error is
defensible now.)

## Acceptance criteria

- [ ] `tskflwctl lint` flags a task/audit whose frontmatter carries a known alias
      key (e.g. `deprecated_date`), naming the canonical field.
- [ ] `lint --fix` renames the alias to its canonical key, preserving value,
      comments, and key order; idempotent on a second run.
- [ ] `lint --json` includes the alias finding.
- [ ] The alias table is a single frozen source of truth in `domain/fields.go`.
- [ ] Tests: a file with an alias is flagged, `--fix` repairs it, and a file with
      only canonical keys is untouched.

## Out of scope / deferred

- General unknown-field policy (closed registry vs `x-*` escape hatch) — that's
  Q2, decided in ADR-0005; this task only handles keys **in the alias table**.
- A `migrate` verb / migration framework — parked (ADR-0005 Q10, YAGNI at
  `schema: 1`).

## Related

- Epic [26-frontmatter-schema-declared-validation-contract](../epics/26-frontmatter-schema-declared-validation-contract.md) — Q2/Q3 own this; gated on ADR-0005.
- ADR survey task `6fkkz41cax80` — Q3 (auto-migrate, bounded) / Q2 (misspelled-known → alias) notes.
- Audit-lint roster task `6fm8p1cj11qf` — share the raw-key path so audits get alias checks too.
- Prior art: `KnownTaskField` / `taskFields` (`domain/fields.go`), `fixFrontmatterText` (`store/fix.go`), `Service.Lint` (`core/service.go:216`).

## Sweep verification (2026-09-20)

Automated weekly sweep re-read this task against `internal/domain`,
`internal/core`, and `internal/store` at `934e1cf`. The gap is still real and the
proposed change still fits; three references have drifted.

**The gap is unchanged — verified accurate.** No alias machinery exists anywhere
in production code: `grep` for `fieldAliases`, `AliasFor`, `AliasIssues`, and
`deprecated_date` across `internal/**/*.go` (excluding tests) returns nothing. A
legacy key still sails through lint silently.

**`Service.Lint` has moved: `internal/core/service.go:216` →
`internal/core/service.go:450`.** The premise still holds — it reads
`ListTasksWithBodies()` and `ListEpics()` and works on parsed structs, so raw
frontmatter keys are still not reachable from the reporter. Its doc comment now
reads "validates task, epic, research, and Thread documents", i.e. the roster is
wider than when this task was written, which makes the shared raw-key path worth
*more*, not less.

**The audit-lint roster task has landed.** `6fm8p1cj11qf-fold-audits-into-the-top-level-lint-command`
is now `completed`, so step 3's "coordinate with the audit-lint roster task so
audits get it too" is no longer a coordination problem — audits are already
inside the unified `lint` roster. The raw-key foundation should be built so the
already-unified roster picks alias findings up for every kind it covers, rather
than for tasks first. Note `Service.LintAudits` (`internal/core/finding.go:330`)
still exists alongside it as the audit-scoped entry point.

**`fixFrontmatterText` verified accurate**, now at `internal/store/fix.go:324`;
it still walks raw `key: value` lines, so step 4's bounded text-level rename
remains the right locus.

**The ADR-0005 gate is a naming collision.** This task is "gated on ADR-0005"
and cites "ADR-0005 Q2/Q3/Q10" in four places, meaning the *frontmatter-schema
policy ADR* — but `planning/adrs/0005-home-config-and-the-space-registry.md` is
an unrelated accepted ADR, and 0006/0007/0008 are taken too. The gating ADR is
still unwritten; it lives in task `6fkkz41cax80`, where §E's number now needs to
be re-picked (next free: 0009).

> **Lean:** read every "ADR-0005" in this task as "the frontmatter-schema
> policy ADR (`6fkkz41cax80`)" and renumber both tasks together once §E is
> confirmed. Left unedited here deliberately — the number is that task's
> decision, not this sweep's.

## Progress Log

- 2026-09-20: automated weekly sweep — gap re-confirmed (no alias code exists); Service.Lint reference corrected 216→450; audit-lint roster task now completed, so the raw-key path should serve the already-unified roster; flagged the ADR-0005 number collision.

## Sweep verification (2026-12-13)

Automated weekly sweep re-read this task against `internal/domain`, `internal/core` and
`internal/store` at `d541154`. **The gap is still real**: `grep` for `fieldAliases`,
`AliasFor`, `AliasIssues` and `deprecated_date` across non-test `internal/**/*.go` returns
nothing.

> **Update 2026-12-13 — `Service.Lint` moved and now has a dedicated read port.**
> `Service.Lint` is at `internal/core/service.go:711` (was `:450`; originally `:216`). It no
> longer calls `ListTasksWithBodies()` / `ListEpics()` directly: it reads through a
> lint-specific port, `ReadLintTasks()` / `ReadLintEpics()` (`internal/core/lint_source.go:18`,
> adapted in `internal/store/lintsource.go:12`), returning `LoadedRecord[TaskWithBody]`
> (`internal/core/store.go:358`: parsed `Task` + `Body`, no raw keys). The premise still
> holds — raw frontmatter keys are not reachable from the reporter — but that lint-only port
> is now the obvious seam for proposed-change option 1 (carry `RawKeys` off the store read)
> without widening the general task-read port. Doc comment now also lists audits in the
> roster.

**Other refs re-anchored (2026-12-13):** `Service.LintAudits` → `internal/core/finding.go:356`
(was `:330`); `fixFrontmatterText` → `internal/store/fix.go:373` (was `:324`, still a raw
`key: value` text walk); `KnownTaskField` → `internal/domain/fields.go:83`.

**Graph note.** This task says "gated on ADR-0005" (i.e. the frontmatter-schema ADR
`6fkkz41cax80`) but carries no `depends_on` edge, so the graph reports `gate: clear`,
`role: candidate`, eligible, and it appears in `task list --unblocked`. Surfaced in the sweep
PR as a possible missing edge; `depends_on` left untouched.

- 2026-12-13: automated weekly sweep — gap re-confirmed; Service.Lint now at service.go:711 behind a dedicated ReadLintTasks port (natural raw-key seam); refs re-anchored; prose-only ADR gate flagged as a possible missing depends_on edge.
- 2026-12-20: automated weekly sweep — gap re-confirmed. The missing `depends_on` edge needs
  a human decision: add it with `task depend add`, or state that the "sidestep Q6" approach
  makes the ADR gate advisory.
- 2026-12-27: automated weekly sweep — gap re-confirmed (still no alias code); three references re-pointed; an `advisory` lint severity now exists, which changes the "sidestep Q6" reasoning; the prose gate on the schema ADR has no matching `depends_on` edge, so the graph reports this task as startable.
  - **Gap unchanged (verified 2026-12-27):** `grep` for `fieldAliases`, `AliasFor`, `AliasIssues`, `deprecated_date` across non-test `internal/**/*.go` returns nothing.
  - **Reference drift:** `Service.Lint` `internal/core/service.go:450` → `:711` (still works on parsed structs; no raw-key path); `Service.LintAudits` `internal/core/finding.go:330` → `:356`; `fixFrontmatterText` `internal/store/fix.go:324` → `:373` (still walks raw `key: value` lines). `KnownTaskField` is at `internal/domain/fields.go:83`.
  - **"Severity — sidestep Q6" is partly overtaken.** Since ~2026-10-11, `domain.Issue` has an optional `Severity` with one value, `IssueAdvisory` (`internal/domain/lint.go:30-47`; `Blocking()` returns false for it). Core uses it for legacy `depends_on` migration guidance (`internal/core/service.go:1026`), and the wire contract documents `severity: "advisory"` (`internal/wire/wire.go:214`). **Lean:** an alias finding is non-blocking migration guidance, so it could ride the existing advisory tier instead of being a fixable *error*. The choice still belongs to the schema ADR (`6fkkz41cax80`, Q6), so the Severity section is left as written.
  - **Graph vs prose:** this body says "Gated on ADR-0005" (meaning the schema-policy ADR task `6fkkz41cax80`) four times, but `depends_on` is empty. `task blockers` reports `role: candidate`, `gate: clear`, `eligible: true`, and the task appears in `task list --unblocked`. Either the edge is missing or the gate is advisory only — raised in the sweep PR, not changed here.
