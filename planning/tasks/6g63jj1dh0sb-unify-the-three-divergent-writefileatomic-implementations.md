---
schema: 1
id: 6g63jj1dh0sb
status: ready-to-start
epic: 21-code-quality-architecture-hardening
description: store/config/userconfig each define writeFileAtomic with different durability and symlink guarantees; unify behind a foundations package
effort: 1-2 days
tier: 2
priority: medium
autonomy_level: 3
tags: [store, config, architecture, robustness]
created: "2026-09-02"
updated_at: "2026-11-22"
audit_sources: [planning/audits/6g6qvrj15x97-2026-09-04-concurrency-and-atomicity.md, 2026-09-06-weekly-task-sweep, 2026-11-22-weekly-task-sweep]
audited: "2026-11-22"
---
# Unify the three divergent writeFileAtomic implementations

## Objective

Three packages define an unexported `writeFileAtomic` with the same name and
**different guarantees**:

| | temp + rename | file fsync | directory fsync | symlink-preserving |
| --- | --- | --- | --- | --- |
| `store/atomic.go` | yes | yes | **yes** (`syncDir`) | **no** (`os.Stat`) |
| `config/config.go` | yes | yes | **no** | **yes** (`Lstat` + `EvalSymlinks`) |
| `userconfig/paths.go` | yes | yes | **no** | **yes** |

`config/atomicWriteDestination` and `userconfig/atomicWriteDestination` are
additionally byte-identical apart from error wrapping: `config` wraps with the
offending path, `userconfig` returns the bare error and loses it.

The divergence has a legitimate cause — `.golangci.yml` forbids `config` from
importing `store`, and `config` from importing `userconfig`, so the code was
inlined rather than shared, and `config.go:1145` says so explicitly. The fix is
therefore not to relax a dependency rule but to add a **Foundations** package
(the role occupied by `internal/id`, `internal/tomledit`, `internal/editor`,
`internal/listfilter`), which every layer may import.

### What the research changed

Anchored 2026-09-02. The first framing of this task assumed the strictest
implementation was correct and the others were under-syncing. That is only half
right, and the correction matters for the design:

- **Directory fsync IS required for durability.** fsync on a file does not make
  the directory entry durable; a crash after rename can lose the name even though
  the data is on disk. `store/atomic.go`'s `syncDir` is correct on this point and
  `config`/`userconfig` genuinely are not durable across power loss.
- **But atomicity and durability are different guarantees, and most callers want
  atomicity.** `google/renameio` — the reference Go implementation — deliberately
  omits the directory fsync, stating it "concerns itself *only* with atomicity,
  i.e. making sure applications never see unexpected file content". For a tool
  whose files are also tracked in git, losing the last write to a power cut is
  recoverable; showing a half-written task file is not.
- **On macOS the strict path is expensive.** Go's `File.Sync()` on darwin issues
  `fcntl(F_FULLFSYNC)` (falling back to `fsync` only on `ENOTSUP`), which asks the
  drive to flush its cache — a full barrier that degrades disk I/O for the whole
  machine, not just this process. `store` performs TWO of these per file (the temp
  file, then the directory), and its bulk paths write in a loop:
  `rename.go:119`, `graphmutation.go:100`, `fix.go:92`/`117`, `threadapply.go:134`.
  A `thread apply` over N tasks is therefore 2N full drive barriers on the
  maintainer's own platform.

So the job is **not** to unify on the strictest behavior. It is to name the
guarantee each call site actually needs, implement those as distinct, documented
options on one helper, and stop the three copies from drifting further.

## Acceptance criteria

- [ ] One atomic-file-write implementation lives in a Foundations-role package and is used by `store`, `config`, and `userconfig`
- [ ] The helper exposes atomicity and durability as *distinct, documented* guarantees rather than one blended behavior, so a caller opts into the directory fsync
- [ ] Each call site's required guarantee is decided and recorded, with a stated reason — in particular whether planning-tree writes need durability or only atomicity given the files are git-tracked
- [ ] Symlink-preserving destination resolution is available to every caller, including `store`, which lacks it today
- [ ] The bulk write paths do not regress: measure the F_FULLFSYNC cost of a multi-file `thread apply` / `lint --fix` on macOS before and after, and if per-file directory fsync is retained there, justify it against that measurement
- [ ] The inaccurate "Mirrors store/atomic.go's contract" comment at `userconfig/paths.go:70` is gone, and the unified doc comment states the guarantee precisely
- [ ] Error context is consistent: a failure names the path it was operating on
- [ ] `store`'s exclusive-create path (`createFileAtomic`, which carries the version-CAS `ifVersion == ""` precondition) keeps its current semantics exactly — it is a CAS primitive, not just a writer
- [ ] Tests cover writing through a symlink and the directory-fsync-after-rename behavior

## Out of scope

- Relaxing any `.golangci.yml` import rule — the Foundations role exists precisely so this does not require one
- `internal/testutil`'s plain `os.WriteFile` (test support) and `config.go:555`'s zero-byte placeholder write, where atomicity is meaningless
- The wider `config` / `userconfig` overlap beyond atomic writing
- Changing when any caller decides to write
- Adopting `google/renameio` as a dependency — it is cited as reference, and it does not cover the symlink-preserving destination behavior two callers rely on

## Related

- Epic [21-code-quality-architecture-hardening](../epics/21-code-quality-architecture-hardening.md)

### Sources

- Directory fsync required after rename: <https://calvin.loncaric.us/articles/CreateFile.html>, <https://blog.httrack.com/blog/2013/11/15/everything-you-always-wanted-to-know-about-fsync/>
- Postgres treating rename-without-fsync as a data-loss risk: <https://www.postgresql.org/message-id/E1adrE0-0001Os-CD%40gemulon.postgresql.org>
- renameio scoping itself to atomicity, not durability: <https://pkg.go.dev/github.com/google/renameio/v2>
- Go's darwin `File.Sync` using `F_FULLFSYNC` with an `ENOTSUP` fallback: <https://github.com/golang/go/issues/26650>, <https://github.com/golang/go/blob/master/src/internal/poll/fd_fsync_darwin.go>
- `F_FULLFSYNC` cost on macOS: <https://mjtsai.com/blog/2022/02/17/apple-ssd-benchmarks-and-f_fullsync/>, <https://bonsaidb.io/blog/acid-on-apple/>

Reinforced by audit 2026-09-04-concurrency-and-atomicity: L1. That audit confirms the store/config divergence is currently latent rather than live — `markdownDoc` (internal/store/resolve.go:23) gates every entity scan on `e.Type().IsRegular()`, so a symlinked task/audit/epic/research/thread file is never listed or resolved and `store.writeFileAtomic` is never handed one. The unification is still worth doing: the safety depends entirely on that gate, which atomic.go never mentions, and config.go:1146 currently claims the store 'has the same idea' when it does not.

## Sweep verification (2026-09-06)

Automated weekly sweep. Every code reference in this task was re-checked against
HEAD `84b3798` and **all of them still hold**:

- Three divergent definitions: `internal/store/atomic.go:48`,
  `internal/config/config.go:1148`, `internal/userconfig/paths.go:71` — verified
  accurate (2026-09-06). The durability/symlink table in the Objective still
  matches the code (`syncDir` at `atomic.go:68` is store-only; `config` and
  `userconfig` both resolve via `Lstat` + `EvalSymlinks`).
- The inaccurate comment at `userconfig/paths.go:70` ("Mirrors store/atomic.go's
  contract for the planning tree") is still there, verbatim — AC 6 is unmet.
- `config.go`'s "The store has the same idea; config can't import store" rationale
  is at **1146–1147**, not 1145 as the Objective says (one-line drift only).
- Bulk write paths cited under "On macOS the strict path is expensive":
  `rename.go:119`, `graphmutation.go:100`, `fix.go:92`, `fix.go:117`,
  `threadapply.go:134` — all five exact.
- The audit's latency argument holds: `markdownDoc` at `internal/store/resolve.go:23`
  still gates every scan on `e.Type().IsRegular()`.

### One thing the task under-counts

The Objective names five bulk call sites, but `writeFileAtomic`/`createFileAtomic`
have **fourteen** production call sites inside `store` today — the five above plus
`auditstore.go:148`, `body.go:78`, `create.go:77`, `edit.go:133`,
`epicstore.go:124`, `epicstore.go:185`, `fsstore.go:243`,
`lifecyclemutation.go:131`, `researchstore.go:171`, `threadmutation.go:102`.

That matters for **AC 3** ("each call site's required guarantee is decided and
recorded"), whose real surface is ~14 decisions rather than 5, and it is the main
reason the `4-6 hours` estimate may be optimistic. Left unchanged pending human
review — the code did not grow, the task simply enumerated a subset.

No acceptance criterion was ticked: none is demonstrably met.

## Progress Log

- 2026-09-06: automated weekly sweep — all cited paths/lines re-verified against HEAD; flagged that AC 3 covers ~14 store call sites, not the 5 enumerated.
- 2026-11-08: automated weekly sweep — audit
  `6gv0qm4src7v-2026-11-06-concurrency-and-atomicity` found the store writer correct for its
  own contract and names this task as the tracker for replacing a symlink rather than its
  target, so AC 4 is independently confirmed as the live half.

## Sweep verification (2026-11-22)

Automated weekly sweep, re-checked against `main` (`6abe9de`). The last change to
`internal/` was 2026-10-25; the 2026-09-06 sweep above ran against `84b3798`.
**Every substantive claim still holds. The line references moved and the call-site
count grew.**

**Verified accurate (2026-11-22) — the Objective's guarantee table is unchanged:**
`store/atomic.go`'s `writeFileAtomic` (`:48`) still resolves via `os.Stat` (`:49`,
so no symlink preservation) and still calls `syncDir` (`:68`) after the rename.
`config` and `userconfig` still both resolve via their own
`atomicWriteDestination` (`config.go:1237`, `userconfig/paths.go:100`) and neither
fsyncs the directory. The three-way divergence is intact, so the premise of every
criterion stands.

**Verified accurate:** the inaccurate comment AC 6 names is still at
`userconfig/paths.go:70`, verbatim — "Mirrors store/atomic.go's contract for the
planning tree". AC 6 remains unmet. `markdownDoc`'s `e.Type().IsRegular()` gate,
which keeps the symlink divergence latent, is still there (`store/resolve.go:24`,
one line down from the `:23` recorded in September).

**Line references that drifted (claims unaffected):**

| citation | September | now |
| --- | --- | --- |
| `config` `writeFileAtomic` | `config.go:1148` | **`config.go:1205`** |
| `config`'s "can't import store" rationale | `config.go:1146-1147` | **`config.go:1203-1204`** |
| `markdownDoc` | `resolve.go:23` | **`resolve.go:24`** |
| bulk: `rename.go` | `:119` | **`:102`, `:132`, `:135`** |
| bulk: `fix.go` | `:92` and `:117` | **`:137` only** |
| bulk: `graphmutation.go` | `:100` | `:100` (exact) |
| bulk: `threadapply.go` | `:134` | `:134` (exact) |

`config.go` additionally carries a **second** copy of the same rationale at
`:1259`, on `createFileAtomic` — so the comment the Objective quotes once now
appears twice.

**The AC 3 surface grew again: 14 → 18 production call sites.** The September sweep
counted fourteen `writeFileAtomic`/`createFileAtomic` call sites inside `store`.
There are now **eighteen** (excluding `atomic.go` itself and all `_test.go`):
`auditstore.go:169`, `body.go:79`, `create.go:129`, `edit.go:133`,
`epicstore.go:155`, `epicstore.go:214`, `fix.go:137`, `fix_relocation.go:40`,
`fsstore.go:333`, `graphmutation.go:100`, `graphrepair.go:142`,
`lifecyclemutation.go:135`, `rename.go:102`, `rename.go:132`, `rename.go:135`,
`researchstore.go:201`, `threadapply.go:134`, `threadmutation.go:107`. The two
files that are new to the list are `fix_relocation.go` and `graphrepair.go`.

**AC 8's surface widened too, and this is the one framing change worth a human
look.** AC 8 protects "`store`'s exclusive-create path (`createFileAtomic`, which
carries the version-CAS `ifVersion == ""` precondition)". `createFileAtomic` is now
a **one-line wrapper**: the implementation is `createFileAtomicWithMode`
(`atomic.go:96`) and there is a second public-to-the-package entry point,
`createFileAtomicExactMode` (`atomic.go:92`), which chmods the destination to the
source's exact bits and is used by the two relocation paths (`rename.go:135`,
`fix_relocation.go:40`). The `ifVersion == ""` CAS comment is still on
`createFileAtomic` (`atomic.go:81`, paired with `cas.go:126`), so the guarantee AC 8
names is unchanged — but "keeps its current semantics exactly" now covers three
entry points with two mode policies rather than one function.

**`effort` raised `4-6 hours` → `1-2 days`.** AC 3 requires a recorded guarantee
decision per call site. That is 18 decisions plus three create entry points, not
the five the Objective enumerates. The September sweep flagged the undercount and
left the estimate pending human review; the surface has since grown by four more
call sites, so the estimate is now corrected rather than re-deferred. Scope is
unchanged — only the estimate.

No acceptance criterion was ticked: none is demonstrably met.

## Progress Log

- 2026-11-22: automated weekly sweep — guarantee table and AC 6 re-verified against `6abe9de`; refreshed six drifted citations (`config.go:1148→1205`, rationale `1146-1147→1203-1204`, `resolve.go:23→24`, `rename.go:119→102/132/135`, `fix.go:92`+`117`→`137`); store call sites 14 → 18; flagged that AC 8 now spans three create entry points; effort raised to 1-2 days on the measured AC 3 surface.
