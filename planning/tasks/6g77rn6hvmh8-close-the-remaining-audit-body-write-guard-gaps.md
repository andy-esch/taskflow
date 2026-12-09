---
schema: 1
id: 6g77rn6hvmh8
status: next-up
epic: 20-cli-ux-and-ergonomics
description: audit new --body bypasses the near-miss guard entirely, and EditAudit discards a frontmatter-split error so it can refuse drift it did not introduce.
effort: 2-3 hours
tier: 3
priority: medium
autonomy_level: 3
tags: [audit, store, robustness]
created: "2026-09-05"
depends_on: [6ghht05bzxkk]
updated_at: "2026-12-06"
audited: "2026-12-06"
audit_sources: [2026-12-06-weekly-task-sweep]
---

# Close the remaining audit body write-guard gaps

## Objective

<why / what — one short paragraph>

## Acceptance criteria

- [ ] <observable outcome>

## Out of scope

- <explicitly excluded>

## Related

- Epic [20-cli-ux-and-ergonomics](../epics/20-cli-ux-and-ergonomics.md)

## Adjacent source-identity check for the scope pass (2026-10-08)

When scoping whole-file edit guards, also examine the CLI's post-edit lint route:
`newAuditEditCmd` currently receives a domain-only `EditAudit` result, calls
`LintAudits` with the original selector, and prints `audit lint <display-slug>`.
The source-backed diagnostics principle applies here too; duplicate slugs or an
ID-shadowing slug can make advice ambiguous or address a different audit. Do not
substitute a frontmatter-declared ID or re-resolve a display label after committing
an edit; decide what source evidence the edit receipt must retain.

This is a pre-existing whole-file-edit receipt/diagnostics gap, not part of the
new incomplete-evidence read and lifecycle fix. Its demonstrated selector hazard
is recorded in [the Codex identity review](../audits/6ghhwe5kzj01-2026-10-07-audit-incomplete-evidence-implementation-codex.md).

## Parsed-settlement boundary for the scope pass (2026-10-09)

[The settlement-policy task](6ghht05bzxkk-align-audit-lifecycle-and-finding-writes-with-parsed-settlement-policy.md)
guards lifecycle verbs and structured finding status writes, not arbitrary body
authoring. `AppendAuditBody` and whole-file `EditAudit` can still introduce parsed
nonterminal findings in a non-open audit; ordinary lint now reports those states.
The fresh CLI confirmed the append route in a disposable space: close an empty
audit, append a canonical in-progress finding, then `audit lint` reports the
closed-bucket defect (exit 11). Review supplied creation bodies separately for the
existing near-miss gap: CLI audit creation always chooses the open bucket.
Include these routes in this task's scope pass rather
than claiming the structured guard is universal. Preserve repairs to existing
defects, explicit reopen, surgical unknown-field preservation, and CAS revalidation;
decide a baseline-aware body-write policy before blocking every edit of a damaged
audit. This work follows the settlement-policy task, so it reuses its vocabulary
instead of implementing a second disposition rule.

## Structured finding receipt scope check (2026-10-09)

The same receipt/source boundary also affects `newAuditFindingCmd`: after the
guarded `EditFinding` returns, it calls `ShowAudit(a.Slug)` to obtain the response
body. This is a second read by display label, not the source/proposed body that
was protected by the transform. A fresh-binary disposable probe confirmed that
`audit finding <source-ID> H1 --note ... --dry-run --json` returns the old stored
body, while its audit metadata describes the proposed edit. Slug/ID collisions
can also redirect that second read; examine the mutation receipt's declared ID
versus authoritative source ID alongside the whole-file-edit route above.

Scope coherent preview/applied receipts and source-backed followup diagnostics
together, without granting a new read authority after a successful guarded write.
Pin preview body/count agreement, source drift and hostile selectors, plus
concurrent changes between commit and rendering. This is a pre-existing receipt
gap, not a bypass of the new settlement decision. Safe note rendering itself is
fixed in [the settlement-policy review](../audits/6gj5ct38xq4t-2026-10-09-audit-parsed-settlement-implementation-codex.md).

## Sweep verification (2026-12-06)

Automated weekly sweep against `main` @ 432b8a9. This task is `next-up`, but its
`## Objective` and `## Acceptance criteria` are still the unfilled template placeholders
(`<why / what — one short paragraph>`, `- [ ] <observable outcome>`). Nothing was
ticked, and the placeholders were left alone because writing the criteria would set
scope. A human should run the scope pass before anyone picks this up. Every gap the
description and the 2026-10-08/09 notes record still reproduces in code:

- **`audit new --body` skips the near-miss guard.** `Service.NewAudit`
  (`internal/core/service_audit.go:24`) passes a supplied body straight to
  `FS.CreateAudit` (`internal/store/create.go:324`). `NearMissWriteError` is applied only
  on append (`internal/store/body.go:124`) and whole-file edit
  (`internal/store/edit.go:320`). Verified.
- **EditAudit still discards the original split error.** `FS.EditAudit`
  (`internal/store/edit.go:288`) does `_, origBody, _ := splitFrontmatterStrict(orig)`
  (`:304`). If the stored file does not split, `origBody` is empty and every existing
  near-miss header counts as "introduced", so the edit is refused for drift it did not
  introduce. Verified.
- **The post-edit lint route is still label-addressed.** The edit command calls
  `LintAudits(slug)` with the original selector (`internal/cli/audit.go:673`). Verified.
- **The `audit finding` receipt still does a second read by label.** After the guarded
  `EditFinding`, it calls `ShowAudit(a.Slug)` (`internal/cli/audit.go:294`). Verified.
- The gate has been clear since the settlement-policy prerequisite (`6ghht05bzxkk`)
  completed on 2026-10-09.

## Progress Log

- 2026-12-06: automated weekly sweep — all four recorded gaps still reproduce in code; the Objective and acceptance criteria are still template placeholders on a next-up task, so a human scope pass is needed.
