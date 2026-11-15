# Learning Log

Misses from Learner Mode sessions, with the correct answer.

## 2026-11-12 — README schema review

### Unrecorded side effects look like "never started"
- **My answer:** The engine blocks the at_most_once tool, but can't tell "never started" from "started, outcome unknown."
- **Correct:** The second half is right, which means the first half can't be. Nothing durable says the call began, so the reclaimed step looks fresh. It gets leased again and runs a second time, which breaks at-most-once. Fix: append a fenced `StepStarted{epoch}` event *before* calling the tool. When the step is reclaimed, `Started` with no outcome becomes `OutcomeUnknown`, and that is the case that blocks the step or sends it to a human.

### What wakes the Coordinator has to survive a crash
- **My answer:** The Event Stream notifies the Coordinator.
- **Correct:** That's acceptable for speed, but a notification can get lost (for example, the Coordinator crashes). The fact that a run needs a decision has to come from the ledger: the run's head position is greater than the last position the Coordinator decided on. Then a missed notification only adds delay. It never leaves a run stuck.

### Preventing conflicting appends: positions, not writer identity
- **My answer:** Add a `writerID`; only the Scheduler and Step Executor write.
- **Correct:** Four modules write: the API (submit, cancel), the Scheduler, the Step Executor and the Coordinator. Knowing *who* wrote something doesn't put writes in order. Use an expected ledger position (optimistic concurrency), `Append(ctx, runID, expected Position, events...)`, and return a sentinel such as `ErrConflict`, checked with `errors.Is`. The Step Executor's outcomes are the exception: they are fenced by lease epoch, so outcomes from parallel steps don't conflict with each other for no reason.

### Reclaiming a lease doesn't kill the worker
- **My answer:** Reclaiming the lease kills the worker.
- **Correct:** The Scheduler can't reach into another process. Worker 1 keeps running its 4-minute model call while worker 2 runs the same step at epoch+1. The model gets paid for twice, and worker 1's result is rejected as stale. Missing pieces: lease renewal (heartbeats), and the executor cancelling its `ctx` when its lease is lost.

### Classifying a failure is not deciding what to do about it
- **My answer:** The RCDF decides; it needs enough info.
- **Correct:** The Action Client is the only module that knows what provider errors mean (429 with a retry-after header, 400, timeout). It should return failures sorted into domain kinds (`Retryable{after}`, `Terminal`, `OutcomeUnknown`) without deciding anything. The Failure Policy then maps kind + attempt count to a decision. A "retry after 30s" also needs a **durable timer**, which no module owns yet.

### An idempotency key makes a duplicate call harmless (re-ask of the lease question)
- **My answer:** The stale worker's append is rejected and the live worker's is accepted (correct), but the external system sees the side effect twice.
- **Correct:** It sees the side effect **once**, *if* the key is derived from `(runID, stepID)` and not from the lease epoch or attempt number. The provider recognizes the second call by its key and returns the first call's result. That's the whole point of the key. It runs twice only if the key changes between attempts, which is a bug that's easy to write.

### Versioning is about replaying old runs with new code, not containers
- **My answer:** It's an architecture decision to run each run in its own container, with compatibility between Run Store versions.
- **Correct:** A run started under v1 of the decision function or state machine is still in the ledger when v2 deploys. When v2 rebuilds the run's state and decides again, it may disagree with what v1 already did (for example, it plans steps that v1 never recorded). You need versioned event schemas *and* a recorded version on each run, so it keeps being decided by the logic that started it, or an explicit migration.

### Group errors by what to do about them, not by which module raised them
- **My answer:** Each major module gets its own error type, with sub-errors added over time.
- **Correct:** Errors per module help with diagnostics, but the Failure Policy then has to know every module's errors. Group them by *kind* across modules (retryable / terminal / outcome-unknown), exposed through behavior: `var r interface{ RetryAfter() time.Duration }; errors.As(err, &r)`. A module wraps its own detail with `%w` and attaches the kind.

### After a conflict, read the new state and decide again; don't resend (re-ask of Q4)
- **My answer:** Both try to append at 42. The loser skips and retries, fails to get a worker, and goes back into the unassigned pool.
- **Correct:** The first half is right: one wins at 42, and the other gets `ErrConflict`. But this is about a *decision*, not leasing, so no worker pool is involved. The loser **re-reads** the run's state at 42 and **decides again**. Resending the same events would be deciding on old state. If the cancel won, the Coordinator sees a cancelled run and schedules nothing. If the schedule won, the cancel appends at 43 and must also reach step 3. The pattern is a loop: `for { state := load(); events := decide(state); err := append(state.Pos, events); if !errors.Is(err, ErrConflict) { return err } }`.

### The Scheduler belongs in the Run Store, not the Step Executor
- **My answer:** Merge the Scheduler into the Step Executor; both write about step outcomes.
- **Correct:** Suspecting the Scheduler is shallow was the right instinct, but the reason was wrong: the Scheduler writes *leases* and the Executor writes *outcomes*. Granting a fenced lease has to be atomic with the store's own state, so it's a deep method on the Run Store (`Lease(ctx, workerID, ttl)`) plus a reclaim query. The Executor stays as the caller that runs on each worker.

## 2026-11-12 — One-way doors, round 1

### Static now, dynamic later: the ledger has to own which steps exist
- **My answer:** Event types to support are model request and web search.
- **Correct:** Those are step *kinds*, not the hook that keeps the dynamic option open. What matters is where a step comes from. If the set of steps is implied by the workflow config, old runs depend on that config forever, and a dynamic step has no place to live. Instead, every step enters a run through an explicit `StepScheduled{stepID, kind, input}` event appended by the Coordinator. Static workflows append these from the config. Dynamic ones append them from a recorded model output. Replay reads steps from the ledger, so supporting dynamic steps later needs no migration.

### Per-run positions alone can't give a subscriber a resumable cursor
- **My answer:** The dashboard reads every run's ledger and merges them by timestamp.
- **Correct:** Timestamps come from different writers' clocks and can tie, skew, or commit out of order. A merge by time can silently skip an event, and the dashboard has no single cursor to resume from. It would have to keep a position for every run and scan for runs that changed. A global, commit-ordered sequence number gives "everything after N" in one value. Keep per-run positions as well, for optimistic concurrency on `Append`.

### Blob payloads make deletion possible, not harder
- **My answer:** With blobs you have to search every event to find the data to delete.
- **Correct:** Index blobs by run (and by data subject if you need to). Deleting means removing the blob, or destroying the run's encryption key ("crypto-shredding"), while the event and its hash reference stay. The ledger is never edited. Replay sees "payload erased" as a known state. Inline payloads are what force a ledger rewrite. They also slow replay and Event Stream fan-out first.

### An append-only event can't point forward
- **My answer:** The envelope has id, context, worker id, run id, previous event id, and following event id.
- **Correct:** When you append an event, the next event doesn't exist yet, so filling in "following id" means mutating the ledger later. "Previous id" duplicates the position. Fields that belong on *every* event: run id, per-run position, global sequence, type tag, payload schema version, recorded-at time. Worker id, tool/model, and decider version belong in the payloads of the events that have them. The API and Coordinator have no worker id.

### Why `gob` is a trap for a long-lived ledger
- **My answer:** (not answered) It's slower or less flexible than JSON.
- **Correct:** A `gob` stream sends type definitions once per encoder and then refers back to them, so single records aren't self-contained. `gob.Register` keys concrete types by their Go package path and name, so renaming a package or type breaks decoding of old events. Only Go can read it. JSON with an explicit `type` tag plus `map[string]func() Event` decouples stored names from Go names.

## 2026-11-12 — One-way doors, round 2

### Step IDs are minted once and read from the ledger; a content hash collides
- **My answer:** (d) Hash of the step input, because it's repeatable.
- **Correct:** If the Coordinator crashes before appending, nothing durable existed, so *any* scheme, including a random UUID, is harmless: no ID ever escaped. After `StepScheduled{stepID}` is appended, retries and replays read the ID from the ledger and never re-derive it. So the real requirement is uniqueness within the run, plus readability. A content hash fails uniqueness: two identical searches in one turn get the same ID, and a legitimate repeat search in a later turn gets the *first* call's cached result through the idempotency key. Use a structural path: the config name for static steps, and `parent/index` (`turn-3/0`) for dynamic ones.

### A Postgres identity column is insert-ordered, not commit-ordered
- **My answer:** I believe Postgres handles leasing, atomic append, and a commit-ordered global sequence.
- **Correct:** Atomic append works: a `UNIQUE(run_id, pos)` constraint makes a racing insert fail with `23505`, which maps to `ErrConflict`. Leasing works: `UPDATE ... WHERE lease_expires < now() ... RETURNING` or `FOR UPDATE SKIP LOCKED`. But `BIGSERIAL`/identity values are handed out at *insert* time. If transaction A gets 10 and B gets 11, and B commits first, a subscriber reads 11, moves its cursor past 10, and never sees 10. Fix for the thin slice: in the append transaction, take the value from a single counter row (`UPDATE seq SET n = n+1 RETURNING n`). The row lock is held until commit, so seq order equals commit order, at the cost of serializing all appends.

### The state machine is pure; it can't notice a timer
- **My answer:** The Run State Machine notices the timer is due.
- **Correct:** The state machine is a function (state, event) → next state. It has no clock and never runs on its own, so something has to *query* for due timers. The absolute `fireAt` is right: compute it once and record it, and never recompute `now()` on replay. The cleanest owner is the lease query itself: a delayed retry is a step that isn't ready until `not_before`, so `Lease` filters on `not_before <= now()`, and reclaiming leases and firing timers become one mechanism.

### The subscriber owns its cursor and its dedup; the ledger never "clears"
- **My answer:** Unconsumed events persist until cleared. The subscriber gets 501–507. The Run Store dedupes by pos/seq.
- **Correct:** The ledger keeps every event forever. The stream is just "read from seq N" and doesn't track what anyone consumed. A subscriber resumes from the *last cursor it saved*, so everything it processed after that save is delivered again. That's at-least-once, which was right. Duplicates are the subscriber's job: make its handler idempotent on `seq`, or commit its cursor in the same transaction as its own side effects. The Run Store never sees subscriber state.
