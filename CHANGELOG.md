# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Fixed

- `Result.Err` carries the error every failed Task returned, in declaration
  order, so an embedding caller can match it with `errors.Is` instead of
  keeping a copy beside the run. Code that read a nil `Result.Err` as "the
  run's work succeeded" reads `Conclusion` for that; the CLI's `preview`
  command renders deliberately failing samples and no longer reports them as
  failures of its own.

- `Result.Err` carries the error every failed Task returned, in declaration
  order, so an embedding caller can match it with `errors.Is` instead of
  keeping a copy beside the run.

- `Execute` leaves SIGINT and SIGTERM handling to its embedding application, as
  documented. It still cancels declared work when the caller's context ends.
  `Main` continues to own signal handling for standalone programs.

## [2.0.0] - 2026-12-11

Evident Output 2.0 is a new contract: the public surface is exactly the
tables in [`CONTRACT.md`](CONTRACT.md). See
[`docs/migration/2.0.md`](docs/migration/2.0.md) for every removed 1.x symbol
and its replacement, and
[`docs/migration/1.1.md`](docs/migration/1.1.md) for the 1.1 upgrade guide.

### Removed

- `Init` and the package-level default output. Construction is
  `os.Exit(evo.Main(evo.Config{}, run))` with
  `func run(ctx context.Context, r *evo.Run) error`, or `evo.Execute` when the
  caller owns the context and the exit.
- `Config.Title` (now `Config.Name`), the `Output` option constructors
  (`To`, `AlsoWrite`, `KeepLastLines`, `Width`, `Clock`, `DryRun`; now
  `Config` fields), and the 1.x `Plain` and `Human` Options (now the `Output`
  selectors `Plain` and `Human`).
- `GroupHandle`, `SequenceHandle`, `TaskHandle` (now `Group`, `Sequence`,
  `Task`), quantity-first mutation verbs on Task, package-level `Wait`
  (`Task.Wait`, `Group.Wait` and `Sequence.Wait` are removed too: a Task
  returns its ending instead), and public `Snapshot` / `TasksSnapshot`
  (inspect `Result` and `Conclusion`).
- `Skipped`, `Reason` and `Kept` (now `evo.Exclude` and `Task.Verify`),
  `Capture` (now `Task.Writer`), `Basis` and `Fingerprint` (now `Inputs` and
  `Values`), `Files` (now `File`), `FSResource` and `LogicalResource` (now
  `EffectSpec.Path` and `EffectSpec.Resource`), `Strict` (misuse is always
  recorded in `Result`), and the `Print` family (now `Run.Text`,
  `Task.Writer` and `Run.ResultWriter`). Every removed name has a row in
  `docs/migration/2.0.md`, enforced by `TestMigrationGuideMapsEveryRemovedName`.
- **`TaskHandle.Next`, `TaskHandle.NextCommand`, `Output.Next` and
  `Output.NextCommand`** were removed with no aliases. A next step attaches
  only as the `evo.Next(evo.Action{Command: ...})` option on `Task.Problem`,
  `evo.Fail`, `evo.Refuse` or `evo.Exclude`, so it always belongs to the
  diagnostic it explains.

### Changed

- **Pooled workers:** the scheduler runs consecutive Tasks on one goroutine
  instead of starting one per Task, which is what keeps a 1,000-Task Group
  within 20 percent of v1.0.0's wall time. Reuse reads the
  `/sched/goroutines-created` runtime metric, which first exists in Go 1.27. On
  an earlier toolchain (the module still builds on Go 1.25) reuse is off and
  every callback runs on its own goroutine, as in 1.x: the same results, without
  the speedup.
- **Wire schemas:** one schema per document, named for its version. `evo.run`
  is `schema_version` `3.0` (`schema/run.v3.json`) and `evo.event` is `2.0`
  (`schema/event.v2.json`); the 1.x `run.v2.json` and `event.v1.json` are
  gone. In the generated schemas only the envelope's own `object` is the
  `evo.run` constant, so an effect's `object` validates as a string.
- **Already-mutated band:** each effect reads verb first, as the ledger says it
  (`deleted 1 branch`, `wrote cfg.txt`), not `1 branch deleted`; an operation
  that names its object no longer repeats its Task (`wrote cfg.txt`, not
  `write config: wrote cfg.txt`).
- **Plain and Human rendering:** a Group declared by `Build` keeps its own row
  with its items nested beneath it; a Problem tree ends on `└─`; an Excluded
  Task states its reason once; the `already mutated` line says `wrote
  cfg.txt` and `ran cp` instead of counting a path.
- **Four promises, one package each:** `internal/graph` decides when work
  runs, `internal/freshness` whether it needs to, `internal/change` what it
  changes, `internal/record` what happened, and `internal/project` how that
  is shown. See [`LAYOUT.md`](LAYOUT.md).
- **Two idioms:** specs are structs (`Config`, `FileSpec`, `ExecSpec`,
  `EffectSpec`); messages are summary first, then options (`Problem`,
  `Confirm`, `Fail`, `Refuse`). Work is always a function argument.
- `evo.Effect(ctx, EffectSpec{Verb, Object, Quantity}, fn)` and `evo.File`
  replace the 1.x mutation verbs. `Verb` is a closed set: `Create`, `Update`,
  `Delete`.
- Output is selected by `Config.Output` or `EVO_OUTPUT`
  (`human|plain|json|jsonl`); machine output is never inferred from a pipe.
- Every exported field and parameter names only `evo` or standard types:
  `Config.Debug` is a `slog.Leveler` (nil, the zero value, keeps the debug
  journal off; `EVO_DEBUG` fills it in and a level you name wins),
  `Action.Command` is argv, `EffectSpec.Resource` is a logical resource name,
  and `Clock`, `Terminal`, `Redactor`, `Process` and `FS` are interfaces a test
  can implement.
  `Detail` is both a `ProblemOption` and a `ConfirmOption`.
- `After` takes a `Predecessor`: only a Task, Group, Sequence or Computed.
  `Exclude` takes `ProblemOption`s like `Fail` and `Refuse`; `ProblemOption`
  and `ConfirmOption` are sealed. `CleanStop` names signals that end a Task
  Succeeded.
- **A Task with no `Define` is a refused declaration.** A Task still
  undefined at Finish ends NotStarted whatever Facts, Problems, Progress or
  `Verify` it carries (1.x settled it Succeeded), a Task `After` it names it as
  the one that stopped it, and the run fails by misuse: `ErrInvalidConfig` is
  joined into `Result.Err` and the exit code is 2, the same as a nil `Define`
  callback (`CONTRACT.md` section 7).
- **The band adds `· warned`** when the run itself recorded a warning, such as
  a manifest it could not save (the next run re-executes this one's work).
  `data.problems` in `evo.run` carries each such warning (`CONTRACT.md`
  section 4).
- `EffectSpec.Path` claims that path while the callback runs, so Effects on
  equal or nested paths wait for each other; an `EffectSpec` that sets both
  `Path` and `Resource` is `ErrInvalidConfig` and its callback never runs.

The public surface is exactly the `CONTRACT.md` tables. Names below changed
between the last 1.x release and 2.0; `docs/migration/2.0.md` maps each 1.x
spelling to its 2.0 replacement.

- **Added or newly declared:** `Build`, `CleanStop`, `Compute`, `Computed`, `Container`, `DefineOption`, `Effect`, `EffectSpec`, `ErrComputedUnordered`, `ErrExecOutputMissing`, `ErrPatchDoesNotApply`, `ErrStaleBasis`, `Exclude`, `Excluded`, `ExecResult`, `Execute`, `ExitCode`, `FS`, `Facades`, `Get`, `Predecessor`, `Human`, `JSON`, `JSONL`, `NonInteractive`, `Outcome`, `PartialEffect`, `Patch`, `Process`, `Refuse`, `Refused`, `Satisfied`, `State`, `Succeeded`, `Text`, `Verb`.
- **Present in 1.x and 2.0 with a changed signature or receiver:** `Action`, `After`, `Cancelled`, `Clock`, `Conclusion`, `Config`, `Confirm`, `Create`, `Define`, `Delete`, `Detail`, `Doing`, `Exec`, `ExecSpec`, `Fact`, `Failed`, `Fail`, `FileSpec`, `Group`, `Main`, `Next`, `Plain`, `Problem`, `Progress`, `Result`, `ResultWriter`, `Run`, `Sequence`, `SlogHandler`, `Summary`, `Suspend`, `Task`, `Terminal`, `Update`, `Verify`, `Writer`.
- **Removed:** `Add`, `Affected`, `AlsoWrite`, `App`, `AssumeYes`, `Attachment`, `Block`, `Blocked`, `Blockf`, `Bytes`, `BytesKind`, `Cancel`, `ChangesSnapshot`, `Close`, `ColorAlways`, `ColorAuto`, `ColorMode`, `ColorNever`, `Command`, `CommandSpec`, `ConclusionJSON`, `ConclusionState`, `ConfirmDetail`, `Context`, `Count`, `DataProjection`, `DebugAddSource`, `DebugConfig`, `DebugHistory`, `DebugLevel`, `DebugPane`, `DebugPaneOption`, `DebugPresentation`, `DebugPresentationHistory`, `DebugPresentationPane`, `Default`, `DefaultConfig`, `DefaultVisibleNames`, `Delay`, `Determinate`, `Diagnostics`, `Done`, `DryRun`, `EffectRecord`, `Empty`, `EncodeEventJSON`, `EncodeJSON`, `EncodeJSONL`, `EntityOption`, `EntityState`, `Err`, `ErrAlreadyResolved`, `ErrClosed`, `ErrConcurrentRunning`, `ErrDryRunDeclaredLate`, `ErrDuplicateKey`, `ErrDuplicateSiblingName`, `ErrExecExecutableNotFound`, `ErrExecOutputMissingAfterSuccess`, `ErrExecSpecMissingExecutable`, `ErrFilePathIsSymlink`, `ErrFilePathTypeMismatch`, `ErrFileSpecMissingPath`, `ErrFileUnmanagedContentsMissing`, `ErrInvalidProgress`, `ErrKeyAfterDefine`, `ErrLimitExceeded`, `ErrNoTaskContext`, `ErrNotStarted`, `ErrProgressRegression`, `ErrReasonSkipOnly`, `ErrReasonWrongTask`, `ErrRenderer`, `ErrTaskClosed`, `ErrTerminalWithoutSink`, `ErrUnresolvedTask`, `ErrWaitDeadlock`, `Error`, `Event`, `EventJSON`, `EventSchemaVersion`, `Evidence`, `EvidenceOption`, `EvidencePhase`, `EvidenceStream`, `EvidenceStreamCombined`, `EvidenceStreamStderr`, `EvidenceStreamStdout`, `ExitBlocked`, `ExitCancelled`, `ExitFailed`, `ExitOK`, `ExternalProjection`, `FSPath`, `FactRecord`, `Failf`, `Failure`, `Field`, `FileFS`, `Fingerprint`, `FingerprintValue`, `Finish`, `FixedClock`, `ForSkip`, `Format`, `FormatData`, `FormatExternal`, `FormatHuman`, `FormatJSON`, `FormatJSONL`, `GlyphProfile`, `Glyphs`, `GlyphsASCII`, `GlyphsAuto`, `GlyphsUnicode`, `GroupHandle`, `ID`, `Incomplete`, `Indeterminate`, `Init`, `IsCharDevice`, `JSONAction`, `JSONChanges`, `JSONCollection`, `JSONCommand`, `JSONDocument`, `JSONEffectRecord`, `JSONMessage`, `JSONOutputMeta`, `JSONPlan`, `JSONProblem`, `JSONProgress`, `JSONSchemaVersion`, `JSONTask`, `KeepLastLines`, `Kept`, `Key`, `Label`, `LevelDebug`, `LevelError`, `LevelInfo`, `LevelTrace`, `LevelUnset`, `LevelWarn`, `LiveSurface`, `Location`, `LogLevel`, `LogRecord`, `MaxEntities`, `MaxEvents`, `MaxEvidenceBytes`, `MaxFrameRate`, `MessageSnapshot`, `MirrorToDebug`, `MirrorToDiagnostics`, `MutationOption`, `Name`, `NewestFirst`, `NextCommand`, `NoColor`, `NoopRedactor`, `NotStarted`, `OldestFirst`, `OnTask`, `Option`, `PaneHeight`, `ParseFormat`, `Pending`, `PlainOptions`, `PlanSnapshot`, `Pluralize`, `PolicyFlag`, `PolicyHint`, `PreserveDebugTail`, `Print`, `Printer`, `Printf`, `Println`, `ProblemCodeDuplicateSiblingName`, `ProblemCodeVerificationUnsatisfied`, `ProcessCommand`, `ProcessOutcome`, `ProcessRunner`, `ProgressKind`, `Projection`, `ProjectionHuman`, `ProjectionJSON`, `ProjectionJSONL`, `ProjectionPlain`, `ProjectionStreamJSON`, `PublishedRelease`, `Push`, `Reason`, `ReasonOption`, `Record`, `RecordLabel`, `RecordName`, `Redact`, `Remove`, `RenderPlain`, `Resolution`, `ResolutionAlreadySatisfied`, `ResolutionExecuted`, `ResolutionNoWork`, `ResultStream`, `Runner`, `Running`, `SequenceHandle`, `SetDefault`, `Skipped`, `Snapshot`, `SourceLocation`, `StartPhase`, `StateBlocked`, `StateCancelled`, `StateChanged`, `StateFailed`, `StatePlanned`, `StateReady`, `StateWarning`, `Stdin`, `Step`, `Strict`, `SystemClock`, `TaskEvidence`, `TaskHandle`, `TaskSnapshot`, `TasksSnapshot`, `TaxonomyReason`, `TaxonomyRecord`, `TerminalDriver`, `TimeSource`, `Title`, `To`, `TruncateNames`, `Unwrap`, `Value`, `Verbose`, `Verbosity`, `VerbosityNormal`, `VerbosityVerbose`, `Visibility`, `VisibilityDelay`, `VisibilityNormal`, `VisibilityVerbose`, `Wait`, `Warn`, `Width`, `Write`, `WriteJSON`.
- **Removed (1.1 names the list above does not repeat):** `Basis`, `Capture`, `CaptureOption`, `CaptureStream`, `CaptureStreamCombined`, `CaptureStreamStderr`, `CaptureStreamStdout`, `EffectAdd`, `EffectCreate`, `EffectDelete`, `EffectInstall`, `EffectPush`, `EffectRemove`, `EffectUninstall`, `EffectUpdate`, `EffectVerb`, `ErrEffectCallbackMissing`, `ErrEffectObjectMissing`, `ErrEffectQuantityNotPositive`, `ErrEffectVerbInvalid`, `ErrInvalidPartialEffect`, `ErrInvalidResource`, `ErrNestedResourceAcquisition`, `ErrPatchBinaryUnsupported`, `ErrPatchDeleteUnsupported`, `ErrPatchMalformed`, `ErrPatchRenameUnsupported`, `ErrPatchUnsupported`, `Events`, `FSResource`, `FileSet`, `Files`, `LogicalResource`, `MaxCaptureBytes`, `ProblemSeverity`, `Resource`, `Severity`, `SeverityError`, `SeverityWarning`.
- **`ErrInvalidConfig` is exported** (`CONTRACT.md` section 7). Every declaration or spec Evo refuses (a misdeclared Task, `Compute` or `EffectSpec`) wraps it and is joined into `Result.Err`. `Create`, `Delete`, `Plain` and `Update` keep their spelling with a new meaning (`Verb` and `Output` constants).
- **`File`, `Exec` and `Patch` keep the 1.1 operations** (`File(ctx, FileSpec)`,
  `Exec(ctx, ExecSpec)`, `Patch(ctx, diff)`, which commits through `File`).
  Tree/Find/Download/Extract/Clone/Checksum are not evo (ZYS-1382 is not 2.0).
- **The renderer decides which rows deserve a line (no new API; callers just
  stop choosing):**
  - A `Group` or `Sequence` keeps its own row in Human and Plain, with its
    members indented beneath it, whether or not it has a `Summary`
    (`CONTRACT.md` section 8). A container's own Task folds into that row.
    JSON and JSONL nest the same members.
  - A finished no-op row (Succeeded with no work, or Satisfied, with
    no Summary, Problem, Fact, Progress, Action or effect) is hidden
    from human output when other content is visible, in a Group or, if
    proven already-satisfied by `Verify`, at the root. Never on a Failed,
    Refused or Cancelled run; never in JSON/JSONL.
  - `[planned]` and `[changed]` ledger rows print in Task declaration order,
    whatever order the Tasks finished in.
  - A cancelled run ends on a band that names what interrupted it,
    `[cancelled]  <name>  by user` (the cause is `Conclusion.Explanation`,
    also in JSON). When an Effect committed before the run stopped, a Failed
    or Cancelled run adds one line under the band,
    `!  already mutated: <summary>` (`CONTRACT.md` section 4). Exit code is
    130 for a cancelled run.

### Added

- **Outcomes:** `Succeeded`, `Satisfied`, `Excluded`, `Refused`, `Failed`,
  `Cancelled`, with exit codes 0, 0, 0, 1, 2, 130.
- **Endings:** `evo.Fail`, `evo.Refuse` and `evo.Exclude` as Task return
  values; `Task.Verify` resolves a Task Satisfied without running it.
- `Run.Confirm` with `Destructive` and `NonInteractive`; `Run.Suspend`.
- `Run.ResultWriter` writes the stdout data payload. Human and Plain runs now
  present on stderr and keep stdout for the payload; JSON embeds it as the
  `evo.run` document's `result` and JSONL streams `result.written` events.
- **`Run.Summary` on the wire:** the text `Run.Summary` prints is also the
  `summary` field of the `evo.run` document and of the `run.finished` event's
  payload, absent when the body never called it. Additive: `schema_version`
  stays `3.0` for `evo.run` and `2.0` for `evo.event`.
- **Ledger fold (ZYS-1370):** per-item Effects that share a verb and object
  under one Group/Sequence render as one `[changed]`/`[planned]` row for the
  highest container whose whole subtree records that same Effect
  (`[changed] centralize packages  updated 1,663 packages`), counted per item.
  JSON and JSONL still carry every per-item Effect. No API change.
- **`evo.Container`:** a node that can declare work beneath it (`Task`,
  `Group`, `Sequence`), satisfied by `Run`, `Group` and `Sequence`. A Task is
  never a Container.

### Fixed

- Plain output writes one durable line for the first `Task.Doing` call and
  thins later calls into milestones that carry the latest text, as CONTRACT
  says. Before, a loop naming each item wrote one line per call (1,000
  `Progress(i, n).Doing(name)` calls wrote 1,015 lines). `Progress` still
  streams once per milestone, and the 30-second heartbeat row shows the
  Task's latest count and `Doing` text (`• copy  499/1000  f0499  — 30s`).
- `schema/event.v2.json` binds every event type's `payload` and closes
  `type` to an enum of the 23 event types the runtime writes. Before, only
  `definition.finished` and `verification.observed` payloads were bound, and
  the other 21 types were `{"type": "object"}` with `type` any string. Each
  payload is now generated from its Go type in `internal/project/wire`, and a
  consumer validating strictly learns every field it may read. The change is
  additive-safe: no emitted line changes, and `schema_version` stays `2.0`.
- `schema/run.v3.json` accepts every real `evo.run` document under a stock
  draft 2020-12 validator. `task.activity` and `task.progress` are emitted as
  `null` when a Task has neither, but the schema declared them non-null;
  they are now `["string", "null"]` and `anyOf [progress, null]`. The
  documents are unchanged and `schema_version` stays `3.0`: the schema only
  widened to describe what was always written. The repo's own validator no
  longer treats `null` as matching any type, so the schema tests enforce what
  ajv or Python `jsonschema` enforce.
- A dry run judges each File and Exec in a Task against that operation's own
  record, as the real run does. A Task with several tracked operations
  planned the second one as `definition_changed` after a real run left it
  current, and a changed first operation made the second report
  `no_prior_record`. A dry run whose operations are all current now also
  emits `evidence.evaluated` (`phase` `after_definition`, `source`
  `operations`) and records the After evidence in `evo.run`, as the real run
  does; it emitted neither.
- A dry run no longer commits freshness records. It judged each File and
  Exec and then wrote the record a real run writes, so the next real run
  skipped work whose inputs had changed, or re-ran work that was current.
  A dry run only reads the records now.
- A `Get` from a grandchild goroutine, one that a goroutine of a callback
  started, is the callback's, as one from the callback's own goroutine is. An
  unordered callback's `Get` through one fails with `ErrComputedUnordered`.
  Attribution ends at a goroutine that exited before anything asked about it,
  and at one first seen after the run's allowance of lookups: eight for each
  callback running, shared by those running together, because the lookup that
  names a goroutine's creator runs before the work it speaks for is known
  (CONTRACT §2).
- A lone Excluded item under a Group's own Task folds into the
  Group's tally instead of printing as its own success row. A live Group that
  holds only nested Groups no longer paints `0/0 complete`. Opening a ledger
  section is O(log N), so one Effect per Task no longer grows
  quadratically.

## [1.1.0-rc.1] - 2026-09-30

Released as a release candidate. These entries sat in the 2.0.0 section; they describe the 1.1 API, which 2.0 replaced.

### Removed

- **`evo.ForSkip`, `evo.OnTask`, `evo.ReasonOption`, `ErrReasonSkipOnly`,
  and `ErrReasonWrongTask`** were removed (ZYS-1180 freeze). They only
  guarded how the removed `Kept` verb used a Reason. `evo.Reason(name)`
  takes only its name. Review rule API-064 flags the old calls.
- **`TaskHandle.Add/Create/Delete/Push/Remove/Update/Write`, `evo.Affected`,
  and `evo.MutationOption`** were removed with no aliases (ZYS-950). Opaque
  mutations use `evo.Effect(ctx, evo.EffectSpec{Verb, Object, Quantity}, fn)`
  inside `Define`; file state uses `evo.File`. MCP review (API-032) rewrites
  both removed call shapes; API-042/API-043 now check `evo.Effect` callbacks
  and `EffectSpec.Object`.
- **`TaskHandle.Done`** was removed with no alias (ZYS-812). Success resolves
  through `Define` (the callback returning `nil`); the text `Done(text)`
  carried is `TaskHandle.Summary(text)`, result metadata that never resolves
  the Task. MCP review (API-032) rewrites every call site for a 1.1 target.
- **`TaskHandle.Record`, `RecordLabel`, and `RecordName`** were removed with
  no record-only replacement (ZYS-812, ZYS-974). A mutation goes through
  `evo.Effect` (closed `EffectVerb` set), information through `Fact`, a file
  write through `evo.File`/`evo.Patch`. MCP review (API-061) names the exact
  replacement for each call shape.
- **`evo.ID`, `evo.StartPhase`, and `evo.EntityOption`** were removed with
  no aliases. `Task` is name-only, so no API accepted an `EntityOption`:
  both constructors built values nothing consumed. Stable identity is
  `TaskHandle.Key`; the first step is `Doing` chained after `Task`.
- The `ErrInvalidConfig` misuse hint no longer names Done's removed printf
  summary; it reads "configure After and Verify before Define, and Define
  each task once with a non-nil callback". The unresolved-task hint reads
  "call Define, Fail, Block, or Skipped on this task".
- **`Evidence` (the capture type), `EvidenceOption`, `EvidenceStream`,
  `EvidenceStreamCombined`, `EvidenceStreamStdout`, `EvidenceStreamStderr`,
  and `MaxEvidenceBytes`** were removed with no aliases (ZYS-1185). The
  replacement is `Capture` / `CaptureOption` / `CaptureStream` /
  `MaxCaptureBytes`. `TaskEvidence` and `EvidencePhase` stay.
- **`Warn`, `Blockf`, `Failf`, `TaskHandle.Step`, `TaskHandle.Kept`,
  `Failure.Next`, and `Failure.NextCommand`** were removed with no aliases.
  Warnings are `Problem(summary, Severity(SeverityWarning))`. Fail and Block
  are statements. Progress is `Progress(completed, total).Doing(item)`.
  Policy exclusions are `Skipped(Reason(...))`; kept counts are Fact/Summary.
- **Option constructors and `type Option`** were removed with no aliases
  (ZYS-1186 freeze). Construction is `Config` fields only: `AlsoWrite` is
  `io.MultiWriter` on `Stdout`; `To` is `Stdout`; `Diagnostics` is `Stderr`;
  `ResultStream` is `Result`; `Stdin` is `Stdin`; `Title` is `Title`;
  `Clock` is `Clock`; `Redact` is `Redactor`; `Terminal` is `Terminal`;
  `Runner` is `ProcessRunner`; `Plain` is `Plain`; `NoColor` is
  `Color: ColorNever`; `Strict` is `Strict`; `Width` is `Width`;
  `VisibilityDelay` is `VisibilityDelay`; `MaxEntities` is `MaxEntities`;
  `MaxEvents` is `MaxEvents`; `MaxFrameRate` is `MaxFrameRate`; `DryRun` is
  `DryRun`; `Glyphs` is `Glyphs`; `DataProjection` is `Format: FormatData`;
  `ExternalProjection` is `Format: FormatExternal`; `DebugLevel` is
  `Debug.Level`; `DebugAddSource` is `Debug.AddSource`; `DebugHistory` is
  `Debug.View`; `DebugPane` is `Debug.View = DebugPresentationPane`.
- **`EncodeJSON`, `EncodeJSONL`, `EncodeEventJSON`, `JSONDocument`,
  `JSONMessage`, `JSONOutputMeta`, `ConclusionJSON`, `JSONProblem`,
  `JSONTask`, `JSONProgress`, `JSONCollection`, `JSONChanges`, `JSONPlan`,
  `JSONEffectRecord`, `JSONAction`, `JSONCommand`, `EventJSON`,
  `JSONSchemaVersion`, and `EventSchemaVersion`** were removed from the
  public package (ZYS-1186). Machine output is `WriteJSON` / `FormatJSON` /
  `FormatJSONL`.
- **`KeepLastLines`, `MirrorToDebug`, and `MirrorToDiagnostics`** were
  removed from the public package. `MaxCaptureBytes` remains a
  `CaptureOption`.

### Changed

- **Spinner period** is 50ms, down from 80ms. The live frame must change at
  least every 100ms while work is Running; at 80ms, 20ms of timer jitter
  broke that bound under host load. 50ms leaves 50ms of headroom. No API
  change.
- **`EVO_OUTPUT=json` and `EVO_OUTPUT=jsonl`** (breaking): with no `Format`
  chosen, they now select `FormatJSON` (one `evo.run` document on stdout)
  and `FormatJSONL` (`evo.event` lines on stdout, streamed), with human
  output on stderr. They wrote the output.v1 `JSONDocument` and 0.4
  `EventJSON` lines, which carry no Facts and no Kept/Skipped records, so a
  machine consumer lost what human verbosity hides. The `evo.run` task
  gains `dispositions` (`{disposition, reason, name, causes}`), and the
  event stream a `disposition.recorded` event. With `FormatData` or
  `FormatExternal` chosen, `EVO_OUTPUT` keeps the output.v1 projection on
  stderr. See [`docs/migration/1.1.md`](docs/migration/1.1.md#evo_outputjson-and-jsonl-write-the-evorun-document).
- **`After` on a Group or Sequence** (breaking behavior): 1.0 counted an
  empty collection as done at once, so `out.Task("fetch").After(g)` wired
  before the loop that fills `g` started immediately. In 1.1 an empty
  collection named in `After` stays open until `g.Wait()`, a Wait on the
  dependent, or the end of the run closes it, and it waits for every
  child declared before then. A collection already populated when it is
  named is taken as declared: a child declared into it later never gates
  that edge. A Task declared into a Sequence step the Sequence has already
  moved past runs after the Sequence's latest step. To keep 1.0's timing,
  declare the children before the `After`, or call `g.Wait()` before the
  dependent should start. See
  [`docs/migration/1.1.md`](docs/migration/1.1.md#after-on-a-group-or-sequence-waits-for-its-members).
- **`TaskHandle.Fact(name, value string) *TaskHandle`** (breaking for method
  values and interfaces) returns the Task to chain like `Problem` and
  `Summary`: `var fact func(string, string) = task.Fact` and
  `interface{ Fact(string, string) }` no longer compile.
- **`evo.Exec(ctx, ExecSpec) (ExecResult, error)`** (breaking): it returned
  only `error`. Assign or discard the result.
- **`TaskHandle.Define(fn) *TaskHandle`** (breaking for method values and
  interfaces): it returned nothing; it now returns the Task so a call can
  chain, e.g. `task.Define(fn).Wait()`.
- **An unmanaged-mode `evo.File`/`evo.Files` write keeps the file's
  permissions**, and a new file gets `0666` less the umask. A content-only
  patch of a `0755` script no longer leaves it `-rw-rw-rw-`. An injected
  `Config.FileFS` keeps the v1.0 contract: `WriteAtomic` always receives a
  real permission (`0666` for an unmanaged create, which `os.WriteFile`
  masks by the umask), and an unmanaged rewrite now passes the file's
  existing mode instead of `0666`.
- **`KeepLastLines`, `MirrorToDebug`, and `MirrorToDiagnostics`** now
  return `CaptureOption` (ZYS-1185). `MaxEvidenceBytes` is `MaxCaptureBytes`.
- **A `Kept` record now concludes `warned` (contract §18).** Any Task that
  records `Kept(reason)` sets `Conclusion.Warned`, the `--json`
  `conclusion.warned` field, and the `· warned` band, so a run that kept
  items it was asked to clean no longer reads as a plain `ready`. A
  `Skipped` record renders `- skipped N (...)` and never warns.

### Added

- **`evo.Compute(task, fn) *Computed[T]` and `Computed[T].Get()`:** a Task
  that produces a value. `fn` is the Task's `Define`; its error fails the
  Task. Pass the `*Computed` to `After` on a Task, Group, or Sequence, in
  any container, and call `Get()` from what runs after it. A failed,
  blocked, cancelled, or skipped producer means its consumers never start
  (NotStarted). `Get()` before the producer settled records
  `ErrComputedUnsettled` with a remedy (a panic under `Config.Strict`) and
  returns the zero value. It is never a data race.
  Called from a Task or container builder that nothing orders after the
  producer (no `After` edge, and not a later step of the same Sequence),
  `Get()` records `ErrComputedUnordered` and returns the zero value. A later
  Sequence step may `Get()` an earlier step's Computed without `After`.
- **`GroupHandle.After`, `SequenceHandle.After`, and
  `GroupHandle.Define(func(*GroupHandle))` /
  `SequenceHandle.Define(func(*SequenceHandle))`:** a container declares its
  children once its predecessors succeed. The builder is topology only (no
  context, no error, runs once, must not `Wait`). If a predecessor failed,
  the builder never runs and the container settles NotStarted. Per-item
  Tasks declared inside work with `Skipped(evo.Reason(...))`. Declaring a
  Task, Group, or Sequence from inside a Task's `Define` callback records
  `ErrDeclaredInCallback`, whichever container it targets. Declare the
  children up front or from `Define` on the container instead.
- **Review rule EVO-EXIT-002:** flags `evo.Main(run)` written as a bare
  statement (or `_ = evo.Main(run)`). `Main` returns the exit code and
  never exits the process itself, so that program exits 0 after a failed
  or blocked run. The fix is `os.Exit(evo.Main(run))`. The README, the
  reference, the teaching ladder, and both skills said `Main` "exits the
  process itself"; they now say it returns the code.
- **Review rule API-063:** flags a `Verify` callback that returns a constant
  (`return true, nil`), inline or bound to a local: it observes nothing, so
  the row claims already-satisfied with no evidence.
- **`evo.Effect(ctx, EffectSpec, fn) error`:** the one way to perform an
  opaque mutation (a ref deletion, a push, an API change) inside `Define`.
  `EffectSpec{Verb, Object, Quantity, Resource}` names it; `EffectVerb` is
  a closed set (`EffectAdd`, `EffectCreate`, `EffectDelete`,
  `EffectInstall`, `EffectPush`, `EffectRemove`, `EffectUninstall`,
  `EffectUpdate`). Dry run records the plan and skips `fn`. Invalid specs
  fail with `ErrEffectVerbInvalid`, `ErrEffectObjectMissing`,
  `ErrEffectQuantityNotPositive`, or `ErrEffectCallbackMissing`.
- **`evo.PartialEffect(committed int, err error) error`:** an Effect
  callback returns it when only part of the work committed, so the ledger
  records exactly that subset (`ErrInvalidPartialEffect` for a bad count).
  It counts once, for the innermost Effect whose callback returned it; an
  outer Effect that passes the error up records nothing for it.
- **`Resource`, `evo.FSResource(path)`, `evo.LogicalResource(name)`:**
  declare what an Effect writes; overlapping claims wait for each other and
  the waiting row shows "waiting for <resource>". Acquiring a second
  resource inside a held one fails with `ErrNestedResourceAcquisition`;
  `ErrInvalidResource` rejects one that names no state (an empty path or
  name, or a relative path with no workspace to anchor it).
- **`evo.Patch(ctx, diff []byte) (FileSet, error)` and
  `evo.Files(ctx, FileSet) error`:** derive the desired files from a
  unified diff, then commit them through the same reconcile path as
  `evo.File`. `Files` refuses to overwrite a source that changed since the
  diff was read (`ErrStaleBasis`). Patch errors: `ErrPatchMalformed`,
  `ErrPatchDoesNotApply`, `ErrPatchUnsupported`, `ErrPatchDeleteUnsupported`,
  `ErrPatchRenameUnsupported`, `ErrPatchBinaryUnsupported`. A path beyond
  a symlinked directory fails with `ErrPatchUnsupported`; Patch never
  creates directories, so a file in a missing directory fails with
  `ErrPatchDoesNotApply` before anything commits. Patch applies the diff
  forward first, as `patch` and `git apply` do. Applying the same diff
  again is already satisfied, not a failure; when the file matches both
  sides of the diff, only this Task's own recorded result from its last
  Run counts as already applied.
- **`GroupHandle.Wait() error` and `SequenceHandle.Wait() error`:** wait for
  every descendant; `nil` only when every one ran and succeeded,
  `ErrNotStarted` when work never ran (including a Task nobody Defined).
- **`TaskHandle.Summary(text string) *TaskHandle`:** one line of result text
  for the terminal row. It never resolves the Task (it replaces
  `Done(text)`).
- **`ExecResult`:** what `evo.Exec` now returns: whether the child ran, its
  exit code, and its captured `Stdout`/`Stderr` (with `Truncated`).
- **`Output.Events() []Event`:** a copy of the durable event journal for
  `EncodeJSONL` and other machine projections.
- **`TaskHandle.Problem(summary string, opts ...ProblemOption) *TaskHandle`:**
  a Task can own zero, one, or many `Problem`s before it resolves,
  instead of a caller-invented `Task` per finding or every finding
  flattened into one `errors.New` string. Severity defaults to
  `SeverityError`: a nil `Define` return then settles Failed.
  `Severity(SeverityWarning)` never fails the Task. The `Problem` shows
  in `Snapshot` as soon as it is recorded.
- **`wire.EventProblemRecorded`:** distinct wire event for `Problem`
  accumulation (previously would have collided with `EventWarningRecorded`).
- **`ProblemSeverity`, `SeverityError`, `SeverityWarning`, and
  `Severity(ProblemSeverity)`:** a Problem's closed severity. Default is
  `SeverityError` (a nil `Define` return then settles Failed).
  `Severity(SeverityWarning)` uses the warning projection, does not fail
  the Task, and sets `Conclusion.Warned` with exit 0.
- **`Capture`, `CaptureOption`, `CaptureStream`, `CaptureStreamCombined`,
  `CaptureStreamStdout`, `CaptureStreamStderr`, `MaxCaptureBytes`, and
  `TaskHandle.Capture`:** retained stdout/stderr (ZYS-1185). Evidence now
  means only state-proof (`TaskEvidence`, `EvidencePhase`).

### Changed

- **Spinner period** is 50ms, down from 80ms. The live frame must change at
  least every 100ms while work is Running; at 80ms, 20ms of timer jitter
  broke that bound under host load. 50ms leaves 50ms of headroom. No API
  change.

- **`EVO_OUTPUT=json` and `EVO_OUTPUT=jsonl`** (breaking): with no `Format`
  chosen, they now select `FormatJSON` (one `evo.run` document on stdout)
  and `FormatJSONL` (`evo.event` lines on stdout, streamed), with human
  output on stderr. They wrote the output.v1 `JSONDocument` and 0.4
  `EventJSON` lines, which carry no Facts and no Kept/Skipped records, so a
  machine consumer lost what human verbosity hides. The `evo.run` task
  gains `dispositions` (`{disposition, reason, name, causes}`), and the
  event stream a `disposition.recorded` event. With `FormatData` or
  `FormatExternal` chosen, `EVO_OUTPUT` keeps the output.v1 projection on
  stderr. See [`docs/migration/1.1.md`](docs/migration/1.1.md#evo_outputjson-and-jsonl-write-the-evorun-document).
- **`After` on a Group or Sequence** (breaking behavior): 1.0 counted an
  empty collection as done at once, so `out.Task("fetch").After(g)` wired
  before the loop that fills `g` started immediately. In 1.1 an empty
  collection named in `After` stays open until `g.Wait()`, a Wait on the
  dependent, or the end of the run closes it, and it waits for every
  child declared before then. A collection already populated when it is
  named is taken as declared: a child declared into it later never gates
  that edge. A Task declared into a Sequence step the Sequence has already
  moved past runs after the Sequence's latest step. To keep 1.0's timing,
  declare the children before the `After`, or call `g.Wait()` before the
  dependent should start. See
  [`docs/migration/1.1.md`](docs/migration/1.1.md#after-on-a-group-or-sequence-waits-for-its-members).
- **`TaskHandle.Fact(name, value string) *TaskHandle`** (breaking for method
  values and interfaces) returns the Task to chain like `Problem` and
  `Summary`: `var fact func(string, string) = task.Fact` and
  `interface{ Fact(string, string) }` no longer compile.
- **`evo.Exec(ctx, ExecSpec) (ExecResult, error)`** (breaking): it returned
  only `error`. Assign or discard the result.
- **`TaskHandle.Define(fn) *TaskHandle`** (breaking for method values and
  interfaces): it returned nothing; it now returns the Task so a call can
  chain, e.g. `task.Define(fn).Wait()`.
- **An unmanaged-mode `evo.File`/`evo.Files` write keeps the file's
  permissions**, and a new file gets `0666` less the umask. A content-only
  patch of a `0755` script no longer leaves it `-rw-rw-rw-`. An injected
  `Config.FileFS` keeps the v1.0 contract: `WriteAtomic` always receives a
  real permission (`0666` for an unmanaged create, which `os.WriteFile`
  masks by the umask), and an unmanaged rewrite now passes the file's
  existing mode instead of `0666`.

- **`KeepLastLines`, `MirrorToDebug`, and `MirrorToDiagnostics`** now
  return `CaptureOption` (ZYS-1185). `MaxEvidenceBytes` is `MaxCaptureBytes`.

- **A `Kept` record now concludes `warned` (contract §18).** Any Task that
  records `Kept(reason)` sets `Conclusion.Warned`, the `--json`
  `conclusion.warned` field, and the `· warned` band, so a run that kept
  items it was asked to clean no longer reads as a plain `ready`. A
  `Skipped` record renders `- skipped N (...)` and never warns.

- **The renderer decides which rows deserve a line (no new API; callers just
  stop choosing):**
  - A `Group` with no `Summary` of its own renders no header row in human
    output; its children render as siblings. A live header stays while work
    is in flight because its `N/M complete` count is the Group's own
    progress. A `Sequence` keeps its header. JSON and JSONL keep the Group.
  - A finished no-op row (`Done`, resolved no-work or already-satisfied, with
    no Summary, Problem, Warning, Fact, Progress, Action or effect) is hidden
    from human output when other content is visible, in a Group or, if
    proven already-satisfied by `Verify`, at the root. Never on a failed,
    blocked or cancelled run; never in JSON/JSONL.
  - `[planned]` and `[changed]` ledger rows print in Task declaration order,
    whatever order the Tasks finished in.
  - A cancelled run renders `[cancelled] <subject>  by user` (the cause is
    now `Conclusion.Explanation`, also in JSON) and, only when an Effect
    committed, `! partial changes were applied before cancellation`. This
    replaces `! already mutated: ...` on cancelled runs; failed runs keep it.
    Exit code stays 130.

### Removed

- **BREAKING (ZYS-1182): `TaskHandle.Next`, `TaskHandle.NextCommand`,
  `Output.Next`, and `Output.NextCommand`** were removed with no aliases. A
  remedy attaches only as the `evo.Next(action)` / `evo.NextCommand(exe,
  args...)` option on `Problem`, `Fail`, or `Block`, so it always belongs to
  the diagnostic it explains. `TaskSnapshot.Actions` no longer carries caller
  remedies; read `Problems[].Actions` and `Warnings[].Actions`. A remedy with
  no failure behind it is a warning-severity Problem, which sets
  `Conclusion().Warned` (exit code stays 0). Confirm's policy hint now rides
  on its block Problem, so the `evo.run` JSON Problem carries it in
  `remedies`. MCP review (API-032) rewrites each call site as one edit, or
  keeps the review open with a placeholder or guidance when the receiver
  cannot be proven.
- **`evo.ForSkip`, `evo.OnTask`, `evo.ReasonOption`, `ErrReasonSkipOnly`,
  and `ErrReasonWrongTask`** were removed (ZYS-1180 freeze). They only
  guarded how the removed `Kept` verb used a Reason. `evo.Reason(name)`
  takes only its name. Review rule API-064 flags the old calls.
- **`TaskHandle.Add/Create/Delete/Push/Remove/Update/Write`, `evo.Affected`,
  and `evo.MutationOption`** were removed with no aliases (ZYS-950). Opaque
  mutations use `evo.Effect(ctx, evo.EffectSpec{Verb, Object, Quantity}, fn)`
  inside `Define`; file state uses `evo.File`. MCP review (API-032) rewrites
  both removed call shapes; API-042/API-043 now check `evo.Effect` callbacks
  and `EffectSpec.Object`.
- **`TaskHandle.Done`** was removed with no alias (ZYS-812). Success resolves
  through `Define` (the callback returning `nil`); the text `Done(text)`
  carried is `TaskHandle.Summary(text)`, result metadata that never resolves
  the Task. MCP review (API-032) rewrites every call site for a 1.1 target.
- **`TaskHandle.Record`, `RecordLabel`, and `RecordName`** were removed with
  no record-only replacement (ZYS-812, ZYS-974). A mutation goes through
  `evo.Effect` (closed `EffectVerb` set), information through `Fact`, a file
  write through `evo.File`/`evo.Patch`. MCP review (API-061) names the exact
  replacement for each call shape.
- **`evo.ID`, `evo.StartPhase`, and `evo.EntityOption`** were removed with
  no aliases. `Task` is name-only, so no API accepted an `EntityOption`:
  both constructors built values nothing consumed. Stable identity is
  `TaskHandle.Key`; the first step is `Doing` chained after `Task`.
- The `ErrInvalidConfig` misuse hint no longer names Done's removed printf
  summary; it reads "configure After and Verify before Define, and Define
  each task once with a non-nil callback". The unresolved-task hint reads
  "call Define, Fail, Block, or Skipped on this task".
- **`Evidence` (the capture type), `EvidenceOption`, `EvidenceStream`,
  `EvidenceStreamCombined`, `EvidenceStreamStdout`, `EvidenceStreamStderr`,
  and `MaxEvidenceBytes`** were removed with no aliases (ZYS-1185). The
  replacement is `Capture` / `CaptureOption` / `CaptureStream` /
  `MaxCaptureBytes`. `TaskEvidence` and `EvidencePhase` stay.

- **`Warn`, `Blockf`, `Failf`, `TaskHandle.Step`, `TaskHandle.Kept`,
  `Failure.Next`, and `Failure.NextCommand`** were removed with no aliases.
  Warnings are `Problem(summary, Severity(SeverityWarning))`. Fail and Block
  are statements. Progress is `Progress(completed, total).Doing(item)`.
  Policy exclusions are `Skipped(Reason(...))`; kept counts are Fact/Summary.

- **Option constructors and `type Option`** were removed with no aliases
  (ZYS-1186 freeze). Construction is `Config` fields only: `AlsoWrite` is
  `io.MultiWriter` on `Stdout`; `To` is `Stdout`; `Diagnostics` is `Stderr`;
  `ResultStream` is `Result`; `Stdin` is `Stdin`; `Title` is `Title`;
  `Clock` is `Clock`; `Redact` is `Redactor`; `Terminal` is `Terminal`;
  `Runner` is `ProcessRunner`; `Plain` is `Plain`; `NoColor` is
  `Color: ColorNever`; `Strict` is `Strict`; `Width` is `Width`;
  `VisibilityDelay` is `VisibilityDelay`; `MaxEntities` is `MaxEntities`;
  `MaxEvents` is `MaxEvents`; `MaxFrameRate` is `MaxFrameRate`; `DryRun` is
  `DryRun`; `Glyphs` is `Glyphs`; `DataProjection` is `Format: FormatData`;
  `ExternalProjection` is `Format: FormatExternal`; `DebugLevel` is
  `Debug.Level`; `DebugAddSource` is `Debug.AddSource`; `DebugHistory` is
  `Debug.View`; `DebugPane` is `Debug.View = DebugPresentationPane`.
- **`EncodeJSON`, `EncodeJSONL`, `EncodeEventJSON`, `JSONDocument`,
  `JSONMessage`, `JSONOutputMeta`, `ConclusionJSON`, `JSONProblem`,
  `JSONTask`, `JSONProgress`, `JSONCollection`, `JSONChanges`, `JSONPlan`,
  `JSONEffectRecord`, `JSONAction`, `JSONCommand`, `EventJSON`,
  `JSONSchemaVersion`, and `EventSchemaVersion`** were removed from the
  public package (ZYS-1186). Machine output is `WriteJSON` / `FormatJSON` /
  `FormatJSONL`.
- **`KeepLastLines`, `MirrorToDebug`, and `MirrorToDiagnostics`** were
  removed from the public package. `MaxCaptureBytes` remains a
  `CaptureOption`.

### Fixed

- A live Group holding more per-item Groups than the terminal has rows
  keeps its header with an `N/M complete` count of finished items, shows
  the failed, warned, running and pending items first, and folds the rest
  into one `…  N not shown` line. Each nested Group was given a share of
  0 rows and painted its own `…  1 not shown` line instead, the header
  disappeared, and the frame stopped changing, so it stopped repainting.
  A Group whose rows do not all fit keeps its header even after its work
  finishes.
- Building a live frame no longer walks every per-item Group it cannot
  show. Each collection keeps a running count of the Tasks below it, so a
  Group of 16000 per-item Groups runs about as fast under a live terminal
  as without one (it took 5m57s, with one frame gap as long as the run).
- `evident_output_review` with `kind=package` no longer reports MCP-017
  (partial, recheck) for a member a local type promotes from an embedded
  import (`type box struct{ sync.Mutex }` then `b.Lock()`), so correct
  code can end the review loop. It again reports a real undefined name
  such as `cfgg.Name` in a file with an unaliased import: an import's
  name is now guessed from its path (`gopkg.in/yaml.v3` is `yaml`,
  `go-git/v5` is `git`), and only an import none of whose guesses the
  file uses makes an undefined selector base ambiguous.
- A Fact on a kept or skipped item Task no longer breaks its Group's fold
  under verbose: the Group still shows one `! kept N (...)` tally, and the
  verbose item list shows each item's Facts at one column past the widest
  name. Each item rendered its own `✓ name  why ...` row and `! kept 1`.
- Review rule API-036 no longer rewrites a bare `task.Block(fmt.Sprintf(...))`
  or `task.Fail(fmt.Sprintf(...))` statement into `Blockf`/`Failf`, whose
  returned `*Failure` was then discarded and failed errcheck. It fires only
  when a return follows, and suggests one `return task.Failf(...)` (or, in a
  Define callback, `return fmt.Errorf(...)`).
- A warning's `evo.On(subject)` now renders on every human row
  (`✓ check jobs  ! job  x`, nested and run-level warnings too); it was
  dropped. The `evo.run` v2 task entry gains an optional `warnings` array
  of problem records (subject, detail, remedies), so a Task's warnings reach
  machine output; `schema/run.v2.json` declares it. The change is additive.
- A Task whose `Define` resolves it itself (`Kept`, `Skipped`, `Block`) is
  no longer re-checked against its `Verify` afterwards. A false `Verify`
  failed the Kept or Skipped Task `postcondition not satisfied` with exit
  2, and printed a spurious "resolve each task once" line under a Blocked
  one: a Task that chose not to converge has no change to verify. A
  `Define` that committed an Effect before calling `Kept` or `Skipped`
  did change state, so its `Verify` still runs and a false result still
  fails the Task. A `Define` that calls `Kept` or `Skipped` and then
  returns an error fails with that error and no misuse line.
- Review rule API-063 resolves a `Verify(check)` argument in the call's
  own scope. It keyed local function literals by name across the whole
  file, so an observing `check` was flagged constant when another function
  bound a constant `check`, and its "drop Verify" suggestion would delete
  a real postcondition.
- Under verbose, one Fact on one kept or skipped item no longer lists
  every item of its reason on its own line: only items with Facts get a
  row (at most three), and the rest fold into the bounded
  `a, b, c … +N more` list. A value-only Fact (`evo.Fact("", v)`) no longer
  renders with a stray leading separator.
- A live frame over a Group of many per-item Groups no longer snapshots
  every nested Task: nested collections project through the same row
  budget as flat children, so 16000 per-item Groups paint in about 20ms a
  frame instead of 651ms. A live body now examines at most one more nested
  Group than it has rows; the rest count toward `N not shown`.
- Package and directory review no longer reports MCP-017 `undefined: yaml`
  (partial, recheck required) for an unaliased import whose package name is
  not its last path element, such as `gopkg.in/yaml.v3` or
  `github.com/go-git/go-git/v5`. The MUST-loop could never end on such a
  package.
- Review rules API-034, API-036 and API-040 agree on one way to refuse
  inside `Define`: `return task.Blockf(...)`. API-034 and API-036 suggested
  `return fmt.Errorf(...)` for a `Block` site, which turned a `[blocked]`
  exit 1 into `[failed]` exit 2, and API-040 flagged `return task.Blockf`.
  Every `Block` rewrite now suggests `Blockf`, and API-040 flags only
  `Failf`.
- Under `Config.DryRun` or `Config.Preview`, a Task whose `Verify` is false
  and whose `Define` plans an Effect concludes `[planned]` with exit 0. It
  failed `postcondition not satisfied` with exit 2: the after-Define check
  observed state the skipped Effect never changed. A planned run now skips
  that check only for a Task that planned a mutation; a Task whose Define
  planned nothing is checked as a real run checks it, so a dry run still
  fails `postcondition not satisfied` with exit 2 when the real run would.
- A Task `Block`ed inside a Group or Sequence now concludes `[blocked]`
  with exit 1. It concluded `[ready]` with exit 0, because the Conclusion
  ignored a container whose derived state was Blocked; a container whose
  children all never started now marks the run partial, as a root Task does.
- A lone kept or skipped item under a Group's own Task folds into the
  Group's tally (`✓ branches  2 checked` / `! kept 1 (protected)`)
  instead of printing as its own success row. A live Group that holds
  only nested Groups no longer paints `0/0 complete`. Opening a ledger
  section is O(log N), so one Effect per Task no longer grows
  quadratically.
- A header-less Group's row whose name another visible row also shows is
  named by its container path (`g › build`), like a ledger section. Two
  failing `build` rows from two Groups used to print as identical
  siblings. A no-op Task is no longer kept visible because a same-named
  Task elsewhere owns a ledger section.
- A Task row states one headline wherever it sits: its Summary, with the
  count it reached when it failed mid-loop, else its first Problem. Under
  a Group header it used to show the first Problem and drop the count.
- A `[changed]`/`[planned]` section belongs to its Task, not its name. Two
  same-named Tasks in different containers (`alpha › prune`, `beta › prune`)
  used to merge into one row that summed both counts; each now gets its own
  row, shown with its container path when the bare name is ambiguous.
- Opaque Tasks no longer rewrite the manifest each time one settles once a
  File/Exec opened it, the drain no longer rescans the queue after every
  Task, and work Defined after `^C` settles `NotStarted` instead of hanging
  `Finish`.
- A manifest that cannot be saved is no longer silent. The run shows a
  `manifest not saved: <reason>` warning, and `Close` returns the write
  error. `Finish` now writes the manifest, so an `Init`+`Finish` caller
  that never calls `Close` keeps its history. File/Exec/Patch Tasks no
  longer write and fsync the manifest while holding the run lock: one
  background writer folds every commit since its last write into one
  write.
- A dropped `Output` is garbage again. A process-global table of public
  wrappers kept every `Output` ever created alive with all its state
  (about 4.7 MB per 2000-Task run), and a settled Task's heartbeat timer
  kept its `Output` alive for 30s after `Close`.
- A Group or Sequence child's Problems nest under the child's row. They
  started in the child's own glyph column and read as a sibling row.
- A duplicate sibling reads once: `✗ t  duplicate task name`, not the
  name and problem repeated three times, and the misuse line names it
  (`duplicate sibling name: t`). A root `Group` and `Sequence` with the
  same name are now duplicate siblings, as they already were when nested.
- An `evo.Effect` callback that resolves its own task as `Skipped`/`Fail`
  records no ledger row (and no misuse), and an interrupt that cancels a
  row mid-Effect keeps the committed record for "! already mutated".
- A remedy (`evo.Next(...)` / `evo.NextCommand(...)`) attached to a
  `Fail`/`Block`/`Problem`'s own `Problem` now reaches the run's Next-steps
  output — it was previously collected only from task-level `Next(...)`
  calls and silently dropped otherwise.
- `Wait` no longer hangs when what it waits on runs `After` a Task nobody
  Defined. That Task settles `NotStarted` and the Wait returns
  `ErrNotStarted`. A self-wait deadlock returns `ErrWaitDeadlock` even
  when unrelated rows are still undefined. A `Wait` on a Task nobody
  Defined settles it `NotStarted` too, and the error names it. How a Wait
  answers no longer depends on which Waits ran before it.
- A refused declaration (a duplicate name or key, the entity limit, a
  closed Output) no longer answers `Wait` with `nil`. Its `Wait`, and the
  `Wait` of a Group or Sequence it refused, returns `ErrNotStarted`
  wrapping the refusal, and `Define` on it is misuse instead of a silent
  drop.
- `MaxConcurrency` bounds every executing callback. A `Wait` called
  outside any callback runs work only in a free slot, the Task it awaits
  included, and otherwise waits for the pool; N goroutines that each
  Define+Wait their own Task run at most `MaxConcurrency` callbacks at
  once. A waiting callback still lends its own slot to the work it waits
  on. A goroutine a callback started that Waits while that callback blocks
  on it and every slot is held (the errgroup shape API-041 rejects) gets
  `ErrWaitDeadlock` naming API-041 instead of hanging.
- A Sequence's nested `Group`/`Sequence` is one step: it starts after the
  step before it ends, the step after it waits for all of it, and a failed
  step leaves the nested members after it `NotStarted`. A Sequence of n
  nested steps holds n predecessors, not n²/2.
- A `Group`/`Sequence` with a `Blocked` child snapshots as `Blocked`, not
  `Incomplete`, matching what Tasks `After` it and its `Wait` see.
- MCP `review` with `kind=package` honors `desired_version`, and an
  oversize request gets a JSON-RPC error instead of stopping the server.
  A clean multi-file package now reviews clean: only type errors in the
  package's own declarations report `MCP-017`, never an unloaded import.
  `kind=go` and `kind=package` with absolute paths, and conformance on a
  file, lint as the nearest `go.mod` pin, exactly as `kind=directory` does.

## [1.0.0] — Define as the scheduling boundary; File/Fingerprint; MainWith and Each removed

See [`docs/migration/1.0.md`](docs/migration/1.0.md) for the full upgrade guide.

### Added

- **`Task.Verify(func(context.Context) (bool, error))`:** a boolean, read-only
  pre-`Define` check — reporting the desired state already holds skips
  `Define` entirely and resolves `ResolutionAlreadySatisfied`.
- **`Task.Key(key string)`:** an advanced, refactor/rename-stable override
  for a Task's tracked identity, independent of its display name.
- **`evo.File(ctx, evo.FileSpec{...})`:** declarative managed-state file
  operations — create, rewrite on drift, no-op when already satisfied.
- **`evo.Fingerprint` / `evo.FSPath` / `evo.Value` / `evo.App`:** content-
  identity primitives for a `FileSpec.Basis`.
- **`Config.AppID` / `Config.StateDir`:** manifest namespace/location overrides.

### Changed

- **`RunFunc` is `func(context.Context) error`:** `evo.Run`, `evo.Main`, and
  `Output.Run` all pass/derive a `context.Context` into the run callback.
- **`evo.Run(ctx, run)` / `Output.Run(ctx, run)` return `Result`** (the
  finished `Conclusion` plus the application error), not a bare exit code.
  `Result.ExitCode()` replaces the old bare `int`. `evo.Main` is unchanged:
  it still returns only the derived `int`.

### Removed

- **`evo.MainWith`:** an `Isolated *Output` now calls its own `Output.Run`
  instead.
- **`Task.Each` / `Group.Each` / `Sequence.Each`:** declare one named child
  `Task` per item and submit it with `Define` instead.

## [0.5.0] — Group/Sequence/Each, Preview, object-first mutations

### Added

- **Group / Sequence / Each:** independent vs ordered collections.
  `Group(name).Each(items)` and `Sequence(name).Each(items)` yield a child Task
  per item; Define or a mutation verb submits the work. The first Each call
  seals the collection total.
- **Task.Define / Task.Wait:** Define submits work to the scheduler; Wait
  answers a waiter instead of hanging.
- **Preview:** `Config.Preview` is the plan before a confirm gate — same
  skipped callbacks and `[planned]` ledger as DryRun, announced with the
  caller's Subject instead of a `[dry-run]` tag.
- **Task.Step(completed, total, name):** count plus live-only item name under
  one lock.

### Changed

- Mutation verbs are object-first: `Delete(object, fn, opts...)` with
  `evo.Affected(n)` for quantity. Task is name-only: `Task(name string)`.
- Child-process chatter uses `task.Writer()`, not Evidence().
- Public `Output` / `TaskHandle` / `GroupHandle` / `SequenceHandle` are
  wrappers, not `engine` aliases — test helpers stay off `go doc`.
- `MainWith` / `ID` / `StartPhase` remain exported as superseded (Task name
  only; `Main` / `Output.Run`).

### Fixed

- `Config.Options` plus `Preview` now matches ordinary `Config{Preview: true}`:
  dry-run tense, planned header, callbacks do not run.

## [0.4.6] — RecordName streams at task resolution

### Fixed

- **RecordName rows** stream when the owning task resolves, not only at Finish.
- **adopt/review:** detect output facades; allow the exit-code fidelity pattern.

## [0.4.5] — honest MCP file reads

### Fixed

- **MCP `file`/`files`:** unreadable paths return `cannot read <path>` instead of
  a parser EOF. Builder/Buffer `fmt.Fprint` is not STREAM-003.

## [0.4.4] — MCP docs and adopt_plan

### Added

- **Docs through the server:** `list_sections` / `get_documentation`.
- **`adopt_plan`** inventory of non-evo output.
- Self-driving review loop (`next_action`, initialize instructions).

## [0.4.3] — blank line before ledger, live-path glyph spacing

### Fixed

- **Blank line before the ledger** (fixture-repo-retire-dryrun.md): `Plain()`
  and the progressive `Finish` path now separate the task block from the
  `[changed]`/`[planned]` ledger with a blank line, matching the separation
  the header already has.
- **Live-path glyph gap**: `DisplayUnit.Render` (the live/interactive row
  grammar) now uses the same single-space glyph-to-name gap the durable/plain
  projection already uses, so mid-run and at-rest rows agree.

## [0.4.2] — inline taxonomy tallies, single glyph-name spacing, annotation alignment

### Fixed

- **Inline Kept/Skipped taxonomy tallies**: `task.Kept`/`task.Skipped` tallies
  now render inline on the task's own row (the unified annotation model
  shared with `Warn`/`Fact`) instead of a separate nested line.
- **Single-space glyph gap**: the glyph-to-name gap collapses from two spaces
  to one everywhere a task/effect row renders.
- **Aligned annotation columns**: sibling rows' inline annotations and ledger
  verbs share one aligned text column via a one-cell margin.

Verified byte-for-byte against a live `repo-retire clean --dry-run` capture.

## [0.4.1] — dry-run header spacing, trailing-band suppression, census

### Fixed

- **Dry-run header spacing** (fixture-repo-retire-dryrun.md): `WriteDryRunMarker`
  joined the `[dry-run]` tag to its subject with two spaces; the fixture pins
  exactly one (`[dry-run] repo  <path>` — the second gap belongs to the
  subject text itself, not the marker). `TestP12_DryRunFixtureShape` and the
  `emitDryRunMarkerLocked` doc comment now match.
- **Trailing conclusion band suppression on a clean dry run**
  (fixture-repo-retire-dryrun.md: "NO ledger row for tasks/binaries with no
  effects"): when a dry-run's `Config.Subject` header rendered and the
  derived verdict is a pure `StatePlanned` (no failed/blocked/warned/
  partial/cancelled), the trailing `[planned]` band is now suppressed
  regardless of how many effect sections the run has — the header plus the
  per-section `[planned]` ledger rows already told the whole story. A warned
  dry run still prints its trailing `[planned · warned]` band unchanged.

### Added

- **`API-038`** MCP review rule/detector: `fmt.Sprintf(...)` passed to a
  method that is already printf-variadic itself (`Task`/`DisplayGroup`/
  `Sequence`/`Summary`/`Done`/`Warn`/`Doing`/`Skip`/`Failf`) should flatten
  into that method's own format + args. `API-036`'s `Warn` handling is
  removed as stale — it suggested a `Warnf` method that P1/P2 deleted; `Warn`
  now falls under `API-038` instead.

### Census

- Deletion census over the ~57 exported `*Option` constructors
  (`EntityOption`/`ProblemOption`/`EffectOption`/`EvidenceOption`/
  `ConfirmOption`/`DebugPaneOption`/`ReasonOption`/`Option`) plus the
  remaining `terminal`/`testkit` exports: zero DELETE verdicts. Every symbol
  has at least one of production wiring (e.g. `DebugAddSource` behind
  `Config.Debug.AddSource`), a documented example/guide reference, or live
  test/conformance-golden coverage. `zq`/`repo-retire` are pinned to
  v0.3.0/v0.3.1 — their silence on v0.4.0-era symbols (`Affected`, `Fact`,
  …) is expected (too new for that evidence), not a dead-code signal.

## [0.4.0] — caller reports effects; evo derives result; structural rename

The 13-problem redesign (evo-rec.md). Breaking throughout — pre-1.0, no
shims; every deletion below has zero call sites left in this repo.

### Breaking

- **Mutation verbs** (`Add`/`Delete`/`Create`/`Update`/`Remove`/`Write`/`Push`)
  are now `func (t *TaskHandle) Verb(object string, call func() error, opts
  ...EffectOption) error`: the caller reports the domain effect and runs its
  own callback; evo derives the ledger entry, tense, and pluralization.
  `evo.Affected(n)` supplies quantity (`object` stays a singular noun phrase).
  `call == nil` records without executing.
- **`TaskHandle.Warn`** is a non-terminal annotation (`TaskSnapshot.Warnings
  []Problem`), not a lifecycle state — `EntityState.Warning` is deleted.
  `· warned` is a conclusion-band modifier, derived from the field.
- **Deleted**: `TaskHandle.Unchanged`/`Unchangedf`, `StateUnchanged` and its
  `[unchanged]` band, `Output.Changes`, `Output.Plan` (types unexported; the
  read-only `ChangesSnapshot`/`PlanSnapshot` projections stay), every
  past-tense entry point (`Changes.Added`/`Updated`/`Deleted`/…, `Plan.*`),
  and every other exported presentation-decision API surviving the P13
  sweep.
- **`evo.Tasks`/`evo.Group`/`GroupHandle`/`Output.Tasks`/`Output.Group`** are
  replaced by `evo.Sequence` (ordered dependency; a failed child marks later
  children `NotStarted`) and `evo.DisplayGroup` (presentation-only;
  concurrent Running children expected) — both recursive via
  `.Task`/`.Sequence`/`.DisplayGroup`. Containers have no terminal methods;
  state is fully derived.
- **Timer**: one monotonic elapsed-time mechanism (`elapsedAfter = 5s` from
  first live paint) replaces the staleness heartbeat. Any unresolved row or
  unfinished container header gains `— Ns`; it never resets on
  Phase/Progress activity (a deliberate behavior change from v0.3.1).
- **`TaskHandle.Phase` → `TaskHandle.Doing`**, **`TaskHandle.PhaseWriter` →
  `TaskHandle.Writer`** (same semantics; `Writer` follows logrus's
  `Logger.Writer()`/zapio.Writer precedent). `StartPhase` (a run-level
  section header, a different concept) is unchanged.
- **`evo.Main(run func() error)` and `evo.MainWith(out, run)` no longer
  return an int** — they exit the process themselves through an injectable
  facade (still never `os.Exit` directly outside that facade). A new
  package-level `evo.Run(run func() error) int` mirrors `Output.Run` for a
  caller that needs the code without exiting.
- **`Output.AnyFailed`/`Output.AnyBlockedSoFar`** (and their package-level
  mirrors) are internalized — no consumer needed the mid-run question once
  `Run`/`Conclusion` existed.
- **Wire (JSON document schema 0.4)**: `JSONTask` gains `warnings`
  (mirrors `TaskSnapshot.Warnings`); `ConclusionJSON` gains `warned`. The 0.3
  wire silently dropped a warned task's annotations and had no run-level
  warned signal at all — a machine-consumer signal loss. `schema/output.v1.json`
  is rewritten to match (it had drifted to describe a 0.2 shape nothing
  still emitted) and is now validated by a real test
  (`TestWireSchema_RenderedDocumentValidates`) instead of sitting unreferenced.
  `EventSchemaVersion` bumps 0.2 → 0.3 to reflect the already-existing
  `task.warned` event type.
- **Facts (P8)**: `task.Fact(name, value)` and `evo.Fact(name, value)`
  (run-scoped) are Warn's info-severity sibling — a durable dim
  `"name  value"` annotation, never a lifecycle row, fire-and-forget.
  `evo.Warn(...)` (run-scoped) is added for symmetry with `TaskHandle.Warn`,
  feeding `· warned` without ever becoming a headline of its own.
  `TaskSnapshot.Facts`/`Snapshot.Facts`/`Snapshot.Warnings` (run-scoped)
  join the wire document.
- **Confirm gains a `›` input line** under the compact `?  <question>
  [y/N]` prompt (P11) — the typed answer lands on its own line instead of
  competing with the question and choices.
- **Dry-run header collapses to one line** (P12,
  fixture-repo-retire-dryrun.md): `Config.Subject` merges onto the
  `[dry-run]` marker's own line instead of streaming as a separate durable
  line. Task rows with an inline warning/fact and the effects ledger (a
  single-record subject) now align to a shared column —
  `[planned] branches   delete 2 local tips` instead of a header line plus
  an indented row underneath.
- **`ErrFinishing`** (deletion census): a dead sentinel with a misuse-hint
  branch but no producer anywhere in the repo — removed.

### Fixed

- **Evidence dedupe (P7)**: `task.Failf("install failed: %s",
  capture.Text())` — the anti-pattern user-13-problems.md Problem 7 names —
  previously rendered the retained evidence text twice (once folded into
  the caller's own summary, once again as Failf's auto-attached
  `EvidenceTail`). The render layer now skips the tail when the row's own
  summary already contains it. A new `EV-001` MCP rule/detector flags the
  call-site anti-pattern.

- Container-child warnings now fold into the run conclusion — a warned child
  under a `Sequence`/`DisplayGroup` was previously invisible to the `·
  warned` band and `Conclusion.Warned` (regression window during the P1/P2
  work, closed before release).
- A mutation verb skipped for a misuse reason (nil handle, nil Output, an
  already-resolved target) now always returns a sentinel error instead of
  silently returning nil with the callback never run.
- `Affected(n < 0)` is rejected as misuse; `Affected(0)`/zero-quantity paths
  no longer emit an effectless ledger section (the `[planned] repo-retire`
  empty-row bug class from the repo-retire dry-run fixture).

See `docs/reference.md`, `docs/guides/teaching-ladder.md`, and
`~/Desktop/evo-rec.md` for the full v0.4.0 surface.

## [0.3.2] — README rewrite, repo-structure cleanup

### Changed

- README rewritten quickstart-first (~100 lines): what/why, install, a
  runnable quickstart, a verbatim rendered sample, the exit-code table, and
  the entity-choice table. The prior wall of one-line reference paragraphs
  moved to `docs/reference.md`; `mise`/examples/CLI/machine-output/ANSI-driver/
  testkit walkthroughs moved to `docs/development.md`; the MCP server section
  moved to `docs/mcp.md`.
- External spec-golden and release-gate test files moved out of the module
  root into `conformance/goldens/` and `conformance/gates/` as their own test
  packages — the root directory now shows the library's shape instead of
  ~180 flat `.go` files. `version_drift_test.go` and the doctor-gated
  `PublishedRelease`/`VersionDrift` tests stay in root; internal (`package
  evo`) tests are untouched. `conformance/TRACEABILITY.md` and
  `docs/architecture/COMPLETENESS_MATRIX.md` paths updated to match.
- Extracted a shared `testkit.UnreadableStdin` helper (previously a private
  `panicReader` duplicated across a root test file and a moved golden test)
  so both sides of the boundary use one implementation.

No API, rendering, or wire-format changes; no behavior changes; test-list
parity verified (835 test names, before and after the move).

## [0.3.1] — universal live heartbeat

### Fixed

- The interactive live region could freeze mid-run: a Pending row never grew
  a heartbeat (`heartbeatSuffix` required a non-zero `ActivityAt`, which a
  never-started task never has), a Running task with `Progress(0, 0)` and no
  phase fell through to a bare glyph+name with no working text, the spinner
  animator stopped ticking the moment nothing was `Running` (an all-Pending
  frame never animates), and a collection header stayed on the static
  `-` (Incomplete) glyph whenever its unresolved child never called `Phase`.
- Every unresolved row actually painted in the live region — pending or
  running — now grows an automatic `— Ns` elapsed suffix once stale past
  ~10s (`waiting — 15s` for Pending, `working… — 15s` for a phase-less/
  progress-less Running row), anchored to the row's first live-region render
  rather than its declaration time. The spinner animator and a collection's
  header spinner now key off "any unresolved row rendered", not "any row
  Running" — evo-rec.md Problem 9.

## [0.3.0]

### The migration hazard: `Main` changed meaning

**If you call `evo.Main` today, read this first.** The old two-argument
`Main(*Output, func(*Output) error)` is now called **`MainWith`** — same
behavior, new name, no code changes needed beyond the rename. But **`Main`
itself now means something different**: it's a new, one-argument function
that runs against the package-level default instance instead of an explicit
`*Output`.

```go
// old (pre-v0.3.0)
out := evo.New(evo.Config{Title: "tool"})
os.Exit(evo.Main(out, run))            // two args: *Output, func(*Output) error

// new: same call, renamed
out := evo.New(evo.Config{Title: "tool"})
os.Exit(evo.MainWith(out, run))        // renamed, unchanged behavior

// new: the front door
evo.Init(evo.Config{Title: "tool"})    // first statement — arms first paint
os.Exit(evo.Main(run))                 // one arg: func() error
```

A mechanical `Main` → `MainWith` rename on every existing call site is
required before upgrading — the compiler will not catch the two-argument
call silently becoming a one-argument call, because the new `Main` also
compiles with a different (and incompatible) signature. There is no
mixed-arity overload; `go build` fails immediately on the old two-argument
call, which is the safe outcome, but grep for `evo.Main(` before upgrading
to confirm every call site was already migrated to `MainWith`.

### API unification: one entity, one constructor

**Item folds into Task.** `ItemHandle` was a zero-cost alias of
`TaskHandle` — there is one internal state model, one snapshot family
(`TaskSnapshot`; `ItemSnapshot` and `Snapshot.Items`/`Conclusion.Items` are
gone), and one JSON wire shape (schema `0.3`: the `"items"` key no longer
exists — every entity, including a fact-check resolved without ever
running, is a `"tasks"` row). `Output.Item`/`Scope.Item`/`ItemHandle` are
now removed with no shim — migrate to `Task`/`TaskHandle`. The v0.2.x
Item-only verbs `OK`, `Because`,
`WarnedBy`/`BlockedBy`/`FailedBy`, `Unknown`, and `Start` are deleted with
no shim — the fold is small: `OK()` becomes `Done()`, and `OK().Because(x)`
becomes `Done(x)` (the text moves to the verb's own argument). `TaskHandle`
gains `Warnf` for printf symmetry with `Donef`/`Failf`/`Blockf`.

```go
// old (pre-v0.3.0)
it := out.Item("no incumbent configuration found")
it.OK()
it.Because("no incumbent configuration found")

// new
out.Task("no incumbent configuration found").Done("no incumbent configuration found")
```

**`evo.Init` is the sole constructor.** `evo.New`, `evo.NewWithOptions`, and
`evo.MainWith` are deleted — no shim. `Config` gains two fields:
`Isolated bool` returns an independent `*Output` that never touches
package state (parallel tests, embedders holding their own instance —
`Output.Run(run)` replaces `MainWith`'s lifecycle for that instance);
`Options []Option` is the advanced raw-`Option` escape hatch that replaces
`NewWithOptions` (when set, ordinary `Config` fields besides `Title` are
ignored, and — matching `NewWithOptions`'s old behavior — `Init` never
arms first paint or installs the package-level default; a caller with
direct `Option` control is expected to control that explicitly).

```go
// old (pre-v0.3.0)
out := evo.New(evo.Config{Title: "tool"})
os.Exit(evo.MainWith(out, run))

// new
out := evo.Init(evo.Config{Title: "tool", Isolated: true})
os.Exit(out.Run(run))
```

- **API-032 extended**: the deprecated-spelling detector now also flags
  `Item(`, `.OK()`, `.Because(`, in addition to `evo.New(`/`MainWith(` in
  `main` — each finding carries a derived, identifier-substituted
  replacement (e.g. `out.Item(...)` → `out.Task(...)`).

### Added

- **New front door**: `evo.Init(Config)` installs a package-level default
  `*Output` (mirrors `slog.SetDefault`) and arms first paint before any I/O.
  Package-level `evo.Task`, `evo.Item`, `evo.Group`, `evo.Print`/`Printf`/
  `Println`/`Verbose`, `evo.Confirm`, and `evo.Reason` all delegate to it and
  never panic even if `Init` was skipped (a zero-`Config` instance is
  lazily created). `evo.Task(name)` and `evo.Item`/`evo.Group` are
  get-or-create: repeated calls with the same name return the same handle.
- **`evo.Group(name)`**: a thin front door over the existing `Tasks`
  collection with get-or-create children. Once a group child reaches
  `Failed` or `Cancelled`, every later-declared sibling still unresolved at
  `Finish` auto-resolves to `NotStarted` ("`-  <name>  not started`", dim,
  excluded from the Conclusion) — no caller code required. Explicit
  resolution before `Finish` always wins over the auto-resolution.
- **Mode-free mutation verbs**: `Config.DryRun` / `evo.DryRun()` declared
  once; `TaskHandle.Delete/Create/Update/Remove/Write/Push/Record/
  RecordName` render into the task's `Plan` (dry-run) or `Changes` (applied)
  section automatically — the imperative verb is used as-is for `[planned]`
  rows and conjugated to past tense for `[changed]` rows (an irregulars
  table plus a default `+d`/`+ed` rule). No call site ever flips its own
  tense. A `DryRun`-configured `Output` writes an unmissable
  `[dry-run]  no changes will be made` banner immediately at construction,
  and the Conclusion headline reads `Planned` even when the run has no Plan
  section.
- **`evo.Confirm(question, ...)`**: owns the whole ask-decide-resolve
  confirmation gate — quiesces the live region, renders a durable
  `?  <question>  [y/N]` line, reads one line via an injectable
  `Config.Stdin` facade, and resolves to `OK` / `⊘ declined` / `⊘ blocked by
  policy` (never a Go error, never `Failed`/`Cancelled`).
  `evo.Destructive()` marks a severe question (delete/remove/trash/retire/
  force) with an explicit "(destructive)" render cue.
- **Skip/keep taxonomy**: `evo.Reason("...")` (get-or-create, typo-safe once
  lifted to a var) plus `TaskHandle.Skipped(reason, name)` /
  `TaskHandle.Kept(reason, name)` accumulate records on the task model; the
  `!  skipped N  (a reasonA, b reasonB)` line is derived at render — never
  hand-assembled — so the reason partition mechanically sums to the
  headline count.
- **`TaskHandle.Each(items)` / `EachN(n)`**: owns absolute loop progress
  (`Progress(completed, total)`), sealed once discovery completes and never
  re-sealed or moved backward on manual retry.
- **`TaskHandle.PhaseWriter()`**: a line-buffered `io.Writer` that turns
  each completed line from a child process into the task's live `Phase`
  text while retaining every byte in the task's `Evidence` ring for
  `DetailTail` evidence. `Task.Evidence()` is get-or-create per task so
  `PhaseWriter` and a later `Evidence()` call share one ring. A live `Phase`
  left unrefreshed for ~10s auto-appends elapsed context (e.g.
  "pushing feat/a — 90s") so a stale spinner is never mistaken for silence.
- **`evo.TruncateNames(names, n)`**: bounds a slice-derived string before it
  reaches `Because`/`Detail`/`Phase`, so a large `strings.Join` can't flood
  the terminal the way unbounded Plan/Changes rows once did.
- **Glyph capability profiles** (`Config.Glyphs` / `evo.Glyphs(...)`,
  `auto|unicode|ascii`): the state-glyph vocabulary (including `⊘` Blocked
  and `■` Cancelled) downgrades to a tightened ASCII table on a non-UTF-8
  interactive terminal; non-interactive output keeps Unicode glyphs
  unconditionally. Selection measures terminal cell width, not rune count.
- **Two-axis conclusion algebra**: `Outcome` is
  `OK | Blocked | Failed | Cancelled`; a warning is not one of those four —
  it renders as its own `!` row and never overrides an otherwise-OK
  headline. It becomes the headline only when a warning is the only content
  in the run.
- **`out.Suspend(func() error)`**: clears the live region, holds it
  invisible for the whole call, and redraws after — for a child process
  that paints its own UI directly on the shared terminal (tty-passthrough).
  Captured or `PhaseWriter`-wired children never need it.
- **Printf-variadic entity names**: `evo.Task`, `Output.Task`, `Tasks.Task`,
  `evo.Group`/`Output.Group`, `Output.Item`, `Scope.Task`/`Scope.Item`, and
  `GroupHandle.Task` accept trailing `args ...any` — with args present, name
  is `fmt.Sprintf(name, args...)`; with none, name passes through unchanged
  (a literal `%` in a plain call site never misfires through `Sprintf`). An
  `evo.ID(...)` (or any other `EntityOption`) may sit anywhere among the
  args and still applies; get-or-create identity keys on the formatted name.
- **MCP review detectors API-032/API-033**: `API-032` catches every
  superseded spelling (`evo.New`/`MainWith` inside `main`, `evo.Cause`,
  `Capture`) with a derived one-line fix using the actual call site's
  identifiers, not just a pointer at the rule. `API-033` flags an entity's
  own name reused verbatim as its skip/verb argument (`out.Item(note).Skip(note)`)
  — the second occurrence carries no information the count/reason partition
  doesn't already show.
- **`TaskHandle.Run(cmd *exec.Cmd) error`**: the subprocess facade —
  sets the task's `Phase` to the command's basename if none is set yet,
  wires `cmd.Stdout`/`cmd.Stderr` through the same `Evidence`/`PhaseWriter`
  plumbing (retained, redacted, live phase per line, `DetailTail` evidence
  on failure), tees rather than replaces any writer the caller already
  wired, and returns the subprocess error verbatim — `Run` never resolves
  the task; the caller still chooses `Done`/`Fail`. `Run` doesn't touch
  `cmd.Stdin` and doesn't `Suspend`; tty passthrough stays the explicit
  `Suspend` path.

### Changed

- **`Task` → `TaskHandle`** (pre-1.0 API break): the old type name is freed
  for the new package-level `Task` function. Update any type reference
  (e.g. `func f(t *evo.Task)` → `func f(t *evo.TaskHandle)`); method calls
  on the returned value are unaffected. (`ItemHandle` later became a
  zero-cost alias of `TaskHandle` — see "API unification" above.)
- **`Visibility` constant `Verbose` → `VisibilityVerbose`** (pre-1.0 API
  break): frees the `Verbose` identifier for the new package-level
  `evo.Verbose()` function. `evo.Print*` visibility gating is otherwise
  unchanged.
- **`Main` re-signature — see "The migration hazard" above.**
- **Verb-return redesign: `Fail`/`Block` are statement-form; `Failf`/`Blockf`
  return a `%w`-wrapped error** (pre-1.0 API break, supersedes the
  error-returning `Fail`/`Block` from the previous unreleased iteration):
  `TaskHandle.Fail`, `TaskHandle.Block`, `ItemHandle.Fail`, and
  `ItemHandle.Block` now return nothing, so a bare `task.Fail("summary")` is
  errcheck-clean and no longer needs `_ =`. `Failf`/`Blockf` use `fmt.Errorf`
  semantics: `return task.Failf("validate policy manifest: %w", err)`
  builds and returns the error in one line — a trailing `": %w"`/`", %w"`
  splits the formatted text into the rendered summary (the text before) and
  an evidence line (the wrapped error's text); without a trailing `%w` the
  whole text is the summary and a `%w` placed elsewhere still feeds
  evidence. `TaskHandle` gains `Block`/`Blockf` (a task can now terminate
  `Blocked`, exit 1, same as `Item`). Both `Fail`/`Block` and their `f`
  variants stay nil-receiver safe.
- **`evo.Cause` is removed** (pre-1.0 API break): it no longer affected the
  returned error since `Fail`/`Block` are statement-form. There is no shim;
  migrate to `Failf`/`Blockf`'s trailing `%w`.
- **`Capture` renamed to `Evidence`** (`Task.Evidence`/`Item.Evidence`/
  `Output.Evidence`): "Stdout" would lie as a name since it also takes
  stderr and combined writes. `TaskHandle.Run` and `PhaseWriter` now build
  on `Evidence` internally. The `Capture` type alias and its three accessor
  methods (`TaskHandle.Capture`/`Output.Capture`) are removed (pre-1.0 API
  break) — there is no shim; migrate to `Evidence`.
- **`Item`/`ItemHandle` and the `CaptureOption`/`CaptureStream*`/
  `MaxCaptureBytes`/`UsageError` compatibility aliases are removed**
  (pre-1.0 API break): `deprecated.go` is deleted in full. `Output.Item`,
  `Scope.Item`, the package-level `evo.Item`, and `ItemHandle` have no
  shim — migrate to `Task`/`TaskHandle`. `CaptureOption`, `CaptureStream`,
  `CaptureStreamCombined`/`Stdout`/`Stderr`, and `MaxCaptureBytes` have no
  shim — migrate to `EvidenceOption`, `EvidenceStream`,
  `EvidenceStreamCombined`/`Stdout`/`Stderr`, and `MaxEvidenceBytes`.
  `UsageError` (orphaned after `ParseColorMode`'s removal) is deleted with
  no replacement.
- **`Problem`'s label/value attachment type renamed `Evidence` → `Attachment`**
  (pre-1.0 API break, forced by the rename above): `Problem.Evidence` keeps
  its field name; the element type is now `evo.Attachment`. This type had
  zero real producers (no `ProblemOption` ever constructed one), so there is
  no deprecated shim — a genuine collision with the process-output sink
  claiming the more central `Evidence` name.
- **`TaskHandle.Skipped`/`Kept` accept a trailing `errs ...error`**: causes
  render as one bounded evidence line under the count row (first cause +
  `"(+N more)"`), full list under `Verbose`; the `(reason, name)`
  aggregation key is untouched. Zero `errs` (every existing call site)
  renders no evidence line.
- **`evo.Reasonf(format, args...)`**: printf-formatted `Reason` name,
  same get-or-create identity rule as `Reason`.
- **Printf-name symmetry**: `Scope.Task`, `Scope.Item`, and
  `GroupHandle.Task` now accept trailing `args ...any` like `Output.Task`/
  `Item` and the package-level facades.
- **Quantity type symmetry: `Changes`/`Plan` mutation verbs and `Record`/
  `RecordName` now take `int`** (pre-1.0 API break), matching the `int`
  quantity `TaskHandle` verbs already took: `Changes.Added/Updated/Removed/
  Deleted/Pushed/Record` and `Plan.Add/Update/Remove/Delete/Push/Record`.
  A caller passing an untyped literal or `len(x)` is unaffected; a caller
  with an explicit `int64(...)` cast at the call site needs to drop the
  cast.

### Fixed

- `writeCollection` renders every resolved child (including `Done`) with
  its summary instead of collapsing to one parent line — group evidence no
  longer disappears once it scrolls out of the live region.
- Plan/Changes effect rows are bounded to a configurable maximum with a dim
  overflow line; the snapshot still retains every record.
- The in-flight `Running` phase/current item is no longer dimmed in plain
  and live projection; dim stays reserved for pending/not-started/evidence/
  overflow rows.
- `already mutated: ...` now renders on `Cancelled`/`Failed` conclusions,
  derived from the Changes ledger (never caller-assembled), with a `none`
  fallback for an empty ledger.
- **An explicit `evo.Detail` is never silently discarded by an explicit
  `output.DetailTail()` on the same `Fail`/`Block` call** (`Problem` gains an
  `EvidenceTail` field): previously whichever `ProblemOption` applied last
  won, silently overwriting the other. Now both render — Detail first, the
  evidence tail as an additional evidence line underneath — regardless of
  argument order. Fixing this also closed a real deadlock: the existing
  evidence auto-attach in `finishTagged` now also skips when `EvidenceTail`
  is already set, so it never re-enters `Evidence.detailText` (which, for a
  pending/unterminated-line tail, calls back into the owning `Output`'s
  redactor lock) while already holding that same lock.
- The ledger's render-time pluralizer (`evo.Pluralize`) no longer blindly
  appends "s" to a glob/path/symbol object: only an object that reads as
  ordinary English words (letters and spaces) is pluralized, so `Delete(2,
  "stale origin/*")` renders `"stale origin/*"` instead of the mangled
  `"stale origin/*s"`. The irregulars table (`package in .venv`, etc.) is
  unaffected — it is checked first.

### Fixed (gate-1 review wave)

- `testkit.Screen` is now safe for concurrent use (`-race` clean); it
  previously raced on every live/durable/final write against its own
  accessors.
- `Confirm`'s abort channel is registered at gate creation, not lazily
  inside the stdin read — a `^C` arriving before the prompt is written can
  no longer be swallowed (the gate would hang on stdin with nothing left to
  unblock it).
- A caller-supplied `Terminal(...)` (`Config.Terminal`, or the advanced
  `Options` path) sharing a stream with `primary` is now detected via the
  driver's own `Sink()`, closing the `examples/terminal-driver` double
  conclusion-band bug.
- `Finish` now honors `AlsoWrite` on interactive runs — an `AlsoWrite`
  mirror previously got nothing when the run had a live terminal.
- An unresolved `Task` that recorded at least one mutation effect
  (`Delete`/`Create`/...) but was never given a terminal verb now
  auto-resolves `Done` instead of silently flipping the exit code to
  failure. Any misuse that still changes the exit code now renders one
  line naming the task and the misuse — an exit code can no longer
  contradict everything the printed band showed.
- `TaskHandle` mutation verbs (`Delete`/`Update`/`Remove`/`Push`/`Record`/
  `RecordLabel`) take `int`, not `int64` — `Delete(len(x), "...")` now
  compiles without a manual conversion.
- `doc.go`'s adoption ladder: rung 5 shows `evo.Reason("...")` inline
  instead of a bare `reason` parameter name; rung 4 clarifies `Each` is
  `[]string`-only and shows `EachN(len(items))` for any other slice type.
- `evo.AnyBlocked()` / `evo.AnyFailed()` package-level facades on the
  default instance, matching `evo.Task`/`evo.Group`/`evo.Print*`.
- Plain-mode `Running` progress now streams a durable line per milestone
  (thinned for large totals) instead of once and then silence, and always
  streams the final `n/n`. A plain-mode Running row no longer shows a
  frozen spinner-alphabet frame — it has its own static glyph now.
- `Task.Warn`/`Warnf` are void, matching `Fail`/`Block` — no fluent chain.
- `Each`'s bare item-name phase no longer forces its own durable line when
  the loop body sets its own `Phase` before the next paint — only the
  body's phase text streams, not both.
- `Task.Run` no longer publishes a shell wrapper's own basename ("sh") as
  a placeholder phase; it reads the meaningful command from the wrapper's
  `-c`/`-Command` script instead, or defers to first output.
- An anonymous top-level `Output.Failf`/`Cancel` (no Task, no
  `Config.Title`) now always renders its `[failed]`/`[cancelled]`
  conclusion band — it was being incorrectly treated as a redundant echo
  of a caller-declared Task's own row and suppressed. Its synthetic
  fallback task name is now the caller's own executable basename instead
  of the generic literal `"command"`.
- `Output.Subject(text)`: a post-Init setter with the same one-shot
  durable-line semantics as `Config.Subject`, for a caller who doesn't
  know the subject text until after `Init` (but still before other I/O).
- Mutation-verb `object` arguments (`Delete`/`Update`/`Remove`/`Push`/
  `Record`/`RecordLabel`, and `Changes`/`Plan`'s `Added`/`Updated`/
  `Reused`/`Removed`/`Add`/`Delete`/`Revoke`) are now always singular
  (`"branch"`, not `"branches"`) — the ledger derives the correct plural
  from the recorded quantity at render time. `evo.Pluralize` stays
  exported for prose outside the ledger. Existing goldens that passed an
  already-plural object updated to singular.
- `evo.ConfirmDetail(lines...)`: context lines rendered under Confirm's
  "? question [y/N]" prompt.
- `evo.PolicyFlag(flag)`: fills the non-interactive policy hint's
  executable from the caller's own identity (`Config.Title`, or I2's
  executable-basename fallback) instead of the caller hand-composing
  `PolicyHint(os.Args[0], flag)`. `PolicyHint` stays for a foreign tool.
- `TaskHandle.NextSelf(args...)`: a self-referencing remedy command
  ("rerun with --apply") that resolves its own executable from the same
  identity source as `PolicyFlag`, instead of restating the binary via
  `NextCommand`. `NextCommand` stays for a foreign tool (the majority).
- `TaskHandle.Unchanged(summary)` / `Unchangedf(format, args...)`: a Done
  resolution explicitly tagged "checked, nothing needed to change". A run
  made entirely of `Unchanged` tasks (and, for a `Tasks`/`Group`
  collection, entirely `Unchanged` children) concludes `StateUnchanged`
  instead of the generic `StateReady` an ordinary `Done` gets.
- `Output.DeclareDryRun()`: a bounded late setter for a caller who doesn't
  know `DryRun` until after `Init` (e.g. resolved from a flag) — misuse
  (`ErrDryRunDeclaredLate`) once any durable row has already streamed,
  since it could not retroactively reflect the switch. No argv-sniffing
  helper; the caller decides and calls this explicitly.
- `evo.Init` is now variadic (`Init(configs ...Config)`): `evo.Init()`
  (zero args) builds an ordinary default instance — `construct.go`'s
  zero-config doc example is real, not a `Config{}` literal in disguise.
- Docs: the agent catalog's `Item`/`ItemHandle` mentions removed from
  prose and `Concepts` (C1) — those were deprecated v0.2.x shims (now
  removed in full) the catalog was contradicting by teaching them
  alongside `Task`. `Tasks` vs `Group`'s independent-vs-sequential split
  now gets one explicit sentence (C13).
- **Breaking**: `Config.ForcePlain` and `Config.NonInteractive` collapsed
  into one `Config.Plain` field; the `NonInteractive()` Option is gone —
  use `Plain()`. Every prior read site combined the two with OR, so there
  was never a distinct behavior between them to preserve (C3).
  `PlainOptions.NonInteractive` deleted too — proven a no-op, since
  `RenderPlain` always forces plain mode regardless of it (C2).
- **Breaking**: `evo.Int`/`evo.String`/`evo.Duration` field-builder
  helpers deleted (zero callers beyond their own package; construct a
  `Field{Key: ..., Value: ...}` literal directly). The `Field` struct
  stays (C8).
- **Breaking**: the `At(path, line, column)` `ProblemOption` is renamed
  `Location(...)` — it shared a name with `Output.At(visibility)`,
  confusing autocomplete and readers alike. The `Location` struct is
  renamed `SourceLocation` so the constructor function could keep the
  `Location` name without colliding with its own return type;
  `Problem.Location`'s field name is unchanged (C5).
- **Breaking**: `TaskHandle.Advance`/`Progress64` deleted. `Progress`
  (absolute, `int`), `Bytes`, `Step`, `Each`, `EachN` are the surviving
  progress API — `Advance`'s delta shape double-counted on retry, and
  `int` is 64-bit on every platform this library targets, so `Progress64`
  had no int-range problem left to solve (C7). `agent/rules`' DOM-017
  guidance now shows `Each` instead of `Advance` as the good-code example
  (C4).
- **Breaking**: `Output.AnyBlocked()` (and the package-level facade) are
  renamed `AnyBlockedSoFar()` — a live, mid-run check, distinct from
  `Conclusion.AnyBlocked()`'s final-verdict question. The two shared one
  name despite answering different questions at different times (C12).
- Docs: `Config.Isolated`'s field prose now cross-references `Options` —
  it is not consulted on that path (I1 already fixed the reverse
  cross-reference). `Width`/`VisibilityDelay` reviewed, no change needed
  (C14).
- **Breaking**: `Visibility`'s zero member is renamed `VisibilityNormal`
  (was the bare `Normal`) — consistent with its sibling
  `VisibilityVerbose`, which the enum already used. `EntityState`'s own
  members stay bare (documented, not renamed): a `State*` prefix would
  collide outright with `ConclusionState`'s existing `StateFailed`/
  `StateBlocked`/`StateCancelled`/`StateWarning` constants, and renaming
  those instead would ripple into the JSON wire and every golden (C11).
- **Breaking**: one printf-variadic text spelling across the API —
  `Done`, `Unchanged`, `Warn`, `Task`, `Group`, `Tasks`, `Changes`,
  `Plan`, `Reason`, `GroupHandle.Summary`, `Tasks.Summary` all accept
  optional `fmt.Sprintf` args now, and their `*f` duplicates
  (`Donef`, `Unchangedf`, `Warnf`, `Taskf`, `Itemf`, `Tasksf`,
  `Changesf`, `Planf`, `Reasonf`, `Summaryf` ×2) are deleted. `Failf`/
  `Blockf` are the only surviving `*f` methods (distinct `%w`+
  `*Failure` semantics; `Fail`/`Block` stay non-printf statements).
  `Done`/`Unchanged` keep their zero-arg convenience call
  (`task.Done()`) and never run a literal one-string summary through
  `Sprintf`, so an existing `"%"` in a caller's text still survives
  untouched — only a call with additional args formats. `agent/review`'s
  API-028 detector and `agent/rules`' API-028 entry retargeted to
  `Failf`/`Blockf`, the only methods left in that family (C6).
- **Breaking**: census deletion pass (C8) — every symbol below had zero
  real callers beyond its own package, or a strictly better surviving
  alternative:
  - `Evidence.TaskName`/`Lines`/`Tail` deleted; `Text()` covers the bare
    (no-limit) case every real caller used.
  - `Changes.Moved`/`Reused` and `Plan.Move`/`Retain`/`Revoke` deleted —
    `Record`/`RecordName` cover the same ground (C10's unified verb set).
  - `Output.Snapshots()` (the streaming channel) and its internal
    plumbing deleted; `Output.Snapshot()` (poll-based) is the surviving
    accessor.
  - `Output.Explain()` deleted (and the now-dead pre-Finish
    `Conclusion.Explanation` carry-over it existed to support).
  - `WriteJSON`/`WriteJSONL` and their inert `JSONOptions`/`JSONLOptions`
    parameter types deleted; `EncodeJSON`/`EncodeJSONL` (now without the
    unused options parameter) are the surviving encoders — a caller
    writes the bytes themselves.
  - `DetailTail` the free function deleted; `Evidence.DetailTail()` the
    method is the sole spelling.
  - `ParseColorMode` deleted (trivial enough for a caller to inline).
  - `Output.Verbose()` deleted; `Output.At(VisibilityVerbose)` (or
    `evo.Verbose()` on the default instance) is the surviving spelling.
  - `FinalPlain()` deleted, along with the internal cache it read from
    (dead once nothing outside the package needed it) — a caller
    reconstructs the same text via
    `RenderPlain(out.Snapshot(), PlainOptions{...})`.
  - `Int`/`String`/`Duration` field-builder helpers deleted (`Field`
    struct stays) — see above.
  - `ColorLevel`, `CapabilityProfile`, `DetectCapabilities` unexported
    (no external caller); the internal, always-write-never-read
    `projectionPolicy` enum this pass surfaced while unexporting is
    deleted entirely — `DataProjection()`/`ExternalProjection()` stay as
    documented Options.
  - `const Debug` (alias of `LevelDebug`) deleted — one spelling.
  - `RecordLabel` is the one item the census named to keep as-is
    (a golden depends on it).
- Finished the `Capture`→`Evidence` rename in the option surface (C9):
  `CaptureOption`→`EvidenceOption`, `CaptureStream`→`EvidenceStream`
  (+ its three constants), `MaxCaptureBytes`→`MaxEvidenceBytes`. The
  v0.2.16-shipped spellings were kept briefly as deprecated aliases
  (`type CaptureOption = EvidenceOption`, etc.) and are now removed with
  no shim — everything else on this list was never shipped, so it broke
  cleanly. Internal field (`taskState.capture`, `phaseWriter.capture`)
  renamed to `evidence`.
- Unified the mutation-verb vocabulary across `TaskHandle`/`Changes`/
  `Plan` (C10): `TaskHandle.Add` and `Plan.Push` added (each previously
  missing from one of the three); `Changes.Deleted`/`Pushed` added (the
  past-tense counterparts `TaskHandle.Delete`/`Push` were missing).
  `Record`/`RecordName` already covered every non-shorthand case on all
  three (unaffected); `RecordLabel` stays `TaskHandle`-only (a
  classification result, not a mutation verb, so it was never meant to
  be on the shared set).

## Migration guide (v0.2.x → v0.3.0)

| Old (v0.2.x)                                                 | New (v0.3.0)                                                                                                   |
| ------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------- |
| `evo.Main(out, run)` — two args                              | `evo.MainWith(out, run)` — same behavior, renamed                                                              |
| _(none)_                                                     | `evo.Init(cfg)` + `os.Exit(evo.Main(run))` — new front door, one arg                                           |
| `*evo.Task`                                                  | `*evo.TaskHandle`                                                                                              |
| `*evo.Item`                                                  | `*evo.ItemHandle`                                                                                              |
| `evo.Verbose` (Visibility constant)                          | `evo.VisibilityVerbose`                                                                                        |
| `out.Task(name)`                                             | Unchanged (instance method); or `evo.Task(name)` against the default instance after `Init`                     |
| `out.Tasks(name)` for named children                         | `out.Tasks(name)` unchanged, or `evo.Group(name)` / `out.Group(name)` for auto-lifecycle NotStarted-on-failure |
| Hand-rolled `[y/N]` stdin prompt                             | `evo.Confirm(question, ...)`                                                                                   |
| Hand-built "skipped N" string                                | `task.Skipped(evo.Reason("..."), name)` / `task.Kept(...)`                                                     |
| Hand-maintained loop counter for `Progress`                  | `task.Each(items)` / `task.EachN(n)`                                                                           |
| Hand-rolled `io.Writer` calling `task.Phase`                 | `task.PhaseWriter()`                                                                                           |
| `strings.Join(names, ", ")` into `Detail`/`Because`/`Phase`  | `evo.TruncateNames(names, n)` first                                                                            |
| Manual `[planned]`/`[changed]` string picking                | `Config.DryRun` + `TaskHandle` mutation verbs (`Delete`/`Create`/…)                                            |
| `task.Fail(summary, evo.Cause(err))` — returned an `error`   | `return task.Failf("summary: %w", err)`                                                                        |
| `item.Block(summary, evo.Cause(err))` — returned an `error`  | `return item.Blockf("summary: %w", err)`                                                                       |
| `task.Capture()` / `item.Capture()` / `out.Capture()`        | `task.Evidence()` / `item.Evidence()` / `out.Evidence()`                                                       |
| `evo.New(cfg)` + `os.Exit(evo.MainWith(out, run))` in `main` | `evo.Init(evo.Config{..., Isolated: true})` + `os.Exit(out.Run(run))` — `New`/`MainWith` are deleted           |
| `evo.NewWithOptions(opts...)`                                | `evo.Init(evo.Config{Options: opts})`                                                                          |
| `out.Item(name)` / `evo.Item(name)`                          | `out.Task(name)` / `evo.Task(name)` — `Item` is removed with no shim                                           |
| `item.OK()`                                                  | `task.Done()`                                                                                                  |
| `item.OK().Because(text)`                                    | `task.Done(text)`                                                                                              |
| `item.Start()`                                               | deleted, no replacement — a task shows its `○` row from declaration; only `Phase`/`Progress` show a spinner    |

See [`docs/guides/teaching-ladder.md`](docs/guides/teaching-ladder.md) for the
full adoption order and [`README.md`](README.md) for the quick start.

## [0.2.16] and earlier

See git history prior to this file's introduction; `evo.PublishedRelease` in
[`release.go`](release.go) is the single source of truth for the currently
published tag.
