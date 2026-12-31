---
schema: 1
id: 6fkkz41cax80
status: next-up
epic: 26-frontmatter-schema-declared-validation-contract
description: Design-first ADR closing epic 26's policy questions so one declared field registry drives lint, schema guidance, and the --json contract.
effort: Unknown
tier: 3
priority: medium
autonomy_level: 3
tags: [validation, schema, adr]
created: "2026-07-07"
updated_at: "2026-12-27"
started_at: "2026-08-23"
audit_sources: [2026-09-07-arch-data-model-and-storage, 2026-09-20-weekly-task-sweep, 2026-10-12-arch-machine-contract, 2026-12-13-weekly-task-sweep, 2026-12-20-weekly-task-sweep, 2026-12-27-weekly-task-sweep]
audited: "2026-12-27"
---
# ADR — declared frontmatter-schema contract: close the policy questions

## Objective

Epic 26 is design-first: before any validator is written, close the open policy
questions so a *single declared field registry* can generate lint rules, `schema
<entity>` authoring guidance, and a frontmatter JSON-schema from one source of
truth (replacing today's triplicated, drift-prone split). Output: an ADR (the
next number after 0003/0004) recording the decisions, plus this epic's open
questions resolved or explicitly deferred.

## Survey — fill this out

Andy fills this in; the answers become the ADR. For each question: tick a box
with `[x]` (options are mutually exclusive unless it says *pick any*), and use
**Notes** for the "why", caveats, or a different answer. `*(current lean)*` marks
where epic 26's body already leans — override freely. `*(load-bearing)*` marks
the five the ADR must decide (Q1, Q2, Q4, Q6, Q8); the other seven may be
decided *or* explicitly parked with a reason. "Park" = `[x] Park` + a one-line why.

---

### Q1 — Per-status strictness matrix  *(load-bearing)*

How strict should archived/deprecated tasks be? Today active tasks get field
nags; archived get only the universal checks (misfiled / missing-id / missing-
frontmatter).

- [ ] Per-field classification: **required-always / required-for-active / optional** *(current lean)*
- [ ] Keep today's binary split (active = full nags, archived = universal only)
- [ ] Fully strict — every known field required regardless of status

Sub-question — is `created` **required-always** (it seeds a stable id) while
`tier`/`effort` stay active-only? &nbsp; [ ] yes &nbsp; [ ] no

> Coupling: epic 24 (status-in-frontmatter) reshapes this axis — coordinate before finalizing.

**Notes:**

---

### Q2 — Unknown / custom fields  *(load-bearing)*

Preserve-and-ignore (today) vs a closed registry vs a namespaced escape hatch.
Surgical edits currently rely on unknown fields surviving untouched.

- [ ] Preserve-and-ignore unknown fields (current behavior)
- [ ] Closed registry — flag any unrecognized field as a problem
- [ ] Namespaced escape hatch — unknown allowed only under `x-*`, others flagged
- [ ] Closed registry **plus** `x-*` escape hatch

Sub-question — is `deprecated_date` (vs recognized `deprecated_at`) an *unknown
field* or a *misspelled known field* (→ handled as an alias, Q3)? &nbsp; [ ] unknown &nbsp; [ ] misspelled-known

**Notes:** *(draft 2026-07-10 — boxes left for you)* `deprecated_date` reads as a
**misspelled known field** → handled as an alias (Q3), not a genuine unknown
field. Leaning Q2 → *closed registry + `x-*` escape hatch*: `x-*` is the
sanctioned preserve-and-ignore zone (forward-compat + human scratch), so a bare
unrecognized key *outside* `x-*` is suspicious-by-default (probably a typo). That
split also gives Q6 its cut: unknown-in-`x-*` → at most `info`; bare unrecognized
key → `warn`; only structural/identity violations → `error`.

---

### Q3 — Aliases & field migration

How to treat legacy field names under `--fix`.

- [ ] Leave alone — never rewrite
- [ ] Warn-only (lint flags, `--fix` does not touch)
- [ ] Auto-migrate under `--fix` — the *one* sanctioned semantic rewrite, bounded to a fixed alias table
- [ ] Park

**Notes (if auto-migrate: what bounds it?):** *(leaning auto-migrate, decided in
chat 2026-07-10 — box left for you)* Bound to a **fixed alias table** (seed:
`deprecated_date → deprecated_at`). This is the *one* sanctioned semantic rewrite;
it lives in `--fix` (and a future `migrate`), never in a general repairer — so
contract C holds. Framing worth recording: entities already have "tag numbers"
(task/audit opaque `id`, epic `NN`) that decouple identity from the renameable
slug, which is why entity renames are safe. Frontmatter **keys have no such tag
layer**, so a key rename is breaking — the alias table *is* the field-level
equivalent of that entity-id decoupling.

---

### Q4 — Where the schema lives & its relation to `schema --json-schema`  *(load-bearing)*

Two sub-decisions.

**(a) Source of truth:**
- [ ] Go structs + tags (code-declared) *(current lean)*
- [ ] Checked-in YAML/JSON descriptor
- [ ] Go-declared, with a descriptor generated as a build artifact

**(b) Frontmatter schema vs the existing envelope JSON-schema:**
- [ ] Two clearly-named schemas, kept separate (envelope stays; a *frontmatter* JSON-schema joins it)
- [ ] Unify into one
- [ ] Frontmatter schema only for lint/authoring; do not emit a JSON-schema for it

**Notes:**

---

### Q5 — Types & value vocabularies

Which fields get constrained, and how. Fill the ones you have an opinion on.

| field | constraint |
|---|---|
| `priority` | [ ] closed enum → values: `__________` &nbsp; [ ] freeform |
| `tier` | [ ] int range `1`–`5` &nbsp; [ ] other: `______` |
| dates (`created`, `*_at`, …) | [ ] pattern `YYYY-MM-DD` (confirm) |
| `effort` | [ ] freeform, keep as-is &nbsp; [ ] constrain → how: `__________` |
| `tags` | [ ] freeform &nbsp; [ ] conventions: `__________` |

- [ ] Park the whole question (types come with the validator, not this ADR)

**Notes:**

---

### Q6 — Severity levels  *(load-bearing)*

Does lint grow beyond binary valid/invalid? Adding severities touches the
`--json` contract and exit-code mapping.

- [ ] Add `error | warn | info` *(current lean — unknown-field / alias / freeform-effort feel like warnings)*
- [ ] Keep binary (valid / invalid)

If adding severities — which land as **warn** (not hard failure)? *(pick any)*
- [ ] unknown field &nbsp; [ ] nonstandard alias &nbsp; [ ] freeform `effort` &nbsp; [ ] other: `______`

**Notes (exit-code / `--json` impact):**

---

### Q7 — Cross-field / referential rules

Are these part of "the schema" or a separate pass?

- [ ] Part of the declared schema
- [ ] A separate validation pass
- [ ] Park (out of scope for this ADR)

Which rules are in scope now? *(pick any)*
- [ ] `epic` exists &nbsp; [ ] pointer validity (`superseded_by` / `parent_task`) &nbsp; [ ] `related_tasks` resolvable &nbsp; [ ] `blocks` symmetry &nbsp; [ ] date ordering (`created ≤ completed_at`) &nbsp; [ ] stable-ID uniqueness scope

**Notes:** The 2026-09-07 architecture audit found that user-facing diagnostics and
`docs/ARCHITECTURE.md` claim stable IDs are globally unique while implementation only enforces the
task↔Thread pair. This ADR must decide whether uniqueness is per kind or planning-space-wide before
adding more first-class nouns. If global, declare one union-wide create/lint rule rather than more
pairwise checks; if per-kind, remove the misleading global claims and the special cross-kind guard.

---

### Q8 — Backward-compatibility / rollout  *(load-bearing)*

Turning on strict always-validation lights up real existing debt (we just saw
nine such files in desirelines-planning).

- [ ] Grandfather by date (files before cutoff exempt)
- [ ] Opt-in `lint --strict`; lenient default
- [ ] One-time `--fix`-then-enforce migration
- [ ] Strict-by-default immediately

**Notes:**

---

### Q9 — Entity coverage & sharing

- [ ] One engine, per-entity schemas over a shared core (tasks/epics/audits) *(current lean)*
- [ ] Separate schema per entity

Build on the existing `schema: 1` field as the version handle? &nbsp; [ ] yes &nbsp; [ ] no

**Notes:**

---

### Q10 — Schema versioning & evolution

How a repo declares which schema version it targets; how the schema evolves
without breaking older repos.

- [ ] Reuse the `schema:` frontmatter field as the version handle
- [ ] New dedicated field: `__________`
- [ ] Tied to the `tskflwctl` binary version (no per-repo declaration)
- [ ] Park for a later ADR

Relation to the envelope `schema_version`: distinct handles — `schema:` versions
the **on-disk file shape**, `schema_version` versions the **`--json` output
contract**; neither drives the other (already true in `layout.go`).

**Notes:** *(draft 2026-07-10)* **Park the migration framework** — YAGNI at
`schema: 1` (never bumped); the first breaking change is a one-off transform, not
a registry. Keep `schema:` **coarse** (bump only on a true reshape). Read-tolerance
is *already free*: the loader ignores `schema:` today, so old / `schema: 2` /
no-`schema:` files all read now — preserve that (on an unknown-higher version,
degrade + warn, never hard-fail).

> **Schema change rules (fold into the ADR body):** (1) add fields freely, never
> bump `schema:`; (2) rename = alias-table entry + bounded `--fix`, never in
> place; (3) a type/semantic change of an existing key is a *new* field (or, if
> unavoidable, a `schema:` bump with reader branching); (4) retired field names
> are tombstoned and never reused — the enforced epic-NN duplicate guard already
> *is* this rule, at the entity level. This change-discipline, not a "perfect"
> schema, is the futureproofing.

The park applies only while no real schema bump exists. ADR-0003 §6's throwaway-script decision was
specific to the 2026-07 flat-layout cutover, not a general migration policy. When the first durable
schema bump is proposed, this ADR must define dry-run, idempotency, partial-failure recovery, and
Git-native rollback, and amend ADR-0003 so the old one-off wording cannot be mistaken for current
policy.

---

### Q11 — Authoring UX downstream

- [ ] Generate `schema task` output **and** `task new` scaffolding from the declared schema, so guidance can't drift from enforcement *(current lean)*
- [ ] Keep them hand-maintained for now
- [ ] Park

Should the loud "missing frontmatter" message point at generated valid-shape
content? &nbsp; [ ] yes &nbsp; [ ] no

**Notes:**

---

### Q12 — External planning repos (epic 23)

Can a downstream impl/planning repo extend or override the schema?

- [ ] Schema fixed by `tskflwctl` version — no override
- [ ] Downstream repos may extend (add custom fields / statuses)
- [ ] Park until epic 23 matures

**Notes:**

---

### C — Contract check (confirm, don't re-open)

The "**fail loud on invalid frontmatter, describe the valid shape, auto-fix only
safe/unambiguous cases**" contract is preserved; `--fix` does **not** become a
general repairer. &nbsp; [ ] confirmed

**Notes (any exception, e.g. the Q3 alias case):**

---

### D — Carveout amendment fold-in

Fold the settled ADR-0003 entity-carveout amendment (filename-shape classifier,
stray files as `FileProblem`s, the `meta/` folder) into this epic's "valid
entity" formalization as settled input. &nbsp; [ ] yes &nbsp; [ ] revisit

**Notes:**

---

### E — ADR number & logistics

Next number after 0003 / 0004 → **ADR-0005**. &nbsp; [ ] confirm &nbsp; [ ] other: `______`

**Anything else / global overrides:**

---

## Acceptance criteria

- [ ] ADR drafted covering the load-bearing questions: per-status strictness
      matrix (Q1), unknown/custom-field policy (Q2), where the schema lives and
      its relation to `schema --json-schema` (Q4), severity levels (Q6), and
      backward-compat/rollout (Q8).
- [ ] Each of epic 26's 12 open questions is either decided or explicitly parked
      with a reason.
- [ ] The "fail loud, don't over-fix" contract is preserved (non-goal: turning
      `--fix` into a general repairer).
- [ ] The ADR-0003 carveout amendment (what makes a file an entity) is folded in.

## Out of scope

- Implementing the field registry / validator (a follow-on task once decided).
- A runtime/plugin schema language — start code-declared and fixed.

## Related

- Epic [26-frontmatter-schema-declared-validation-contract](../epics/26-frontmatter-schema-declared-validation-contract.md) — the 12 open questions live in its body.
- Prior art: `domain.LintTask`, `domain.MissingIDIssue`, `store.parseTask`'s loud
  missing-frontmatter failure, `schema --json-schema`.

Audit [2026-09-21 architecture: failure and recovery](../audits/6gc7jd9aq1q9-2026-09-21-arch-failure-and-recovery.md)
adds a policy input adjacent to Q6 and Q11: reportable lint defects currently have no stable machine
kind or declared repair applicability. This ADR must either define that closed diagnostic vocabulary
or explicitly assign an ADR-0007 amendment before implementation of
[stable lint kinds and repair applicability](6gcqz5b0j0dg-give-lint-diagnostics-stable-kinds-and-repair-applicability.md).

Reinforced by audit 2026-09-07-arch-data-model-and-storage: M3 (Q9 input) — three entity kinds declare known fields in three shapes: task a typed table (domain/fields.go:24), epic a hand-written map literal plus a hardcoded list predicate (domain/epic.go:106,130), research derived from the entity Descriptor (domain/research.go:81). Audit and Thread have none, correctly (no `set` verb). Also: the audit proposes adding stable-id uniqueness to Q7's candidate referential-rule list — see finding M1.

## Sweep verification (2026-09-20)

Automated weekly sweep re-read this survey against `internal/domain` and
`planning/adrs/` at `934e1cf`. The survey itself is untouched — every box is
still Andy's to tick. Two annotations only.

**§E is stale — ADR-0005 is taken.** When this task was written, 0003 and 0004
were the highest numbers on disk. Since then `planning/adrs/` has gained
0005-home-config-and-the-space-registry, 0006-adopt-threads-as-task-dags,
0007-planning-state-vocabularies, and
0008-use-monotonic-revisions-for-the-json-machine-contract.

> **Lean:** the next free ADR number is **0009**, not 0005. §E's "confirm" box
> should be read as confirming *the next free number*, not the literal 0005.
> Note that downstream tasks already cite "ADR-0005" meaning *this* ADR — see
> the alias-lint task `6fmvcgpkyh3e`, which is "gated on ADR-0005" four times.
> Whichever number is chosen, those references need updating with it.

**Q10's envelope half is now settled by ADR-0008.** Q10 records that `schema:`
versions the on-disk file shape while `schema_version` versions the `--json`
contract, "neither drives the other". ADR-0008 (accepted 2026-09-15) has since
made `schema_version` an explicit monotonic machine-contract revision with a
per-revision ADDITIVE / NOT ADDITIVE declaration. That confirms the distinctness
Q10 asserts and removes the envelope side from this ADR's scope; the `schema:`
side — and the park decision — remain open exactly as drafted.

**Prior-art citations — all verified accurate (2026-09-20):**

- `domain.LintTask` → `internal/domain/lint.go:87`
- `domain.MissingIDIssue` → `internal/domain/lint.go:161`
- `store.parseTask` → `internal/store/fsstore.go:296`
- M3's three-shape divergence (Q9 input) still holds: task a typed table
  (`internal/domain/fields.go:24`), epic a hand-written map literal plus a
  hardcoded predicate (`internal/domain/epic.go:106`, `:130`), research derived
  from the entity `Descriptor` (`internal/domain/research.go:81`).

## Progress Log

- 2026-09-22: architecture audit M2 added a policy input for stable diagnostic kinds and explicit
  repair applicability; the implementation task is sequenced behind this ADR rather than deciding the
  vocabulary in code.
- 2026-09-20: automated weekly sweep — survey untouched; flagged that §E's "ADR-0005" number is now taken (next free is 0009) and that ADR-0008 settles Q10's envelope half; all prior-art citations re-verified.

Cross-referenced (PARTIAL, not a handoff) by audit 2026-10-12-arch-machine-contract: H1. That finding concerns the *wire* JSON Schema, which ADR-0008 §2 holds separate from the on-disk `schema:` key this task governs — so H1 stays open. The overlap is the source of truth: if this ADR lands one declared registry, it is the natural origin for the `x-taskflow-vocabulary` annotations H1 proposes, and Q2 (unknown/custom fields) is the same question H1 asks about unknown vocabulary *values*.

## Sweep verification (2026-12-13)

Automated weekly sweep re-read this survey against `internal/domain`, `internal/store` and
`planning/adrs/` at `d541154`. The survey is untouched — every box is still Andy's to tick.

**§E lean still holds.** `planning/adrs/` still ends at 0008; the next free number remains
**0009**. The downstream "ADR-0005" references in `6fmvcgpkyh3e` are still unrenumbered.

**Prior-art citations re-anchored (2026-12-13)** — symbols unchanged, line numbers drifted:

- `domain.LintTask` → `internal/domain/lint.go:87` — verified accurate.
- `domain.MissingIDIssue` → `internal/domain/lint.go:160` (was `:161`).
- `store.parseTask` → `internal/store/fsstore.go:399` (was `:296`).
- Q9/M3 three-shape divergence still holds: task typed table `internal/domain/fields.go:24`
  (verified accurate); epic map literal `knownEpicFields` at `internal/domain/epic.go:105`
  and the hardcoded list predicate `IsEpicListField` at `:129` (were `:106`/`:130`); research
  derived from the Descriptor via `knownResearchFields` at `internal/domain/research.go:65`
  (was `:81`).

**Graph position.** `gate: clear`, `role: queued`, eligible. Two tasks now hold hard
`depends_on` edges on this ADR — `6g7f0tqgftg3` (enforce reserved document schema versions)
and `6gcqz5b0j0dg` (stable lint kinds) — so closing it unblocks real work. The alias-lint
task `6fmvcgpkyh3e` is gated on it in prose only (no edge); surfaced in the sweep PR, edge
left untouched.

- 2026-12-13: automated weekly sweep — survey untouched; ADR 0009 lean still holds; re-anchored three drifted prior-art line refs; noted two hard dependents now wait on this ADR.
- 2026-12-20: automated weekly sweep — Q7: the "globally unique" claim is gone from
  `docs/ARCHITECTURE.md` and the guides under `docs/architecture/`, but the user-facing
  diagnostic still makes it (`internal/core/lint_source.go:25`). The per-kind vs space-wide
  decision is still open, with one misleading surface rather than two.
- 2026-12-27: automated weekly sweep — survey still untouched (every box still unticked); prior-art line drift re-pointed; an `advisory` lint severity shipped after the last sweep, so Q6's "keep binary" option no longer describes current behaviour.
  - **Prior-art references (verified 2026-12-27):** `domain.LintTask` still `internal/domain/lint.go:87`; `domain.MissingIDIssue` `:161` → `:160`; `store.parseTask` `internal/store/fsstore.go:296` → `:399`. M3's three-shape divergence (Q9 input) still holds, with drift: task `taskFields` typed table `internal/domain/fields.go:24`; epic `knownEpicFields` map `internal/domain/epic.go:106` → `:105` and `IsEpicListField` predicate `:130` → `:129`; research `knownResearchFields`, built from the Descriptor, `internal/domain/research.go:81` → `:65`.
  - **Q6 framing shift.** `domain.IssueSeverity` / `IssueAdvisory` (`internal/domain/lint.go:30-47`) landed around 2026-10-11: one non-blocking `advisory` level, omitted for ordinary errors to keep the wire shape. Core emits it for legacy `depends_on` guidance (`internal/core/service.go:1026`), and `internal/wire/wire.go:214` documents `severity: "advisory"` in the machine contract. Lint is therefore no longer strictly binary. **Lean:** Q6 is really "extend the existing optional severity field (e.g. add `warn`/`info`) or stop at `advisory`", not "binary vs three levels". Box left unticked.
  - **§E unchanged:** the highest number in `planning/adrs/` is still 0008, so the next free number is still **0009** (see the 2026-09-20 note).
  - **Graph:** `gate: clear`, `eligible: true`, `role: queued`. Two tasks are `gate: blocked` on this one: `enforce-reserved-document-schema-versions-across-entity-writers` and `give-lint-diagnostics-stable-kinds-and-repair-applicability`. The alias-lint task `6fmvcgpkyh3e` calls itself gated on this ADR but has no `depends_on` edge.
  - **Lifecycle oddity:** frontmatter has `started_at: "2026-08-23"` while `status` is `next-up`, so the task was started and later moved back. Not changed here.
