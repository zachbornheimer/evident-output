# Evident Output 1.x — Spec Kit Audit

Audit date: 2026-12-03
Spec: [`spec.md`](spec.md)
Constitution: [`../../.specify/memory/constitution.md`](../../.specify/memory/constitution.md)
Canonical contract: Linear document `5486349bb6b3`
Baseline: `main` at `06eee21f`, module version `v1.2.0-alpha.1`
Scope: read-only audit of the repository and the Evident Output Linear project.
No product code, Linear issue, or release tag was changed.

## 1. Verdict

| Area | Status | Why |
| --- | --- | --- |
| 1.1 frozen vocabulary and API | Partial | Core surface is present and guarded, but `TaskSnapshot.Kept` survives. |
| Scheduling and lifecycle | Pass | Scheduler, Group, Sequence, Wait, cancellation, and misuse tests are green. |
| Declarative state and freshness | Pass | File, Patch, Files, Exec, Effect, Basis, manifest, and resource suites are green. |
| Human/plain/JSON/JSONL output | Partial | Core projections pass; machine collections lack progress and stable misuse codes. |
| 1.2 composition | Pass | `Compute`, `Computed.Get`, `Container`, container builders, ledger fold, and elapsed format pass. |
| 1.2 long-running/daemon | Fail | `Ready`, `Restarted`, and `StoppedBy` do not exist; the daemon conformance test cannot compile. |
| 1.2 conclusion-time summary | Fail | No API or renderer path exists. |
| MCP steering | Pass | API-064 and the product-gap event are implemented and tested; tickets are stale. |
| Release readiness | Fail | `PublishedRelease` is `v1.0.0`, CHANGELOG is `Unreleased`, latest tag is `v1.2.0-alpha.1`, and the release gate is open. |
| Contract mirror | Fail | `docs/contract.md` has no section 37 and still lists implemented 1.2 work as "Not yet in Evo". |

The codebase is materially ahead of the ticket board and the checked-in
contract mirror, but behind the canonical 1.2 contract on daemon lifecycle,
conclusion-time summary, and two machine-output fields.

## 2. Verification evidence

Commands actually run in the baseline worktree:

| Command | Result |
| --- | --- |
| `go build ./...` | exit 0 |
| `go test ./...` | exit 0 (all packages, 65.69s) |
| `go test ./conformance/contract/compose ./conformance/contract/summary ./conformance/contract/lifecycle ./conformance/contract/surface ./internal/agent/review -count=1` | all `ok` |
| `go test ./conformance/contract/pending/elapsed ./conformance/contract/pending/mcp ./conformance/contract/pending/container ./conformance/contract/pending/mcpgap -count=1` | all `ok` |
| `go test -tags evopending ./conformance/contract/pending/ledger ./conformance/contract/pending/prune -count=1` | all `ok` |
| `go test -tags evopending ./conformance/contract/pending/daemon -count=1` | build failed: `task.Ready`, `task.Restarted`, `task.StoppedBy` undefined (`daemon_test.go:41,42,53`) |
| `go test -tags evopending ./conformance/contract/pending/machine -count=1` | failed: collection lacks `progress`; duplicate-key misuse absent from `evo.run` `data.problems` (`machine_test.go:21,34`) |
| `go test -tags evopending ./conformance/contract/pending/surface -count=1` | failed: `TaskSnapshot.Kept` still exists (`surface_test.go:21`) |
| `go test -tags evopending ./conformance/contract/pending/symbols -count=1` | failed: no `symbols` package (`symbols_test.go:44`) — expected, not 1.2 |
| `go test -tags evopending ./conformance/contract/pending/attempts -count=1` | build failed: `Attempts`, `AttemptSnapshot`, `ProblemCodeVerificationUnproven` undefined — expected, not 1.2 |

## 3. Requirement status

| Requirement | Status | Evidence |
| --- | --- | --- |
| FR-001…FR-007 vocabulary and surface | Partial | `testdata/api_golden.txt` and `testdata/api_vocabulary.txt` are green; `internal/core/snapshot.go:124` still has `Kept []TaxonomyRecord`. `TaskHandle.Next`/`Output.Next` are absent. |
| FR-008…FR-014 scheduling and cancellation | Pass | `conformance/contract/scheduler`, `lifecycle`, `wait`, `outcomes`, and engine suites pass. |
| FR-015…FR-026 state, evidence, freshness, resources | Pass | `conformance/contract/operations`, `patch`, `freshness`, `manifestpersist`, `resources`, `exec`, `effects` pass. |
| FR-027…FR-037 information and projection | Partial | `facts`, `summary`, `machine`, `projection`, and `exitcodes` pass. Pending `machine` shows collection progress and stable misuse codes are missing. |
| FR-038…FR-041 `Compute` / `Container` / builders | Pass | `compute.go`, `group.go`, `internal/engine/computed.go`, `internal/engine/builder.go`; compose and container pending tests pass. |
| FR-042 one elapsed format | Pass | `internal/text/elapsed.go`; pending `elapsed` test passes. |
| FR-043 bounded tail and quiet | Partial | Tail and quiet exist (`internal/render/live/live.go:45,65`; `LiveTail` in snapshot), but the contract-level daemon test cannot compile before reaching them. |
| FR-044 daemon lifecycle | Fail | No `Ready`, `Restarted`, or `StoppedBy` on `TaskHandle`; `conformance/contract/pending/daemon` is red. |
| FR-045 non-TTY stream and log levels | Fail / unproven | The pending daemon test is the only contract-level check and cannot compile. No `INFO`/`DEBUG` tail classification was found in the engine. |
| FR-046 ledger fold | Pass | `internal/render/effects.go`; pending `ledger` test passes. |
| FR-047 conclusion-time summary | Fail | No `Output`/package summary-before-conclusion API; no test. |
| FR-048…FR-051 MCP steering | Pass | `internal/agent/review/review_computed_get.go` (API-064), `review_gap_event.go`; pending `mcp` and `mcpgap` tests pass. |
| FR-052 zq canary | Unverified | No zq checkout was audited in this pass; tickets ZYS-824–827 are parked or paused. |
| FR-053 compile-tested docs | Pass | `internal/docexamples` and its fixtures pass. |
| FR-054 release gate | Fail | `format.go:87` has `PublishedRelease = "v1.0.0"`; CHANGELOG starts at `Unreleased`; latest tag is `v1.2.0-alpha.1`; ZYS-831 is open. |
| FR-055 deferred capabilities excluded | Pass | `Attempts` and `symbols` pending tests are red by design; ZYS-1204 is Canceled. |

## 4. Codebase gaps

### G-01 — `TaskSnapshot.Kept` violates the frozen vocabulary

`internal/core/snapshot.go:120-124` still exposes:

```go
Skipped     []TaxonomyRecord
Kept        []TaxonomyRecord
```

The canonical contract's "Not part of evo" table says `Kept` must not exist in
the 1.1 exported API; `Skipped(reason)` or a Fact/Summary is the canonical form.
The pending surface test is red for this exact field.

Severity: high (vocabulary and API promise). Fix: delete the field and the
disposition plumbing behind it, or record a contract amendment; do not leave the
exported field.

### G-02 — Machine collections omit `progress`

`conformance/contract/pending/machine/machine_test.go:21` shows an
`evo.run` collection with `kind`, `state`, `summary`, and `children` but no
`progress`. Contract §16 and `schema/run.v2.json` say every collection carries
`kind`, `state`, `summary`, `progress`, and `children`.

Severity: medium (machine consumers and schema promise). Fix: emit collection
progress from the same snapshot model; update the schema only if the contract
changes.

### G-03 — Misuse diagnostics are missing from machine `data.problems`

`conformance/contract/pending/machine/machine_test.go:34` reports that a
duplicate-key misuse is absent from `evo.run` `data.problems`. The contract
requires stable structured problems and codes in machine output.

Severity: medium. Fix: route misuse records into the same Problems model that
human output and the event stream use.

### G-04 — Daemon lifecycle API is absent

`TaskHandle.Ready`, `Restarted`, and `StoppedBy` do not exist. The daemon
conformance test fails at compile time (`daemon_test.go:41,42,53`). Contract §33
and §37 include these as 1.2 scope.

Severity: high (1.2 scope, release gate). Fix: add the three render-only
lifecycle methods, the `[stopped]` clean-stop conclusion, plain start/ready/log/
stop streaming, and JSONL log events.

### G-05 — Conclusion-time summary is absent

`Output` has `Finish`, `Close`, and the Conclusion band, but no application
summary that renders before the Conclusion, then footer, then exit. ZYS-1533 is
open and unstarted.

Severity: high (1.2 scope, release gate). Fix: add the summary contribution API
and renderer ordering; reject after-finish writes.

### G-06 — Release identity is inconsistent

`format.go:87` reports `v1.0.0`; `CHANGELOG.md` starts at `Unreleased`; the
newest tag is `v1.2.0-alpha.1`. The canonical contract says the release gate
includes an exact-candidate zq canary and schema compatibility.

Severity: high (release). Fix: cut the version and changelog only after the 1.2
remainder is green, then run the release gate.

### G-07 — Contract mirror drift

`docs/contract.md` has no section 37 and still contains a "Not yet in Evo" table
listing `Compute[T]`, `Container`, and related 1.2 work as future, although the
code implements them. The Linear contract has section 37 and the 1.2 scope
decision. The mirror also differs on section 35 (detailed eval driver versus
owner-reserved).

Severity: high (source-of-truth drift). Fix: regenerate or edit the mirror from
the canonical contract, then add a guard that fails when headings or section 37
diverge.

### G-08 — Ticket statuses no longer describe the code

See section 5. Several implemented 1.2 tickets remain Unreviewed or Ready for
Development; several canceled tickets cover behavior the contract still
requires; and one Ready ticket asks for a name the contract forbids.

Severity: medium (planning truth). Fix: close implemented tickets with evidence,
reopen or amend canceled daemon items, and cancel contradictory items.

## 5. Ticket audit against the spec

Statuses are from the Linear project `Evident Output` on 2026-12-03.

### Implemented, ticket still open — close with evidence

| Ticket | Status | Spec area | Evidence |
| --- | --- | --- | --- |
| ZYS-1198 `Compute[T]` | Unreviewed | FR-038 | `compute.go`, `internal/engine/computed.go`, `compute_test.go`, compose conformance |
| ZYS-1199 dynamic topology | Unreviewed | FR-041 | `internal/engine/builder.go`, `conformance/contract/compose/builder_test.go` |
| ZYS-1203 `evo.Container` | Unreviewed | FR-040 | `group.go:16`, pending `container` test passes |
| ZYS-1370 ledger fold | Unreviewed | FR-046 | `internal/render/effects.go`, pending `ledger` test passes |
| ZYS-1046 elapsed format | Unreviewed | FR-042 | `internal/text/elapsed.go`, pending `elapsed` test passes |
| ZYS-1368 MCP typed dataflow | Unreviewed | FR-049 | `internal/agent/review/review_computed_get.go` (API-064), pending `mcp` test passes |
| ZYS-1369 MCP gap event | Unreviewed | FR-051 | `internal/agent/review/review_gap_event.go`, pending `mcpgap` test passes |
| ZYS-1049 `Writer` godoc | Ready for Development | FR-043 | `go doc . TaskHandle.Writer` documents the line-buffered sink and Capture ring |
| ZYS-1146 lone skipped tally | Ready for Development | FR-037 | `internal/render/disposition_items.go`; root `skipped_*_test.go` suite passes; verify the exact one-row fixture before closing |

### Required by the spec, ticket open — keep and schedule

| Ticket | Status | Spec area | Note |
| --- | --- | --- | --- |
| ZYS-831 release gate | Unreviewed | FR-054, SC-011 | The blocker for `v1.2.0`; must include zq canary and schema checks. |
| ZYS-1533 conclusion-time summary | Unreviewed | FR-047 | No API; G-05. |
| ZYS-1035 long-running Task umbrella | Unreviewed | FR-043…FR-045 | Umbrella is still needed for the daemon remainder. |
| ZYS-1050 clean stop | Unreviewed | FR-044 | Contract §33 already decides: clean stop, `[stopped]`, exit 0. Remove `needs-spec-decision`. |
| ZYS-1051 readiness | Unreviewed | FR-044 | Contract §33 specifies `Ready(detail)`; remove `needs-spec-decision`. |
| ZYS-1052 restart display | Unreviewed | FR-044 | Contract §33 specifies `Restarted(reason, attempt, nextBackoff)`; remove `needs-spec-decision`. |
| ZYS-1053 workers under a controller | Unreviewed | FR-045 | Remaining daemon design decision; keep `needs-spec-decision` only here. |
| ZYS-1043 bounded live tail | Unreviewed | FR-043 | Code has `LiveTail`; promote a contract-level test. |
| ZYS-1190 structural reorganization | Unreviewed | Constitution VI | No-semantic-change refactor; keep as a release-quality item. |
| ZYS-802 output projection epic | Unreviewed | FR-027…FR-037 | Cannot close while ZYS-945, ZYS-946, and ZYS-1533 are open. |
| ZYS-810 zq migration epic | Unreviewed | FR-052 | Parked items ZYS-824–827; release gate depends on the canary. |
| ZYS-811 MCP/release epic | Unreviewed | FR-048…FR-055 | Keep for release hardening. |
| ZYS-947 second consumer | Ready for Development | Post-1.x | Not a release blocker. |
| ZYS-945 metric aggregation via Fact | Ready for Development | Post-1.x | Consistent with the Fact rule; not 1.2. |
| ZYS-946 isolated Output / HTTP | Unreviewed | FR-031 | Isolated Output exists; verify the HTTP slice before closing. |
| ZYS-1177 root sibling name column / nested collections | Unreviewed | FR-032, FR-037 | Machine and rendering gap; keep. |
| ZYS-1002 live frame cost | Ready for Development | Quality | Perf only; keep. |
| ZYS-997, 995, 993, 992, 991, 989, 986, 983 | Ready for Development | Quality | Perf/flake/craft; keep. |
| ZYS-980 text-scan detectors to AST | Ready for Development | FR-049 | MCP depth; keep. |
| ZYS-1021 adopt ladder rungs | Ready for Development | FR-048 | Adoption guidance; keep. |
| ZYS-1018, 1019, 1020 adopt/reconciler detection | Unreviewed | FR-048 | Adoption coverage; keep. |
| ZYS-824–827 zq 0.5 migration | Unreviewed / Ready | FR-052 | Parked program; release gate depends on it. |
| ZYS-985 resource-claim Wait repro | Unreviewed | FR-012 | Post-1.1 investigation; keep parked until a repro fails. |
| ZYS-1250 Docker+zq sandbox | Unreviewed | Out of scope | Not Evo; do not use in release planning. |

### Contradicts the spec — cancel or amend

| Ticket | Status | Conflict | Recommended action |
| --- | --- | --- | --- |
| ZYS-1778 run-level `Output.Warn` / `evo.Warn` | Ready for Development | Contract "Not part of evo" says `Warn` must not exist; run-level warning is `Problem(..., Severity(SeverityWarning))`. | Cancel. If a run-level warning is still needed, file a Problem-severity capability, not a `Warn` name. |
| ZYS-1202 yaegi `symbols` package | Unreviewed | Contract §37 says yaegi symbols are not 1.2. | Cancel or park as post-1.x. |
| ZYS-1382 unify Tree/Find/Exec | Unreviewed | Contract §37 says Tree, Find, Download, Extract, Clone, and Checksum are not 1.2. | Park post-1.x; do not include in release gate. |
| ZYS-1024 PartialEffect rollback model | Unreviewed | Contract §30 says PartialEffect implies no rollback and no retry. | Cancel; rollback/compensation is a different product decision. |
| ZYS-1023 sustained-health windows | Unreviewed | Contract §33 defers supervision policy and sustained-health windows. | Park; keep out of 1.2. |
| ZYS-1204 Attempts | Canceled | Contract §37 says there is no retry container. | Correctly canceled; keep closed. |
| ZYS-1344 three-way Verify outcome | Unreviewed | Contract §30 defines `Verify` as one boolean read-only check. | Park post-1.x unless the contract is amended. |
| ZYS-1345 Blocked-gate idiom | Unreviewed | Not in 1.1/1.2 vocabulary or contract. | Park as a post-1.x design proposal. |

### Canceled but still required by the contract — reopen or amend

| Ticket | Status | Contract requirement | Action |
| --- | --- | --- | --- |
| ZYS-1044 Writer line log levels | Canceled | §33: INFO+ in tail, DEBUG only under `EVO_VERBOSE=1`. | Reopen or fold explicitly into ZYS-1035. |
| ZYS-1045 quiet timer | Canceled | §33: `· quiet <elapsed>` after 60s. | Code has quiet; close as implemented if the contract-level test is promoted. |
| ZYS-1048 non-TTY streaming projection | Canceled | §33: plain start/ready/log/stop, JSONL log events. | Reopen or fold into ZYS-1035; still absent. |
| ZYS-1047 refusal-as-Blocked rendering | Canceled | Not explicitly in §33. | Keep canceled unless the owner re-adds it to §33. |
| ZYS-1022 non-evo exit-code guidance | Canceled | A guide exists at `docs/guides/exit-code-fidelity.md`. | Correctly canceled. |

## 6. Recommended order

1. Reconcile `docs/contract.md` with the Linear contract, including section 37
   and the 1.2 scope table; add a drift guard.
2. Land the remaining 1.2 surface: daemon lifecycle (`Ready`, `Restarted`,
   `StoppedBy`), non-TTY stream and log levels, and conclusion-time summary.
3. Fix the two machine-output gaps (collection `progress`, misuse Problems) and
   remove `TaskSnapshot.Kept`.
4. Promote the pending conformance tests that are already green and close the
   implemented tickets with the command evidence above.
5. Cancel or park the contradictory tickets; remove stale
   `needs-spec-decision` labels where section 33 already decides.
6. Cut `v1.2.0` only after ZYS-831 is green, including the zq canary and
   JSON/JSONL compatibility.

## 7. Limits of this audit

- The zq checkout was not audited; FR-052 and SC-010 are reported as unverified,
  not passed.
- The Linear ticket list and bodies were read through the Linear MCP; no ticket
  was modified.
- The machine-output failures come from the repository's own pending
  conformance tests, not from an ad hoc script.
- The full suite passed on this host; a race-enabled or cross-platform run was
  not performed.
