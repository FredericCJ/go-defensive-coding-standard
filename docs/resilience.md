<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Integrity and continuity

A merchant accepts a refund. The payment provider credits the customer
and the connection breaks before the merchant receives the reply. Paying
again could exceed the refundable balance. Releasing the reserved
amount could let another refund spend it. Rejecting every
request would keep other customers from checking their orders.

This chapter applies the cited directives to operations that cross ownership,
authority or failure boundaries. Apply each obligation when its behavior
occurs, including in offline jobs and administrative repair tools. The
directive's level, applicability and deviation policy govern. Use the
[assurance chapter](assurance.md) for claim scope and evidence decisions.
The merchant, workloads and limits below illustrate a design. Set and
justify the corresponding values for the system under review.

## Specify the business decision

**GOV-09, DOC-08, NUM-05, ERR-03.** For every critical operation, name
the authoritative record, the party allowed to change it and the point
where the decision takes effect. Specify forbidden effects, minimum useful
service and the fault assumptions under which each promise holds. Link
them to observable outcomes. Include all writers, even a batch importer
that can bypass the API.

For the merchant, each order has one currency. The sum of available,
reserved and settled refund amounts must equal the original refundable
amount. Every term must remain nonnegative. Keep uncertain payments
reserved. A transition from reserved to settled changes two terms and
leaves their sum unchanged. Record the unit and reject overflow before
the transition. When splitting 101 cents equally among three eligible
lines, an agreed order can award 34, 34 and 33 cents. Store that allocation.
Reversing it after a price change must still account for every original cent.

| State | Permitted transition and owner | Evidence visible to the caller |
|---|---|---|
| New | The merchant accepts a valid request or rejects it without spending funds. | A durable acceptance has an operation ID. |
| Reserved | A dispatcher submits the recorded intent. An authorized cancellation must exclude concurrent dispatch before releasing funds. | The receipt promises pending work. |
| Outcome unknown | A reconciler queries the provider by operation ID. Keep conflicting actions blocked. | Give the caller a status path and a deadline for reconciliation or escalation. |
| Settled or definitively rejected | The ledger records the provider result once. Repeated delivery returns the recorded disposition. | A final receipt identifies the effect or confirmed refusal. |

A timeout while committing the reservation can also leave acceptance
unknown. Look up the original identity before choosing another action.
Preserve the binding to the first request, each attempt and the observed
effect in the history used to adjudicate disputes. Apply the data retention
and redaction policy to this history.

## Keep identity stable across interpreters

**INP-01, SEC-01, SEC-04, SEC-05.** Specify a decoding order for each
boundary. Bound the encoded input and its expanded form. Validate the
complete representation before installing it. Decide whether identifiers
are opaque bytes or normalized text. If two spellings collapse to one key,
establish that the same policy and stored object apply or reject the
ambiguity. Test authorization against the identity the final consumer
uses, including after a lookup, redirect, import or format conversion.

A refund memo remains customer-controlled when a reporting job reads it
months later. Decide separately how to represent it in each destination.
Escaping at ingestion cannot anticipate all of them.

| Destination | Required decision | Observation to check |
|---|---|---|
| SQL | Bind values. Map sort fields and directions to fixed choices. Define whether search metacharacters are literal. | The intended tenant and row set remain unchanged by data punctuation. |
| HTML or URL | Use a trusted template and contextual escaping. Constrain URL schemes and destinations separately. | The parsed document contains the intended text and links only. |
| Child process | Fix the executable. Pass separate arguments and constrain options, environment and working directory. | A filename cannot select a new operation. |
| Log or export | Redact and bound fields. Preserve record and cell boundaries through subsequent rendering. | One event stays one event. Data cells remain inert when opened by supported readers. |

**Mistake · A stored memo acquires markup privileges**

```go focus=1
return page.Execute(w, template.HTML(memo))
```

**Correction · Keep the memo as text**

```go focus=1
return page.Execute(w, memo)
```

Here `memo` is a string and `page` is an application-owned
[HTML template](https://pkg.go.dev/html/template) that displays it in
an ordinary text position. Review every conversion that bypasses automatic
escaping. Use a constrained document policy for intentionally supported
markup. When generating spreadsheets, use explicit text cells or establish
a safe representation for each supported import path. CSV quoting protects
field structure while the reader may still interpret a cell as a formula.
Test the actual import and re-export workflow.
[OWASP describes this boundary](https://owasp.org/www-community/attacks/CSV_Injection).

## Identify what the synchronization actually protects

**API-03, CON-01, CON-02, CON-05.** Specify which readers can observe each
generation and what constitutes a consistent snapshot. A caller can safely
read two values at different times and still combine an obsolete grant
with a new price. Protect the entire predicate and its effect. On contention,
re-evaluate every input that can invalidate the decision.

Consider one local dispatch permit represented by an `atomic.Int64`.
The only allowed transition during this operation is from one to zero.
Two goroutines can both read one before either records its decision.

**Mistake · Two dispatchers can claim the same permit**

```go focus=1,4
if permit.Load() != 1 {
	return false
}
permit.Store(0)
return true
```

**Correction · Authorize exactly one local claimant**

```go focus=1
return permit.CompareAndSwap(1, 0)
```

Check both receipts. The final value is zero in either example. A permit
that can be reassigned while an old claimant is paused also needs a way
to distinguish generations. A process-local atomic cannot arbitrate
between hosts. Identify the synchronization that publishes all referenced
objects under the [Go memory model](https://go.dev/ref/mem).

A failed [TryLock](https://pkg.go.dev/sync#Mutex.TryLock) supplies no
permission to inspect protected fields. If a fallback serves an immutable
snapshot, establish its authority and freshness independently. Refuse
protected work when revocation cannot be checked within the declared bound.
During initialization, publish only a completely validated generation.
Retain a failed result for all readers or give an owner explicit retry
control. An error local to the caller of `sync.Once.Do` can disappear on
later calls. [OnceValues](https://pkg.go.dev/sync#OnceValues) can retain
both result and error for one generation.

### Stop access before returning a resource

**CON-06, CTX-05, RES-01.** Record what stops each wait and who releases
each resource. Include callbacks, queue slots, database connections and
peer replies in the same wait analysis. A transaction holding the last
connection can block forever waiting for a helper that asks the pool for
another. Preserve a bounded recovery path even when admission is saturated.

Define the last point at which work can enter. A ready cancellation case
has no priority over a ready send in a [Go select](https://go.dev/ref/spec#Select_statements).
Serialize the cutoff with acceptance when the contract requires it. Join
outstanding users before reuse. In these excerpts the caller is the sole
owner of the stop function, the callback has bounded work and the pool
accepts pointers to byte slices.

**Mistake · The callback can erase the next owner's bytes**

```go focus=2-5
stop := context.AfterFunc(ctx, func() { clear(buf) })
if stop() {
	clear(buf)
}
pool.Put(&buf)
```

**Correction · Wait for an already started callback**

```go focus=3,6-10
finished := make(chan struct{})
stop := context.AfterFunc(ctx, func() {
	defer close(finished)
	clear(buf)
})
if stop() {
	clear(buf)
} else {
	<-finished
}
pool.Put(&buf)
```

[AfterFunc](https://pkg.go.dev/context#AfterFunc) reports whether stopping
prevented execution. A separate completion signal establishes the end of
the borrow. Here `buf` covers the entire owned region and has no other users.

## Budget storage by lifetime

**MEM-08, MEM-10, MEM-14, RES-01.** Bound live ownership separately from
allocation traffic. The collector follows pointers from roots such as
goroutine stacks and globals. A blocked sender, a closure retained for
cancellation or one pointer outside a slice's current length can keep
a large graph reachable. A full slice expression limits future append
capacity while retaining the backing array. Clear obsolete references in
owned storage and detach small results whose lifetime would retain a
large input. Close files, cancel registrations and return reservations
through explicit ownership paths. A [finalizer](https://pkg.go.dev/runtime#SetFinalizer)
or [cleanup callback](https://pkg.go.dev/runtime#AddCleanup) cannot guarantee
release by a business deadline.

For a 96 KiB payload allowance, a one-byte borrow of a 64 KiB policy image
can prevent a second 64 KiB image from fitting. Charge the first image
until its last borrower finishes. Before reload, reserve the overlapping
storage or postpone the switch. Include construction scratch, queued
requests, abandoned work and non-Go resources in their respective budgets.
Test recovery with an empty reuse cache. End of ownership permits reuse
under the application contract. Physical memory can remain resident longer.

For a stable workload, higher allocation traffic can consume the available
heap growth sooner and increase collection frequency. The target depends on
live heap, roots and `GOGC`, subject to the runtime memory limit. Review
the assumptions in the [Go GC guide](https://go.dev/doc/gc-guide) for the
deployed runtime. Pointer layout changes scanning work. When allocation outpaces
marking, application goroutines can spend time assisting the collector.
A tighter [runtime memory target](https://pkg.go.dev/runtime/debug#SetMemoryLimit)
can increase this cost and excludes direct mappings. Enforce admission
independently and preserve process and container headroom.

For memory-sensitive work, measure uninterrupted load under the intended
CPU quota through burst, recovery and drain. Relate allocation rates,
scannable heap, assist CPU and collection cycles to tail latency and
queue age. Reconcile resource balances at close. A live-heap sample may
describe an earlier collection. Keep forced-collection diagnostics separate.
Record missing counters and what conclusions they prevent. Compare the
[paired measurements](memory.md) and [continuous trials](continuous.md).

## Protect the transaction and its consequences

**RES-05, SEC-10, ERR-03.** State which rows, constraints and predicates
protect the invariant. Use the same transaction throughout participating
helpers. Verify the effective isolation with competing sessions on the
deployed engine. Two transactions reading the same aggregate and writing
different rows can jointly break a cap. Require a common enforcement point
or isolation that rules out that history. Cover zero affected rows and
unexpected identities. Inspect iteration and finalization errors, discard
provisional output after abort and prevent pooled session state crossing
tenant boundaries. See [Go transaction handling](https://go.dev/doc/database/execute-transactions).

A PostgreSQL helper receives validated positive cents and a tenant from
the authorized request. A unique tenant and order key identifies one row.
The caller owns the transaction and must also record the refund and its
dispatch intent before commit.

**Mistake · A pool call escapes the caller's transaction**

```go focus=1
row := db.QueryRowContext(ctx, reserve, cents, tenant, id)
return row.Scan(&remaining)
```

**Correction · Check the balance in the participating update**

```go focus=4-6
const reserve = "UPDATE orders SET free = free - $1, " +
	"held = held + $1 " +
	"WHERE tenant = $2 AND id = $3 " +
	"AND free >= $1 RETURNING free"
row := tx.QueryRowContext(ctx, reserve, cents, tenant, id)
return row.Scan(&remaining)
```

Both excerpts use the same [parameterized statement](https://go.dev/doc/database/sql-injection).
With the pool call, a later rollback can leave the independent update
committed. Test by forcing the intent insertion to fail and inspecting both
records through a separate connection. Retry the entire decision after a confirmed
retryable abort, including the reads that selected the action. Follow the
[engine's retry contract](https://www.postgresql.org/docs/current/mvcc-serialization-failure-handling.html)
within the total attempt and time budget.

If a remote provider acts separately, bind durable dispatch intent to the
authoritative change. A [transactional outbox](https://docs.aws.amazon.com/prescriptive-guidance/latest/cloud-design-patterns/transactional-outbox.html)
can preserve that intent. Delivery can repeat. Bind each key to tenant,
operation and payload through the replay horizon. Reject a different
payload under the same key. Reconcile ambiguous
provider outcomes before unsafe replay. Authorize a compensation separately,
link it to the original operation and protect it against repetition.

## Carry authority across process boundaries

**INP-04, NET-02, NET-05.** Verify endpoint control, peer identity and
permitted actions even for a local dispatcher. A transferred descriptor
can grant access independently of the recipient's pathname permissions.
Validate object class and rights, restrict delegation, and close every
rejected handle. Account for the actual transport's credential and
descriptor semantics, including [Unix domain sockets](https://man7.org/linux/man-pages/man7/unix.7.html).

Specify framing, version, message and concurrency limits, deadlines,
truncation, half-close and cancellation behavior. Bind replies to the
request and connection generation. Test a delayed reply after restart
when sequence numbers repeat. Reject an incomplete frame before acting.
A successful write to a socket supplies no receipt for the business effect.

When a checkpoint promises a completed prefix, completion of message 42
cannot cover unfinished message 41. Bound retries, isolate persistently
failing messages and authorize their release from quarantine. Advance the
checkpoint only when its declared obligations are satisfied.

## Bound degraded operation and prove recovery

**CTX-06, RES-08, NET-08, GOV-09, TST-04.** Define fail-safe behavior
per forbidden effect and fail-operational behavior per service that must
continue. Name the decision authority, reserved capacity, exhaustion rule
and recovery owner for each mode. For the example merchant, assume an
independent local authorization service and ledger remain available during
a provider outage.

| Fault | Safe boundary | Minimum useful service and exit |
|---|---|---|
| Provider unavailable | Stop dispatch. Keep uncertain funds reserved. | For ten minutes, sustain 20 authorized status reads per second within 250 ms each. Escalate at expiry and keep unsafe writes blocked. |
| Former owner resumes | The destination rejects the obsolete writer generation. | Reconcile pending effects before reopening orders. Preserve the status service for unaffected orders. |
| Backup predates acknowledged work | Isolate orders missing acknowledged changes. | Serve verified orders. The ledger owner accounts for every receipt. Repair must be safe to repeat. |

In this design the dispatcher suspends new submissions when a provider
request reaches its deadline without a confirmed outcome. The incident
owner restores dispatch after a provider health check and reconciliation
of disputed keys. If a partition permits independent writers, allocate
disjoint spending rights before separation. Exhausted rights require a
refusal until a trusted transfer or reconciliation restores them. During
failover, enforce writer generations at the destination that can commit
the effect. A former owner may resume long after its lease expired.

Before reopening restored storage, compare the last verified change in
each affected stream to the receipts already issued. Replay repairs twice
against a disposable restore. Check that no paid refund returns to the
dispatch queue and that the second repair leaves the same state.

Reserve worker, connection and memory capacity for essential traffic and
repair. Bound backlog age and catch-up rate. Test overload while repairs
run and verify that [load shedding](https://sre.google/sre-book/handling-overload/)
preserves that capacity. Require a known valid request to succeed. Compare
client receipts, provider effects and the ledger at each forced interruption,
including the first moments after reopening. A correct final balance can
conceal an earlier unauthorized credit. Keep missing observations alongside
confirmed failures. See the [failure and recovery experiments](resilience-study.md)
for the cases exercised and the limits of their evidence.
