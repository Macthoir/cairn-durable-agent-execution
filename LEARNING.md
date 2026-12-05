# Learning Log

Misses from Learner Mode sessions, with the correct answer.

## 2026-12-05 — Slice 01 diff review

### Operand order in a guard decides whether a reflect call can panic

- **My answer:** If `reflect.ValueOf(e.Payload).IsNil()` ran before the type comparison, an untyped nil payload would return `ErrUnknownType`.
- **Correct:** It panics. `reflect.ValueOf(nil)` returns the zero `Value`, and `IsNil()` on a zero `Value` panics. In the real order, `reflect.TypeOf(nil)` (a nil `Type`) differs from `*StepStarted`, so the `||` short-circuits and `IsNil()` is never evaluated. `ErrUnknownType` comes only from the registry lookup of the `Type` tag, not from the payload.
- **Re-ask later:** a variant, such as which `Payload` values reach `IsNil()` in the real order.

## 2026-12-05 — Encode error rows

### A row that fails for a different check than its name passes for the wrong reason

- **My attempt:** The InvalidPayload row used `Type: TypeStepStarted` with a `*StepFailed` payload.
- **Correct:** That fails at the payload-type-mismatch check, not in the payload's `validate()`, and both return `ErrInvalidEvent`, so the row passes without testing what its name says. To reach `validate()`, keep the payload type matching the tag and make a field invalid, such as `&event.StepStarted{StepID: "", Epoch: 1}`. This is the same trap as the distractor in the earlier question, so check each row against the order of checks in `Encode`.

### Use declared types and identifiers; a failing assertion's condition must not be inverted

- **My attempt:** `Version: "fakeVersion"`, `event.TypeFakeType`, `Type: nonempty` and `if bytes.Equal(...)` as the failure condition.
- **Correct:** `Envelope.Version` is `uint32`, so use a number such as `2`. `TypeFakeType` and `nonempty` don't exist; use a string literal for an unknown type tag (`Type` is a string) and a real constant for a valid one. A failure branch should fire on the bad case: `if !bytes.Equal(...)`, or better, compare the decoded value.

## 2026-12-05 — Round-trip test review

### A round-trip test must compare the decoded value, not re-encode the original

- **My attempt:** After Decode, call Encode on the original envelope again and compare the two byte slices with `!=`.
- **Correct:** `Encode(e)` run twice on the same input is a tautology: `got` from Decode is never used, so the test would pass even if Decode returned garbage. Compare `got` against the original: `reflect.DeepEqual(got.Payload, tt.Payload)` plus the metadata fields (`Time.Equal` for `RecordedAt`). Also, slices can only be compared to `nil` with `==`/`!=`, so comparing two `[]byte` values doesn't compile; use `bytes.Equal`.

## 2026-12-04 — Codec test table review

### Read each payload type's declared fields before writing a test row

- **My answer:** Only the RunSubmitted row would fail (it uses a nonexistent `StepID` field and a float for a string field).
- **Correct:** Three groups fail. RunSubmitted has `WorkflowID` and `DeciderVersion`, both strings. StepScheduled's `Input` and StepSucceeded's `Output` are `event.PayloadRef` structs, so a string literal doesn't compile. StepFailed compiles, because `Phase` is a string-based type and an untyped constant converts to it, but `"TestPhase"` isn't `PhaseStartup` or `PhaseExecution`, so Encode's validation rejects the round-trip row. Check the struct definition in event.go for each row, and use the exported constants for enum-like fields.

### A map as a test table loses order and can't carry the expected error

- **My answer:** Use `map[string]event.Envelope` for the round-trip table.
- **Correct:** It compiles, but Go randomizes map iteration order, so subtests run in a different order each run and failures are harder to compare. The name key also lives apart from the data. The error table needs a `wantErr` beside each envelope, which a map value can't hold without becoming a struct anyway. Prefer a slice of `struct{ name string; env event.Envelope }`, which is ordered and has room for expected results.

## 2026-12-03 — Codec test design

### Compare decoded payloads against the original values, not against re-encoded bytes

- **My answer:** To cover all 8 event types in the round-trip test, re-Encode the decoded envelope and compare the bytes with the original Encode output.
- **Correct:** Re-encoding compares the codec with itself, so a field lost in both directions (for example a `json:"-"` tag, or a field the decoder never fills) produces identical bytes and the test passes. A failure also doesn't say which field differs. Use `reflect.DeepEqual(got.Payload, tt.Payload)`: both are pointers to the same concrete type, and DeepEqual follows pointers and compares fields. Keep `Time.Equal` for `RecordedAt`, since `time.Time` has location and monotonic internals that DeepEqual can treat as different.
- **Re-ask later:** a variant, such as comparing a payload that contains a `time.Time` field.

## 2026-11-17 — First event codec test review

### Construct the envelope using its declared field types

- **My attempt:** Construct `event.Event` with an integer RunID and string Seq, Version, RecordedAt, and Payload.
- **Correct:** Event is the payload interface; Envelope holds metadata and a payload. Use string RunID, uint64 Position and Seq, uint32 Version, time.Time RecordedAt, and a pointer to a concrete payload such as StepStarted. Import the event package using its module-qualified path.

### Subtest names are strings and tests must belong to their package

- **My attempt:** Pass an integer RunID to t.Run and copy command tests referring to flagtests and run into event_test.
- **Correct:** t.Run requires a string name. Command test helpers are not available in the event package; keep command tests in cmd/cairn and test the codec through Encode and Decode here.

### Round trips compare values rather than pointer identities

- **My attempt:** Compare complete envelopes using `got != e`.
- **Correct:** Decode constructs a new payload pointer, so pointer equality does not establish payload value equality. Compare metadata fields, compare timestamps with Time.Equal, and check the decoded payload's concrete type and field values.

## 2026-11-17 — JSON decoding and required fields

### Missing fields retain their zero values

- **My answer:** JSON decoding automatically fails when `step_id` is missing.
- **Correct:** Decoding into a fresh struct succeeds and leaves a missing string field as `""`. Required-field validation is separate from JSON decoding and unknown-field rejection.

### Unknown-field rejection does not validate known field values

- **My answer:** Enable unknown-field rejection to reject an empty `step_id`, using an upfront sniff test.
- **Correct:** Unknown-field rejection rejects unrecognized field names, not empty values in recognized fields. Decode the JSON and explicitly validate that `StepID` is nonempty; JSON tags do not make fields required. Input size limits can bound work before decoding, but do not replace structural decoding and semantic validation.
- **Variant answer:** With unknown-field rejection enabled, `{"step_id":"build","surprise":true}` succeeds because `step_id` is valid.
- **Correction:** Decoding rejects the unknown `surprise` field regardless of whether recognized fields have valid values.
- **Follow-up answer:** For `{"step_id":""}`, decoding succeeds and explicit nonempty-ID validation rejects it. Correct.

## 2026-11-17 — Event failure phases

### StepStarted records an attempt, not successful process startup

- **My answer:** Infer startup failure versus execution failure from whether `StepStarted` precedes `StepFailed`.
- **Correct:** Record `StepStarted` before launching work that could produce side effects. A launch failure can therefore follow `StepStarted`; record the failure phase in the `StepFailed` payload if that distinction is needed. That payload is part of the ledger's ground truth.
- **Follow-up answer:** After `StepStarted`, an external side effect, and a crash without a recorded outcome, the outcome is unknown; retry safety depends on the action's guarantees. Correct.

## 2026-11-17 — Release smoke script review

### Separate the condition command from then

- **My attempt:** End the curl command with `"..." then` on the same line.
- **Correct:** Write `"..."; then`, or put `then` on the next line. The shell requires a command separator before the `then` keyword.

### Add executable permission with chmod +x

- **My attempt:** Use `chmod -x cairn` to make the downloaded binary executable.
- **Correct:** `chmod +x cairn` adds executable permission; `chmod -x cairn` removes it.

### Shell positional arguments start at one

- **My attempt:** Read the release tag from `$0`.
- **Correct:** `$0` is the script's invocation name; `$1` is the first supplied argument. Handle a missing first argument explicitly.

### Every failed download must stop the smoke check

- **My attempt:** Use `set +e` and stop only when curl exits with status 22.
- **Correct:** `set +e` disables automatic exit on failure. Treat every nonzero curl status as failure, including network and local write errors, and stop if making the binary executable fails. Otherwise the script can continue and execute a stale local binary.

### Successful execution does not prove the release version

- **My attempt:** Check only the exit status of `./cairn version`.
- **Correct:** Also capture the reported version and compare it with the requested tag; a successful command printing `dev` must fail the smoke check.

## 2026-11-16 — Release version injection

### The linker can set a string variable, not a constant

- **My answer:** Both `var Version = "dev"` and `const Version = "dev"` can be overridden by linker `-X`.
- **Correct:** Use `var Version = "dev"`. The linker's `-X importpath.name=value` option sets a string variable initialized with a constant string expression (or left uninitialized); it cannot override a Go constant.

## 2026-11-16 — Command test buffer scope

### Check empty stderr separately from substring matching

- **My attempt:** Fail when `!strings.Contains(actual, expected) && actual == ""`.
- **Correct:** When the expected stderr is empty, fail if actual stderr is nonempty. Otherwise, fail if actual stderr does not contain the expected substring. Joining the original conditions with `&&` lets nonempty unexpected stderr pass, including error output missing `Usage:`.

### Create fresh buffers inside each subtest

- **My answer:** Declare `var outBuf, errBuf bytes.Buffer` after the loop.
- **Correct:** Declare the buffers inside the `t.Run` callback, before calling `run`. Each callback invocation then gets fresh buffers; a declaration after the loop is unavailable to the earlier calls and cannot isolate their output.

## 2026-11-15 — Command test review

### Version output includes a newline

- **My attempt:** Expected `version.Version` as the full stdout value.
- **Correct:** The agreed command contract requires `version.Version + "\n"`; compare the complete output so a missing newline fails.

### Unknown commands and extra arguments are distinct cases

- **My attempt:** Used `[]string{"version", "unknown"}` as the unknown-command case.
- **Correct:** That tests an extra argument after a valid command. Also test `[]string{"unknown"}` to cover dispatch of an unsupported command.

### Assert the agreed usage contract

- **My attempt:** Required exact error sentences and a complete usage layout containing `Usage of cairn:`.
- **Correct:** The agreed contract requires stderr to contain `Usage:`. Assert that substring until exact wording is deliberately made part of the contract.

## 2026-11-15 — Slice 00 diff review

### Go executables use package main and func main

- **My answer:** An executable declares `package cairn` and starts in `func run()`.
- **Correct:** A Go executable declares `package main` and starts in `func main()`. The directory `cmd/cairn` supplies the command name; a helper named `run` only executes if called.

### The module directive selects Go; the cache does not

- **My answer:** With `go-version-file: go.mod`, setup-go obtains the requested Go version from the dependency cache.
- **Correct:** setup-go reads the `go` directive in `go.mod` to select the requested Go version. Caching reuses downloaded material to save time; it does not choose the version.

## 2026-11-15 — CI prerequisites

### A successful workflow does not prove a skipped test ran

- **My answer:** The green push run proves GitHub executed the test because we are not performing a PR.
- **Correct:** This workflow runs race tests only on pull-request events. The push run passed vet and formatting but skipped the test step, so it provides no evidence that GitHub executed `TestVersion`.
- **Variant answer:** A green workflow with its test step skipped proves the test passed.
- **Correction:** Only the executed checks passed. A skipped test has neither a passing nor a failing test result; inspect its step status and log to establish that it ran.

### Reading a Go version and caching are separate concerns

- **My answer:** Read the Go version from `go.mod` without repeating it in the workflow because it will be cached.
- **Correct:** Reading `go.mod` avoids maintaining the required Go version in two places. Caching can speed up setup or dependency work, but it does not choose the required version or replace version configuration.
- **Follow-up answer:** `go-version: go.mod`.
- **Correction:** `go-version` accepts a version specification, not a filename. Use `go-version-file: go.mod` to read the required version from the module file.

### Event filters and job conditions control different things

- **My answer:** Select tests based on the type of change; trigger pushes only on `main` and `master`.
- **Correct:** The agreed split is based on event type: style on pushes and application tests on pull requests. Workflow event filters decide whether a workflow starts; job conditions decide which jobs run within it. Filtering pushes to `main` and `master` excludes feature-branch pushes, so those pushes would not receive the intended style checks.

### `./` names one package; `./...` matches packages recursively

- **My answer:** `go test -race ./`
- **Correct:** Use `go test -race ./...` to test all packages beneath the current directory. `./` tests only the current directory's package and would miss `pkg/version` when run from this repository's root.
- **Variant answer:** `./pkg/version`.
- **Correction:** That selects the specific `pkg/version` package. It includes today's test, but future sibling packages would be skipped; `./...` recursively selects all packages beneath the repository root.

### Checking out source is only part of preparing a runner

- **My answer:** Pull the latest code from git onto the machine before running `go test -race ./...`.
- **Correct:** Check out the revision associated with the triggering event, rather than arbitrary latest code, and make the required Go toolchain available. Dependency downloads must be possible when needed, and the race detector requires CGO and a supported C compiler/platform.

## 2026-11-12 — README schema review

### Unrecorded side effects look like "never started"

- **My answer:** The engine blocks the at_most_once tool, but can't tell "never started" from "started, outcome unknown."
- **Correct:** The second half is right, which means the first half can't be. Nothing durable says the call began, so the reclaimed step looks fresh. It gets leased again and runs a second time, which breaks at-most-once. Fix: append a fenced `StepStarted{epoch}` event _before_ calling the tool. When the step is reclaimed, `Started` with no outcome becomes `OutcomeUnknown`, and that is the case that blocks the step or sends it to a human.

### What wakes the Coordinator has to survive a crash

- **My answer:** The Event Stream notifies the Coordinator.
- **Correct:** That's acceptable for speed, but a notification can get lost (for example, the Coordinator crashes). The fact that a run needs a decision has to come from the ledger: the run's head position is greater than the last position the Coordinator decided on. Then a missed notification only adds delay. It never leaves a run stuck.

### Preventing conflicting appends: positions, not writer identity

- **My answer:** Add a `writerID`; only the Scheduler and Step Executor write.
- **Correct:** Four modules write: the API (submit, cancel), the Scheduler, the Step Executor and the Coordinator. Knowing _who_ wrote something doesn't put writes in order. Use an expected ledger position (optimistic concurrency), `Append(ctx, runID, expected Position, events...)`, and return a sentinel such as `ErrConflict`, checked with `errors.Is`. The Step Executor's outcomes are the exception: they are fenced by lease epoch, so outcomes from parallel steps don't conflict with each other for no reason.

### Reclaiming a lease doesn't kill the worker

- **My answer:** Reclaiming the lease kills the worker.
- **Correct:** The Scheduler can't reach into another process. Worker 1 keeps running its 4-minute model call while worker 2 runs the same step at epoch+1. The model gets paid for twice, and worker 1's result is rejected as stale. Missing pieces: lease renewal (heartbeats), and the executor cancelling its `ctx` when its lease is lost.

### Classifying a failure is not deciding what to do about it

- **My answer:** The RCDF decides; it needs enough info.
- **Correct:** The Action Client is the only module that knows what provider errors mean (429 with a retry-after header, 400, timeout). It should return failures sorted into domain kinds (`Retryable{after}`, `Terminal`, `OutcomeUnknown`) without deciding anything. The Failure Policy then maps kind + attempt count to a decision. A "retry after 30s" also needs a **durable timer**, which no module owns yet.

### An idempotency key makes a duplicate call harmless (re-ask of the lease question)

- **My answer:** The stale worker's append is rejected and the live worker's is accepted (correct), but the external system sees the side effect twice.
- **Correct:** It sees the side effect **once**, _if_ the key is derived from `(runID, stepID)` and not from the lease epoch or attempt number. The provider recognizes the second call by its key and returns the first call's result. That's the whole point of the key. It runs twice only if the key changes between attempts, which is a bug that's easy to write.

### Versioning is about replaying old runs with new code, not containers

- **My answer:** It's an architecture decision to run each run in its own container, with compatibility between Run Store versions.
- **Correct:** A run started under v1 of the decision function or state machine is still in the ledger when v2 deploys. When v2 rebuilds the run's state and decides again, it may disagree with what v1 already did (for example, it plans steps that v1 never recorded). You need versioned event schemas _and_ a recorded version on each run, so it keeps being decided by the logic that started it, or an explicit migration.

### Group errors by what to do about them, not by which module raised them

- **My answer:** Each major module gets its own error type, with sub-errors added over time.
- **Correct:** Errors per module help with diagnostics, but the Failure Policy then has to know every module's errors. Group them by _kind_ across modules (retryable / terminal / outcome-unknown), exposed through behavior: `var r interface{ RetryAfter() time.Duration }; errors.As(err, &r)`. A module wraps its own detail with `%w` and attaches the kind.

### After a conflict, read the new state and decide again; don't resend (re-ask of Q4)

- **My answer:** Both try to append at 42. The loser skips and retries, fails to get a worker, and goes back into the unassigned pool.
- **Correct:** The first half is right: one wins at 42, and the other gets `ErrConflict`. But this is about a _decision_, not leasing, so no worker pool is involved. The loser **re-reads** the run's state at 42 and **decides again**. Resending the same events would be deciding on old state. If the cancel won, the Coordinator sees a cancelled run and schedules nothing. If the schedule won, the cancel appends at 43 and must also reach step 3. The pattern is a loop: `for { state := load(); events := decide(state); err := append(state.Pos, events); if !errors.Is(err, ErrConflict) { return err } }`.

### The Scheduler belongs in the Run Store, not the Step Executor

- **My answer:** Merge the Scheduler into the Step Executor; both write about step outcomes.
- **Correct:** Suspecting the Scheduler is shallow was the right instinct, but the reason was wrong: the Scheduler writes _leases_ and the Executor writes _outcomes_. Granting a fenced lease has to be atomic with the store's own state, so it's a deep method on the Run Store (`Lease(ctx, workerID, ttl)`) plus a reclaim query. The Executor stays as the caller that runs on each worker.

## 2026-11-12 — One-way doors, round 1

### Static now, dynamic later: the ledger has to own which steps exist

- **My answer:** Event types to support are model request and web search.
- **Correct:** Those are step _kinds_, not the hook that keeps the dynamic option open. What matters is where a step comes from. If the set of steps is implied by the workflow config, old runs depend on that config forever, and a dynamic step has no place to live. Instead, every step enters a run through an explicit `StepScheduled{stepID, kind, input}` event appended by the Coordinator. Static workflows append these from the config. Dynamic ones append them from a recorded model output. Replay reads steps from the ledger, so supporting dynamic steps later needs no migration.

### Per-run positions alone can't give a subscriber a resumable cursor

- **My answer:** The dashboard reads every run's ledger and merges them by timestamp.
- **Correct:** Timestamps come from different writers' clocks and can tie, skew, or commit out of order. A merge by time can silently skip an event, and the dashboard has no single cursor to resume from. It would have to keep a position for every run and scan for runs that changed. A global, commit-ordered sequence number gives "everything after N" in one value. Keep per-run positions as well, for optimistic concurrency on `Append`.

### Blob payloads make deletion possible, not harder

- **My answer:** With blobs you have to search every event to find the data to delete.
- **Correct:** Index blobs by run (and by data subject if you need to). Deleting means removing the blob, or destroying the run's encryption key ("crypto-shredding"), while the event and its hash reference stay. The ledger is never edited. Replay sees "payload erased" as a known state. Inline payloads are what force a ledger rewrite. They also slow replay and Event Stream fan-out first.

### An append-only event can't point forward

- **My answer:** The envelope has id, context, worker id, run id, previous event id, and following event id.
- **Correct:** When you append an event, the next event doesn't exist yet, so filling in "following id" means mutating the ledger later. "Previous id" duplicates the position. Fields that belong on _every_ event: run id, per-run position, global sequence, type tag, payload schema version, recorded-at time. Worker id, tool/model, and decider version belong in the payloads of the events that have them. The API and Coordinator have no worker id.

### Why `gob` is a trap for a long-lived ledger

- **My answer:** (not answered) It's slower or less flexible than JSON.
- **Correct:** A `gob` stream sends type definitions once per encoder and then refers back to them, so single records aren't self-contained. `gob.Register` keys concrete types by their Go package path and name, so renaming a package or type breaks decoding of old events. Only Go can read it. JSON with an explicit `type` tag plus `map[string]func() Event` decouples stored names from Go names.

## 2026-11-12 — One-way doors, round 2

### Step IDs are minted once and read from the ledger; a content hash collides

- **My answer:** (d) Hash of the step input, because it's repeatable.
- **Correct:** If the Coordinator crashes before appending, nothing durable existed, so _any_ scheme, including a random UUID, is harmless: no ID ever escaped. After `StepScheduled{stepID}` is appended, retries and replays read the ID from the ledger and never re-derive it. So the real requirement is uniqueness within the run, plus readability. A content hash fails uniqueness: two identical searches in one turn get the same ID, and a legitimate repeat search in a later turn gets the _first_ call's cached result through the idempotency key. Use a structural path: the config name for static steps, and `parent/index` (`turn-3/0`) for dynamic ones.

### A Postgres identity column is insert-ordered, not commit-ordered

- **My answer:** I believe Postgres handles leasing, atomic append, and a commit-ordered global sequence.
- **Correct:** Atomic append works: a `UNIQUE(run_id, pos)` constraint makes a racing insert fail with `23505`, which maps to `ErrConflict`. Leasing works: `UPDATE ... WHERE lease_expires < now() ... RETURNING` or `FOR UPDATE SKIP LOCKED`. But `BIGSERIAL`/identity values are handed out at _insert_ time. If transaction A gets 10 and B gets 11, and B commits first, a subscriber reads 11, moves its cursor past 10, and never sees 10. Fix for the thin slice: in the append transaction, take the value from a single counter row (`UPDATE seq SET n = n+1 RETURNING n`). The row lock is held until commit, so seq order equals commit order, at the cost of serializing all appends.

### The state machine is pure; it can't notice a timer

- **My answer:** The Run State Machine notices the timer is due.
- **Correct:** The state machine is a function (state, event) → next state. It has no clock and never runs on its own, so something has to _query_ for due timers. The absolute `fireAt` is right: compute it once and record it, and never recompute `now()` on replay. The cleanest owner is the lease query itself: a delayed retry is a step that isn't ready until `not_before`, so `Lease` filters on `not_before <= now()`, and reclaiming leases and firing timers become one mechanism.

### The subscriber owns its cursor and its dedup; the ledger never "clears"

- **My answer:** Unconsumed events persist until cleared. The subscriber gets 501–507. The Run Store dedupes by pos/seq.
- **Correct:** The ledger keeps every event forever. The stream is just "read from seq N" and doesn't track what anyone consumed. A subscriber resumes from the _last cursor it saved_, so everything it processed after that save is delivered again. That's at-least-once, which was right. Duplicates are the subscriber's job: make its handler idempotent on `seq`, or commit its cursor in the same transaction as its own side effects. The Run Store never sees subscriber state.

## 2026-11-14 — Slice 00: toolchain and CI

### `go.mod` doesn't list files; `go test` fails on an empty package list

- **My answer:** Fails, because the files go.mod expects wouldn't be found.
- **Correct:** It does fail, but for a different reason. `go.mod` only declares the module path, Go version, and dependencies. It never lists source files; packages are just directories with `.go` files in them. The pattern `./...` matches zero packages, and `go test` treats an empty package list as fatal (`base.Fatalf("no packages to test")` in `cmd/go/internal/test/test.go`), so it exits 1. That's why slice 00 needs at least one package with a test before CI can go green.

## 2026-11-15 — Slice 00: module paths and formatting

### A module path identifies where consumers import the code

- **My answer:** Use `cairn-durable-agent-execution` because it is more descriptive than `cairn`.
- **Correct:** Readability is useful, but a module path also supplies the import prefix and helps Go locate published code. Use `github.com/Macthoir/cairn-durable-agent-execution` for this repository; a bare name can work locally but does not give external consumers a normal discoverable repository path.

### The formatting check examines output, not the subcommand's exit status

- **My answer:** `test` returns true/false based on the subcommand; I don't know the command or what `-l` does.
- **Correct:** `gofmt -l .` lists files whose formatting differs from gofmt's output without rewriting them. Shell command substitution captures that text, and `test -z` succeeds with exit status 0 when the captured string is empty; it does not directly test gofmt's exit status.

### External test packages import the module-qualified package path

- **My answer:** Declare `package version_test` and import `"version"`.
- **Correct:** `version_test` is a valid external test package, but a local package import uses the module path plus its directory: `github.com/Macthoir/cairn-durable-agent-execution/pkg/version`. With `package version` instead, the test belongs to the package being tested and can reference `Version` directly without importing itself.

### A test must reject values that violate its contract

- **My answer:** Fail for an empty version, log for `"dev"`, and do nothing for other values.
- **Correct:** The agreed contract is `Version == "dev"`, so every other value must fail. `t.Log` supplies diagnostic output; it does not assert a condition or fail the test.

### Package import paths combine the module path and package directory

- **My answer:** Unsure how the module path combines with `pkg/version`.
- **Correct:** The module declaration supplies the prefix `github.com/Macthoir/cairn-durable-agent-execution`; append the package directory relative to the module root to get `github.com/Macthoir/cairn-durable-agent-execution/pkg/version`. After importing that path, callers normally refer to its exported constant as `version.Version`, using the package name.

## 2026-11-17 — Test package clause

### An external test package matches an import-qualified test

- **My answer:** `package event` (A), so the test sits inside the package.
- **Correct:** `package event_test` (B). The existing test imports `pkg/event` and writes `event.Event`, `event.Encode`, and `event.Decode`, which only compile from outside the package. `package event` is valid for testing unexported helpers, but it doesn't fit this file.

## 2026-11-17 — Payload comparison in the round-trip test

### Interface values compare by dynamic type and value

- **My answer:** `got.Payload != e.Payload` fails to compile because interfaces can't be compared with `!=`; fixed by dereferencing the pointer.
- **Correct:** Comparing interface values with `!=` compiles. The comparison is true when both dynamic types and values match. Decode stores `*event.StepStarted` while `e.Payload` holds a `event.StepStarted` value, so the types differ and the condition is always true, failing every round trip. Dereferencing `got.Payload` doesn't compile because it is an interface, not a pointer. Assert the concrete type with `p, ok := got.Payload.(*event.StepStarted)`, fail if `!ok`, then compare `p.StepID` and `p.Epoch`.
- **Follow-up answer:** Changed line 56 to `!*got.RecordedAt.Equal(...)` instead of line 57. This doesn't compile: `*` on a bool is invalid, and the payload line is unchanged.

### Type assertions to a pointer type succeed for a stored pointer

- **My answer:** `got.Payload.(*event.StepStarted)` returns `ok == false` because the assertion needs a value type.
- **Correct:** `ok` is `true` when the interface's dynamic type is `*event.StepStarted`, and `p` is that pointer. The assertion matches the exact dynamic type, so the form `p, ok := x.(T)` returns `ok == false` rather than panicking when the type differs.
