# Feature Specification: Evident Output 1.x

**Feature Branch**: `main`
**Created**: 2026-12-03
**Status**: Draft
**Baseline**: `v1.2.0-alpha.1`, commit `06eee21f`
**Input**: Canonical contract, *Evident Output 1.x — Product + Implementation Contract*
(<https://linear.app/zysys/document/evident-output-1x-product-implementation-contract-5486349bb6b3>)
**Mirror**: `docs/contract.md`
**Canary consumer**: `zq`

## Summary

Evident Output (package `evo`) is a Go execution and presentation layer. An
application declares domain work once. Evo derives scheduling, lifecycle,
verification, provenance, freshness, effects, TTY/plain/JSON/JSONL projection,
and process exit from one typed runtime truth.

This spec covers the frozen 1.1 contract plus the 1.2 additions defined by the
canonical contract sections 31 through 37. The checked-in `docs/contract.md` is
the detailed reference; this document states the requirements and their
verification surfaces.

## Clarifications

### Session 2026-12-03

- Q: Which document owns semantics if the Linear contract and `docs/contract.md`
  disagree? A: The Linear contract. `docs/contract.md` is a mirror; drift is a
  defect and is reported in `audit.md`.
- Q: Is this spec 1.1 or 1.2? A: The whole 1.x line through 1.2. Sections marked
  "1.2" are additive and do not reopen the frozen 1.1 vocabulary.
- Q: Are deferred capabilities (Attempts, yaegi symbols, Tree/Find/Download/
  Extract/Clone/Checksum, in-run retry) in scope? A: No. They are explicitly
  outside Evo 1.2.

## User Scenarios & Testing

### User Story 1 - Declare work once (Priority: P1)

An application author declares a Task, Group, or Sequence and a Define callback.
Evo schedules it, shows live activity, records evidence and facts, and reports
the outcome without handwritten status rows.

**Why this priority**: This is the product. Without it every other requirement
is decoration.

**Independent Test**: A minimal program using `evo.Init`, `evo.Task`, `Define`,
and `evo.Main` produces the expected human, plain, JSON, and JSONL output and
the matching exit code.

**Acceptance Scenarios**:

1. **Given** a Task whose Define returns nil, **When** the run finishes, **Then**
   the Task is Succeeded and the run Conclusion is OK with exit 0.
2. **Given** a Task that calls `Block`, **When** the run finishes, **Then** the
   Task is Blocked and the run exits 1.
3. **Given** a Task that calls `Fail` or returns an error, **When** the run
   finishes, **Then** the Task is Failed and the run exits 2.
4. **Given** SIGINT during a run, **When** the run settles, **Then** the
   Conclusion is Cancelled, committed Effects stay truthful, and the exit code is
   130.

---

### User Story 2 - Safe concurrency and resources (Priority: P1)

An application author puts independent work in a Group and ordered work in a
Sequence. Evo owns bounded concurrency, dependency readiness, cancellation, and
resource coordination. The author writes no goroutines, mutexes, lock order, or
wait loops.

**Why this priority**: Caller-owned concurrency is the main source of deadlocks
and duplicated output.

**Independent Test**: A Group with independent siblings runs concurrently under
`MaxConcurrency`; a Sequence runs one step at a time; a resource conflict waits
without becoming an `After` edge.

**Acceptance Scenarios**:

1. **Given** independent Group siblings, **When** the Group runs, **Then**
   eligible siblings overlap and declaration order does not serialize them.
2. **Given** a Sequence, **When** a step fails, **Then** later steps settle
   NotStarted and never run.
3. **Given** two Tasks claiming overlapping file resources, **When** either
   writes, **Then** the other waits and the output says `waiting for <resource>`.
4. **Given** nested resource acquisition, **When** the inner acquisition runs,
   **Then** it fails with `ErrNestedResourceAcquisition`.
5. **Given** a caller goroutine that only exists to parallelize Evo work,
   **When** review runs, **Then** it is flagged (`EVO-DAG-001`, `API-041`).

---

### User Story 3 - Declarative state, evidence, and freshness (Priority: P1)

An application author declares desired file state with `evo.File`, derives file
states from a unified diff with `Patch` and `Files`, or runs an external command
with `evo.Exec`. Evo inspects current state, avoids unnecessary mutation, records
Basis and fingerprints, and skips safely on later runs.

**Why this priority**: Manual compare/write/report code is the most repeated
adoption defect and the main source of false "already satisfied" claims.

**Independent Test**: File create, update, no-op, mode-only, dry-run, and partial
failure each produce the contract's Effects and Evidence; a changed Basis forces
revalidation while an unrelated application edit does not.

**Acceptance Scenarios**:

1. **Given** a missing file and `FileSpec.Contents`, **When** Define runs,
   **Then** the file is created and one changed Effect is recorded.
2. **Given** an unchanged file, **When** Define runs, **Then** the Task resolves
   AlreadySatisfied and no mutation occurs.
3. **Given** `Config.DryRun`, **When** a File or Effect is declared, **Then** a
   planned row is recorded and the mutation callback never runs.
4. **Given** a Patch whose source changed after derivation, **When** `Files`
   commits it, **Then** that file fails with `ErrStaleBasis` and never overwrites
   the newer state.
5. **Given** a corrupt or missing manifest, **When** the next run starts,
   **Then** work is revalidated or re-executed, never falsely skipped.

---

### User Story 4 - Truthful output and exit (Priority: P1)

An application author selects no projection and gets correct TTY or plain
output, or selects JSON/JSONL and gets the same runtime truth. The screen and the
exit code always agree.

**Why this priority**: Output that disagrees with exit semantics is a product
failure, not a formatting bug.

**Independent Test**: One runtime model produces human, plain, JSON, and JSONL
documents with the same Task hierarchy, outcomes, Effects, Facts, Problems, and
Conclusion; JSON and JSONL validate against `schema/run.v2.json` and
`schema/event.v1.json`.

**Acceptance Scenarios**:

1. **Given** `FormatJSON`, **When** the run finishes, **Then** exactly one
   `evo.run` document is written to stdout and human output goes to stderr.
2. **Given** `FormatJSONL`, **When** events occur, **Then** `seq` is strictly
   monotonic and the stream ends with `run.finished` on success, failure, and
   cancellation.
3. **Given** a warning-severity Problem, **When** the run finishes, **Then** the
   headline carries `warned` but the exit code does not change.
4. **Given** a skipped policy exclusion, **When** human output renders, **Then**
   the child folds into `- skipped N (...)` and never sets `warned`.
5. **Given** `evo.Main(run)` without `os.Exit`, **When** the run fails, **Then**
   review flags `EVO-EXIT-002`.

---

### User Story 5 - zq is the canonical consumer (Priority: P1)

The zq repository uses Evo 1.x at every output call site without application
prose for lifecycle, mutation, or already-satisfied state.

**Why this priority**: The contract's final acceptance question is answered by a
real consumer, not by the library alone.

**Independent Test**: zq's `prune` and `adopt` call sites use Group/Sequence,
per-item Skipped Tasks, declarative files, Facts, and Effects; the version-aware
MCP review returns `recheck_required=false`.

**Acceptance Scenarios**:

1. **Given** zq prune, **When** it runs, **Then** independent categories become
   eligible together and excluded candidates fold into per-reason skipped
   tallies.
2. **Given** zq adopt, **When** dry-run, apply, and unchanged runs execute,
   **Then** one File declaration per house-style file produces planned, changed,
   or already-satisfied output with no hand-written comparison code.
3. **Given** a zq call site, **When** the 1.x MCP review runs, **Then** every
   finding is applied and the repeated review returns empty findings and
   `recheck_required=false`.

---

### User Story 6 - Compose with typed values and dynamic topology (Priority: P2, 1.2)

An application author uses `Compute[T]` to pass a typed result between Tasks and
lets a Group or Sequence define its children after a typed predecessor settles.

**Independent Test**: The prune topology fixture compiles and runs with typed
producers, container-owned fan-out, and deterministic misuse errors.

**Acceptance Scenarios**:

1. **Given** a `Computed[T]`, **When** a consumer calls `Get()` after a proven
   Sequence order or `After(computed)`, **Then** it receives the produced value.
2. **Given** an unordered `Get()`, **When** it is evaluated, **Then** the run
   records `ErrComputedUnordered` in every mode and never returns a usable zero
   value.
3. **Given** `GroupHandle.Define` or `SequenceHandle.Define`, **When** the
   builder runs, **Then** it declares topology only, runs once, and performs no
   I/O, Wait, Effect, or goroutine work.
4. **Given** `evo.Container`, **When** a topology helper accepts it, **Then**
   `*Output`, `*GroupHandle`, and `*SequenceHandle` satisfy it and a Task does not.

---

### User Story 7 - Long-running and daemon output (Priority: P2, 1.2)

An application author runs a `Writer`-backed long-running Task. Evo shows one
stable owner row, a bounded live tail, a quiet suffix, and daemon lifecycle
transitions without pretending to supervise the process.

**Independent Test**: A Writer-backed Task shows six tail lines, a bounded
footer, a quiet suffix after 60 seconds, and `Ready`, `Restarted`, and
`StoppedBy` rows in TTY and plain output.

**Acceptance Scenarios**:

1. **Given** a Running Writer-backed Task, **When** it produces more lines than
   the tail holds, **Then** six lines show and the footer reports the retained
   total.
2. **Given** no output for 60 seconds, **When** the frame renders, **Then** the
   row carries `· quiet <elapsed>` in the one elapsed format.
3. **Given** `task.Ready(detail)`, `task.Restarted(reason, attempt, nextBackoff)`,
   or `task.StoppedBy(signals...)`, **When** the Task renders, **Then** the
   transition is visible and the process is never supervised by Evo.
4. **Given** a clean stop signal, **When** the Task opts in, **Then** the run
   concludes with the `[stopped]` band and exit 0.

---

### User Story 8 - MCP steers to the pit of success (Priority: P2)

An agent or developer reviews a consumer with the version-aware MCP tools. The
review teaches the canonical shape for the pinned Evo version and escalates a
real product gap instead of inventing local syntax.

**Independent Test**: Bad fixtures produce actionable findings with stable rule
ids, file/line, why, and corrected syntax; good fixtures review clean; a pinned
old version produces a gap event with `ticket_required=true` and
`recheck_required=true`.

**Acceptance Scenarios**:

1. **Given** a 0.5-style stamp or manual file write, **When** review runs,
   **Then** it reports the canonical migration and the target version.
2. **Given** an unordered `Computed.Get`, **When** review runs, **Then** `API-064`
   fires.
3. **Given** a canonical shape the pinned release lacks, **When** review runs,
   **Then** a deduped gap event is emitted and no public API is invented.
4. **Given** applied findings, **When** the same source is reviewed again,
   **Then** findings are empty and `recheck_required=false`.

---

### Edge Cases

- A Task that is never Defined or resolved is deterministic misuse; a Wait on it
  settles NotStarted.
- An `After` cycle settles each member Blocked with one cycle line.
- A callback returns nil after an error-severity `Problem`; the Task settles
  Failed.
- A callback calls `Skipped` and then returns an error; the Task fails with that
  error and does not treat the skip as resolution.
- A cancellation after a committed Effect keeps the Effect and never implies
  rollback.
- A duplicate sibling name or duplicate Key is refused with a stable code.
- A Patch containing deletion, rename, or binary form is refused.
- A file write through a symlink or a path of the wrong type is refused.
- A manifest write failure renders `manifest not saved: <reason>` and `Close`
  returns the error.
- A collection that is empty when named stays open until closed; a populated
  collection is taken as declared.
- A container builder after a failed predecessor never builds children.

## Requirements

### Vocabulary and exported surface

- **FR-001** The package MUST expose exactly the frozen vocabulary and outcomes
  in the canonical contract. Names listed under "Not part of evo" MUST NOT exist
  in the exported API, docs, examples, or MCP corpus.
- **FR-002** `Run`, `Task`, `Group`, `Sequence`, `After`, `Define`, `Wait`,
  `Basis`, `Fingerprint`, `Verify`, `Evidence`, `File`, `Patch`, `Files`,
  `Exec`, `Resource`, `Effect`, `Summary`, `Fact`, `Problem`, `Action`, `Doing`,
  and `Progress` MUST each mean only what the contract says.
- **FR-003** `Task` MUST be one independently meaningful schedulable promise and
  MUST NOT declare children. Only `Output`, `GroupHandle`, and `SequenceHandle`
  declare children.
- **FR-004** The Effect verb set MUST be closed to add, create, delete, install,
  push, remove, uninstall, and update. Files MUST use `File`/`Patch`, never
  `Effect`.
- **FR-005** `Block`, `Fail`, and `Skipped` MUST be distinct outcomes. A warning
  MUST be `Problem(summary, Severity(SeverityWarning))`; there MUST be no `Warn`,
  `Blockf`, `Failf`, `Step`, `Kept`, `Done`, or capture-meaning `Evidence*`.
- **FR-006** `Next` and `NextCommand` MUST be the only path that attaches an
  `Action` to a Problem, Block, or Fail. `TaskHandle` and `Output` MUST NOT expose
  separate attachment methods.
- **FR-007** Every exported name MUST be classifiable as one vocabulary concept
  or trivial sugar. The API golden and vocabulary guard MUST fail on an
  unclassified export.

### Scheduling and execution

- **FR-008** The scheduler MUST own goroutines, bounded concurrency, dependency
  readiness, lifecycle transitions, cancellation propagation, and failure
  propagation.
- **FR-009** Group siblings MUST become eligible together and MAY overlap.
  Sequence steps MUST run in declaration order with at most one Running child.
- **FR-010** `After` MUST be an exceptional explicit dependency. It MUST NOT be
  a resource lock.
- **FR-011** `Config.MaxConcurrency` MUST bound every executing callback,
  including work a waiting goroutine runs itself.
- **FR-012** Wait MUST return nil only on success and MUST distinguish the
  callback error, `ErrNotStarted`, cancellation, `ErrWaitDeadlock`, and
  `ErrNestedResourceAcquisition`.
- **FR-013** A Task MUST resolve exactly once. Error-severity Problems MUST
  prevent a Done or Skipped settlement.
- **FR-014** Cancellation MUST preserve committed truth and MUST distinguish
  not-started, interrupted, completed, and committed Effects.

### Declarative state, evidence, and freshness

- **FR-015** `File`, `Files`, `Patch`, `Exec`, and `Effect` MUST require the
  context a Define callback received and MUST fail with `ErrNoTaskContext`
  otherwise.
- **FR-016** `File` MUST manage only declared attributes, avoid unnecessary
  mutation, verify the resulting state, record tracked state and fingerprints,
  and preserve partial truth on failure.
- **FR-017** `Patch` MUST be pure with respect to the workspace, retain the
  source Basis, and refuse deletion, rename, and binary forms.
- **FR-018** `Files` MUST commit each desired state through `File` and MUST
  revalidate the source Basis immediately before each commit (`ErrStaleBasis`).
- **FR-019** `Exec` MUST own spawn, capture, cancellation, declared output
  checks, and `ExecResult`; cancellation MUST be context-based.
- **FR-020** `Effect` MUST refuse an empty Object, non-positive Quantity, unknown
  Verb, or nil callback, and MUST record a changed row only after the callback
  succeeds.
- **FR-021** `PartialEffect` MUST keep committed mutation truth while failing the
  Task, MUST imply no rollback, and MUST bind to the innermost Effect.
- **FR-022** Evidence MUST answer whether requested state is satisfied now.
  `Verify` MUST be read-only; a constant check is misuse (`API-063`).
- **FR-023** Basis MUST track semantic inputs, not ambient machine state.
  Precise provenance MUST outrank task/definition provenance, which outranks the
  application fingerprint fallback.
- **FR-024** The manifest MUST persist stable identities, fingerprints, Basis,
  and schema metadata atomically. Missing, corrupt, concurrent, interrupted, or
  upgraded state MUST cause safe revalidation, never false satisfaction.
- **FR-025** The scheduler graph and freshness graph MUST stay separate.
  Revalidation follows uncertainty; invalidation follows actual dependency
  changes.
- **FR-026** Resource access MUST be derived. No API may accept more than one
  resource claim; nested acquisition MUST fail with
  `ErrNestedResourceAcquisition`. File and file-backed Basis share one canonical
  filesystem namespace.

### Information, diagnostics, and projection

- **FR-027** Facts MUST be structured observations, hidden in ordinary human
  output, shown under verbose, and always present in JSON and JSONL.
- **FR-028** Problems MUST be structured diagnostics attached to real work, with
  stable codes, optional subject, location, count, and Action. Human output MAY
  bound inline detail; machine output MUST retain every Problem.
- **FR-029** Summary MUST be one sanitized non-terminal headline and MUST NOT
  carry mutation, dry-run, or already-satisfied narration (`API-060`).
- **FR-030** `Doing` and `Progress` MUST be live activity only and MUST NOT
  resolve a Task. The current item is `Progress(i, total).Doing(item)`.
- **FR-031** One typed runtime truth MUST drive TTY, plain, JSON, JSONL, and
  HTTP/wire output. No projection may invent unavailable state.
- **FR-032** `evo.run` MUST use `schema/run.v2.json` and `evo.event` MUST use
  `schema/event.v1.json`. Every collection MUST carry kind, state, summary,
  progress, and children. Every terminal path MUST end with `run.finished`.
- **FR-033** JSONL `seq` MUST be strictly monotonic and the only ordering
  authority. Human output MUST go to stderr when a machine format is selected.
- **FR-034** One Conclusion MUST drive both UI and exit: OK 0, Blocked 1, Failed
  2, Cancelled 130. `Main` and `Run` MUST NOT exit the process.
- **FR-035** `warned` and `partial` MUST modify the headline only; they MUST NOT
  change the exit code. Skipped MUST NOT set `warned`.
- **FR-036** A live TTY frame MUST change within 100 ms of entering Running and
  at least every 100 ms thereafter, except while waiting for human input.
- **FR-037** The renderer MUST own row visibility: settled headline, Group
  header rules, no-op hiding, warning subjects, nested Problems, and the Skipped
  fold.

### 1.2 additions

- **FR-038** `Compute[T]` MUST define exactly one Task and return
  `*Computed[T]`. `Get()` MUST return the produced value only after the producer
  settled successfully.
- **FR-039** An unordered `Get()` MUST deterministically fail the current
  operation or run with `ErrComputedUnordered` in every mode, never return a
  usable zero value, and not be limited to `Config.Strict`.
- **FR-040** `evo.Container` MUST be exported and satisfied only by `*Output`,
  `*GroupHandle`, and `*SequenceHandle`. `TaskHandle` MUST NOT satisfy it.
- **FR-041** `GroupHandle.Define` and `SequenceHandle.Define` MUST be
  topology-only builders: no context, no error, run once, declare children only,
  and perform no I/O, mutation, Exec, File, Effect, Wait, sleep, polling, or
  goroutine work.
- **FR-042** One compact elapsed format MUST be used everywhere: `2s`, `1m`,
  `1m01s`, `4m02s`, `4m12s`, `1h`, `3h04m`, `1d`, `2d3h`; never Go
  `Duration.String`.
- **FR-043** A Writer-backed Running Task MUST show a bounded six-line live tail,
  a `… N lines in evidence` footer, bounded memory for any uptime, and a
  `· quiet <elapsed>` suffix after 60 seconds without output.
- **FR-044** `task.Ready(detail)`, `task.Restarted(reason, attempt,
  nextBackoff)`, and `task.StoppedBy(signals...)` MUST render caller-supplied
  lifecycle state. Evo MUST NOT supervise the process. A clean stop MUST conclude
  with the `[stopped]` band and exit 0.
- **FR-045** Plain non-TTY output MUST stream start, ready, log lines, and stop
  one line per event without glyphs. JSONL MUST carry every log line. INFO and
  above MUST appear in the tail; DEBUG only under `EVO_VERBOSE=1`.
- **FR-046** Sibling per-item mutating Tasks under one Group whose Effects share
  a verb and object MUST fold into one aggregated human row, keyed on owner Task
  identity. JSON and JSONL MUST keep every per-item Effect.
- **FR-047** The application MUST contribute an optional conclusion-time summary
  before the Conclusion renders. Evo renders Conclusion, then footer, then exit.
  There MUST be no after-finish writer.

### MCP and adoption

- **FR-048** MCP guidance MUST match the exact installed or target Evo version.
  It MUST teach the canonical shape and include severity, file/line, violated
  rule, why, smallest migration, corrected syntax, and required version.
- **FR-049** Review MUST detect at least: claimed result without work, duplicate
  sibling labels, fake Task success, planned mutation through Done, every
  removed vocabulary name, manual file compare/write/report, caller goroutines
  for Evo concurrency, After chains better expressed as Sequence, manually
  printed Facts or passing Evidence, caller-chosen glyphs, competing terminal
  output, breaking wire-schema edits, `os.Exit` bypass, unordered Computed.Get,
  and impure container builders.
- **FR-050** The review loop MUST be mandatory: review, apply every suggestion,
  review again, stop only when findings are empty and `recheck_required=false`.
- **FR-051** When the pinned version cannot express a canonical shape, MCP MUST
  emit a deduped product-gap event, keep `recheck_required=true`, and MUST NOT
  invent public API. Without a write credential it MUST return
  `ticket_required=true` plus a paste-ready payload.

### Release

- **FR-052** zq MUST migrate to the released 1.x API at every output call site
  and serve as the canonical example.
- **FR-053** Public examples, docs, and MCP snippets MUST compile against the
  shipped target version.
- **FR-054** The release gate MUST include zq canary, API/docs/MCP consistency,
  JSON/JSONL compatibility, scheduler/provenance/output/cancellation coverage,
  and a clean version/changelog cut.
- **FR-055** Documented deferred capabilities (Attempts, in-run retry, yaegi
  symbols, Tree/Find/Download/Extract/Clone/Checksum) MUST NOT ship in 1.2.

## Key Entities

- **Run**: one root invocation; owns the Conclusion, manifest namespace, and
  projections.
- **Task**: one schedulable promise with name, Key, state, resolution, Evidence,
  Facts, Problems, Summary, Effects, and timing.
- **Group**: independent children; eligible siblings may overlap.
- **Sequence**: ordered children; at most one Running child.
- **Basis/Fingerprint**: semantic inputs and their stable identities.
- **File/FileSet/Patch**: desired file state, derived set, and pure
  transformation.
- **Exec**: managed external command with capture and declared outputs.
- **Effect**: one opaque mutation with a closed verb, object, quantity, and
  optional Resource.
- **Problem/Action/Summary/Fact**: typed diagnostics, remediation, headline, and
  observations.
- **Computed[T]**: a typed Task result readable only after proven settlement.

## Success Criteria

### Measurable Outcomes

- **SC-001** The module compiles: `go build ./...` exits 0.
- **SC-002** The full suite is green: `go test ./...` exits 0.
- **SC-003** Contract conformance is green:
  `go test ./conformance/contract/... ./conformance/gates/...` exits 0.
- **SC-004** Every non-deferred pending conformance test is promoted and green:
  `go test -tags evopending ./conformance/contract/pending/...` has no failure
  outside an explicitly deferred capability.
- **SC-005** The frozen vocabulary guard is green:
  `go test . -run 'TestAPI|TestVocabulary'` exits 0 and
  `testdata/api_golden.txt` contains no removed name.
- **SC-006** No removed vocabulary survives in a public snapshot or method:
  `TaskSnapshot.Kept` is absent and `TaskHandle.Next`/`Output.Next` do not exist.
- **SC-007** Machine output carries collection progress and stable misuse codes:
  the pending `machine` conformance tests pass.
- **SC-008** The 1.2 surface exists and compiles: `Compute`, `Computed.Get`,
  `Container`, `GroupHandle.Define`, `SequenceHandle.Define`, `Ready`,
  `Restarted`, `StoppedBy`.
- **SC-009** The 1.2 projections are green: elapsed, ledger fold, quiet/tail,
  non-TTY stream, and conclusion-time summary conformance tests pass.
- **SC-010** zq's 1.x MCP review returns empty findings and
  `recheck_required=false`.
- **SC-011** `CHANGELOG.md`, `PublishedRelease`, and the release tag describe the
  same version, and `docs/contract.md` matches the canonical Linear contract
  including section 37.

## Assumptions

- The Linear contract is current and authoritative; the repository mirror may
  lag and is reported as a defect.
- The baseline is the code at `06eee21f` on `main`, version
  `v1.2.0-alpha.1`.
- zq is the only required canary for 1.x. A second consumer is post-1.x.
- Attempts, yaegi symbols, Tree/Find/Download/Extract/Clone/Checksum, and in-run
  retry are out of scope by owner decision (contract section 37).
- A server-side Linear write credential is not assumed for MCP gap events; the
  paste-ready payload is the supported fallback.

## Out of Scope

- Process supervision, sustained-health windows, and rollback (contract section
  33 defers them).
- A second diagnostic model, a second file-mutation engine, or caller-visible
  lock lifecycle.
- Application-specific terminal prose in any consumer.
- Any new vocabulary word, even if a consumer asks for it.
