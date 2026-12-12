# Evident Output Constitution

Version: 1.0.0
Ratified: 2026-12-03
Source of product semantics: Linear document *Evident Output 1.x — Product + Implementation Contract* (`5486349bb6b3`).
Checked-in mirror: `docs/contract.md`.

These principles govern every spec, plan, task, review, and test in this
repository. When a principle and a ticket disagree, the principle wins until the
canonical contract is amended by the owner.

## I. Declarative-first

Application code describes domain intent. Evo owns scheduling, lifecycle,
verification, provenance, freshness, effects, projection, and exit semantics.

A caller MUST NOT hand-build lifecycle rows, progress text, already-satisfied
prose, mutation narration, JSON reporting models, or exit codes when an Evo
primitive can derive them.

## II. Frozen vocabulary

The vocabulary is closed. One word per semantic concept. A name that is not in
the canonical vocabulary is not part of Evo, and a removed name MUST NOT survive
in the exported surface, docs, examples, or MCP corpus.

The frozen words are: Run, Task, Group, Sequence, After, Define, Wait, Basis,
Fingerprint, Verify, Evidence, File, Patch, Files, Exec, Resource, Effect,
Summary, Fact, Problem, Action, Doing, Progress.

Outcomes are runtime semantics: Succeeded, AlreadySatisfied, Skipped, Blocked,
Failed, Cancelled. The run Conclusion is only OK, Blocked, Failed, Cancelled.

## III. One runtime truth

Every projection MUST derive from the same typed runtime model:

- TTY
- plain text
- final JSON (`evo.run`)
- JSONL (`evo.event`)
- HTTP/wire serialization

No projection may invent state unavailable to the others. Machine consumers use
stable structured fields and codes, never human prose.

## IV. Safety over optimization

> False invalidation is acceptable. False "already satisfied" is not.

Uncertainty, corruption, or an unavailable manifest causes safe revalidation or
re-execution. It never causes a false skip. Optimization MUST NOT trade truth
for fewer rows or fewer writes.

## V. Callers own no plumbing

Callers MUST NOT need to:

- start goroutines to make Evo work concurrent;
- manage mutexes, lock files, lock ordering, or unlock lifecycle;
- poll for readiness or build retry containers;
- compare files before writing or narrate the comparison;
- choose glyphs, colors, indentation, or terminal verbosity;
- construct machine output or exit codes.

Compiler-checked types and the restrictive callback shapes are preferred over
documentation that says "do not do this."

## VI. Evidence over narration

A requirement is satisfied only when a real command, test, conformance fixture,
or recorded run proves the observable end state. A green summary, a ticket marked
Done, or an agent report is not proof.

Every spec requirement names at least one verification surface. Bug fixes prove
the failing case red before the fix and green after it.

## VII. Pit of success

Correct use should be the shortest path. A junior developer who declares work
with the documented API should get sensible concurrency, ordering, live
activity, verbosity, facts, plans/changes, JSON/JSONL, evidence, freshness,
cancellation, failure detail, and exit behavior without extra code.

## Governance

- The canonical Linear contract owns product semantics. `docs/contract.md` is a
  mirror and MUST match it; drift is a defect.
- `specs/` owns feature specifications. A spec links requirements to the
  canonical contract sections and to executable checks.
- Amendments require an owner decision recorded in the canonical contract and a
  corresponding change to the spec and mirror.
- Release gates are described in `conformance/` and enforced by `go test`.
