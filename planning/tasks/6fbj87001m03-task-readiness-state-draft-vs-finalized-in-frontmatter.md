---
status: ready-to-start
epic: 20-cli-ux-and-ergonomics
description: 'DRAFT: a readiness axis (draft/finalized) orthogonal to status, tied to an open-questions checklist, possibly gating promotion to in-progress'
effort: Unknown
tier: 3
priority: medium
autonomy_level: 3
tags: [planning-model, frontmatter, domain, draft]
created: "2026-06-12"
updated_at: "2026-11-29"
id: 6fbj87001m03
audited: "2026-11-29"
---
# Task readiness state (draft vs finalized) in frontmatter

> 🚧 **DRAFT — a sketch of an idea, not yet scoped.** Filed 2026-06-12 from
> the observation that four real draft tasks just had to improvise the
> mechanism (banner + `draft` tag + `DRAFT:` description prefix). This task
> is itself the kind of task it describes: it must not be picked up until
> its Open questions below are resolved. Self-demonstrating on purpose.

## Objective

Tasks have a lifecycle axis (`status` == directory) but no **definition
axis**: nothing distinguishes "fully specified, pick me up" from "sketch
with unresolved questions." Today that's improvised per-file. Make it a
first-class, tool-visible concept so:

- `task list` (and the TUI, and agents via `--json`) can tell ready work
  from drafts at a glance;
- a draft can't be started by accident — there is some gate between
  "questions open" and "in progress";
- the open-questions themselves are structured content the tool can count,
  not prose only a human notices.

## Design sketch (NOT decided — see Open questions)

- A `## Open questions` body section with checkboxes, machine-countable the
  way audit bodies already are (`auditstore.go` counts `#### H1.` headers
  and open `**Status:**` markers — content-derived state has precedent).
- Readiness is either a declared frontmatter field (`readiness: draft |
  finalized` or similar), derived purely from the unchecked-question count,
  or **declared + lint-checked against derived** — mirroring the existing
  status-vs-folder pattern (declared value, authoritative source, drift
  surfaced as ⚠ misfiled).
- A gate on promotion: `task start` (or next-up → in-progress generally)
  refuses — or warns — while questions are open / readiness is draft.

## Open questions

- [ ] **Field vs directory vs derived?** A new frontmatter field keeps
      status==directory sacred (a draft can still sit in next-up by
      priority). A `tasks/draft/` directory fits the invariant but conflates
      the two axes. Pure derivation needs no field but makes readiness
      invisible in raw frontmatter. Hybrid (declared + lint cross-check)
      matches the repo's existing declared-vs-folder pattern. Pick one.
- [ ] **Vocabulary:** `draft|finalized`? `draft|ready`? Is there a third
      state (e.g. `needs-review` between them)? Keep it minimal.
- [ ] **What exactly does the gate block?** `task start` only? Any move into
      in-progress? next-up → in-progress specifically (per the originating
      idea)? Hard error vs warning vs `--force` escape?
- [ ] **Exit code:** a readiness gate is the first REAL transition rule —
      D3 ([pending-decisions](../research/6fbj87001f35-pending-decisions.md)) retired exit code 12
      (invalid-transition) but left it *reserved*. Does this feature
      un-retire 12, or is it a plain validation failure (11)?
- [ ] **Is the open-questions count authoritative for the gate, or the
      readiness field?** (i.e. can a task be `finalized` with unchecked
      questions? Can it be `draft` with none?) Define the invariant lint
      enforces.
- [ ] **Section format:** exact heading + checkbox convention the counter
      recognizes (and tolerates absent — most tasks have no questions).
      Fenced code blocks must not count (the audit counter already solves
      this with fenceRe).
- [ ] **Tooling surface:** `task new --draft`; how readiness is changed
      (`task finalize`? `task set --readiness`? auto when the last box is
      ticked?); `task list` rendering (chip/glyph) and a `--ready`/
      `--drafts` filter; TUI display; `--json` field (minor schema bump);
      should agents get a default that EXCLUDES drafts from pickup lists?
- [ ] **Lint rules:** is a draft in next-up a lint warning (priority says
      "soon", readiness says "not defined")? Is an unresolved question in a
      completed task an error?
- [ ] **Migration:** the four existing draft tasks (banner + `draft` tag +
      `DRAFT:` prefix) move to the new mechanism; does the `draft` tag stay
      as a search convenience or go?
- [ ] **Registry impact:** new field joins `domain/fields.go` (known fields,
      maybe an enum like epic status) and the future
      [schema-command-for-agent-self-discovery](6fbj87003e4g-schema-command-for-agent-self-discovery.md) output.

## ⚠️ Conflicts to resolve before starting

- **D3 interaction** (exit 12 reserved — see Open questions): touching it
  reopens a same-day decision; do that explicitly, not incidentally.
- The four draft tasks already in flight use the improvised convention —
  whatever is built must subsume it, and their "de-draft" acceptance
  criteria should then reference the real mechanism.
- `status == directory` is a CLAUDE.md non-negotiable: any option that adds
  a readiness *directory* needs an architecture-level sign-off, not just a
  task decision.

## Acceptance criteria (draft)

- [ ] All Open questions above resolved and recorded (here or in a
      decisions doc); task de-drafted.
- [ ] Then: re-scope this task into an implementable spec with its own
      acceptance criteria.

## Related

- Epic [17-pm-go-cli](../epics/17-pm-go-cli.md) · [pending-decisions](../research/6fbj87001f35-pending-decisions.md) (D3) ·
  the four 2026-06-12 draft tasks (motivating instances) ·
  `internal/store/auditstore.go` (content-derived counting precedent) ·
  `internal/domain/fields.go` (field registry).

## Reassigned off the port (2026-06-21)

Moved out of epic 17 (the pm→tskflwctl port): this is a NEW planning-model idea, not
pm parity, so it must not gate closing the port. Kept alive here as a draft. Like
Projects/ADRs, it is really a planning-*model* change — a natural future candidate to
be proposed as an ADR rather than slipped in as a task.

## Sweep verification (2026-09-06)

Automated weekly sweep. This task is still a DRAFT and still correctly blocked on
its own Open questions — neither acceptance criterion is met, and nothing was
ticked. The `⚠️ Conflicts` and `Design sketch` sections are left intact below;
what follows records how the ground under two of their premises has shifted since
2026-06-12, so whoever de-drafts this does not re-derive a retired invariant.

### The `status == directory` premise has been retired

Two places in this task rest on it, and both now need re-reading:

- **`## ⚠️ Conflicts to resolve before starting`, bullet 3** — *"`status == directory`
  is a CLAUDE.md non-negotiable: any option that adds a readiness *directory* needs
  an architecture-level sign-off."* ADR-0003 §4 has since inverted this. Status is
  authoritative **in frontmatter**; tasks/audits/research/threads are stored flat and
  id-led (`tasks/<id>-<slug>.md`) with **no status directory at all**, and lifecycle
  verbs edit frontmatter in place without moving files. The `tasks/draft/` option in
  Open question 1 is therefore not merely "needs sign-off" — it now contradicts the
  accepted storage model outright, which arguably *simplifies* the decision rather
  than complicating it.
- **`## Design sketch`, bullet 2** — the proposed "declared + lint-checked against
  derived" shape is described as *"mirroring the existing status-vs-folder pattern
  (declared value, authoritative source, drift surfaced as ⚠ misfiled)."* There is no
  folder to mirror any more. The nearest surviving analogue is `lint`'s
  `StatusFellBack` (a missing/unrecognized frontmatter status is **flagged**, shown
  with `⚠` in `task list`/`show`, and never relocated). The hybrid shape may well
  still be right — but its precedent is now "declared value, lint flags what it can't
  recognise", not "declared vs directory".

I am deliberately **not** rescoping either section: which option this changes the
answer to is exactly the human decision the Open questions exist to hold.

### The motivating cohort has shrunk from four tasks to one

The DRAFT banner cites *"four real draft tasks [that] just had to improvise the
mechanism (banner + `draft` tag + `DRAFT:` description prefix)"*, and Open question
9 (Migration) plans to move them onto the new mechanism.

Today exactly **two** tasks in `planning/tasks/` carry the `draft` tag, and one of
them — `6fbj87003e4g-schema-command-for-agent-self-discovery` — was **completed
2026-06-16**. So the live cohort is this task and nothing else. The improvised
convention did not spread; it drained. That does not make the idea wrong, but it
removes the "four files are improvising" pressure that motivated it, and it makes
Open question 9 (does the `draft` tag stay?) nearly free to answer either way.

### Two smaller reference corrections

- **Open question 10 (Registry impact)** forward-references
  `schema-command-for-agent-self-discovery` as *"the future `schema` command
  output"*. That command **shipped** (task completed 2026-06-16). `tskflwctl schema`
  now prints a live Task field registry, so this is a concrete surface to design
  against rather than a hypothetical — and note the registry already lists fields
  like `audited` and `revisit_at`, i.e. adding `readiness` is a known, exercised path.
- **`## Design sketch`, bullet 1** cites *"`auditstore.go` counts `#### H1.` headers
  and open `**Status:**` markers"* and *"the audit counter already solves this with
  `fenceRe`"*. The precedent still exists but has moved: parsing now lives in
  `parseAuditWithFindings` (`internal/store/auditstore.go:205`), and there is no
  `fenceRe` in production source any more — unterminated-fence handling is enforced
  at the write boundary in `internal/store/body.go:47–55`. Re-read the precedent
  there before citing it.

### Housekeeping

`## Related` still points at *"Epic [17-pm-go-cli]"*, but frontmatter has said
`epic: 20-cli-ux-and-ergonomics` since the 2026-06-21 reassignment recorded at the
bottom of this file. Left as-is (the link is history, not a claim about the current
epic), but flagged so it is not mistaken for the live assignment.

## Progress Log

- 2026-09-06: automated weekly sweep — still correctly a draft; recorded that ADR-0003 retired the `status == directory` premise two sections depend on, that the four-draft cohort is down to this task alone, and that the `schema` command it forward-references has shipped.

- 2026-11-29: automated weekly sweep — still correctly a draft; refreshed the audit-parser line ref and noted ADR-0007's checkbox+suffix vocabulary as a precedent for Open question 6.

## Sweep verification (2026-11-29)

Automated weekly sweep. Still a DRAFT, still correctly gated on its own Open questions;
neither acceptance criterion is met and nothing was ticked. The 2026-09-06 sweep notes
above remain accurate, with these refreshes:

- **Audit-parser precedent moved again.** `parseAuditWithFindings` is now at
  `internal/store/auditstore.go:226` (was `:205`). The write-boundary unterminated-fence
  refusal is still in `internal/store/body.go` (`:48–56`). Verified accurate.
- **Draft cohort unchanged.** Only two files carry the `draft` tag — this task and the
  completed `6fbj87003e4g-schema-command-for-agent-self-discovery`. This task is still
  the only live draft.
- **`internal/domain/fields.go`** (Open question 10) still exists as the field registry.
- **New precedent for Open question 6 (Section format).** Accepted
  [ADR-0007](../adrs/0007-planning-state-vocabularies.md) (2026-08-25) now governs closed
  vocabularies inside a document *body* and how the tool writes them — decision 1 defines
  criterion state as a checkbox plus an optional `· **deferred|wontfix|tracked|n/a:**`
  suffix. An Open-questions checklist that the tool counts would be a new body
  vocabulary in exactly ADR-0007's territory, so whoever de-drafts this should decide
  whether open questions reuse that checkbox+suffix shape (e.g. a "decided" disposition)
  or need an ADR-0007 amendment. Not decided here.
- Today `task ac` enumerates only the two `## Acceptance criteria (draft)` boxes; the ten
  `## Open questions` checkboxes are not counted as criteria, which is consistent with
  the completed criterion-section shadowing repair (`6gpxh6ncaqpw`).
