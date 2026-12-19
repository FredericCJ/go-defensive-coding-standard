<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Failure and recovery experiments

**GDCS 5.0.0-rc.4 · 19 December 2026 JST · Linux amd64**

Two buyers got the last seat. All accesses to the counter were atomic,
the final counter was zero and the race detector was silent. The second
receipt exposed the error. In a different experiment, refusing every
sale preserved inventory under a partition and broke every useful-service
promise. For both experiments we had to look beyond the final balance.

See [Integrity and continuity](resilience.md) for the corresponding
design obligations and [assurance claims](assurance.md) for the
distinction between a controlled exercise and an operational result.

## Hypotheses and method

1. A locally correct mechanism can leave a larger invariant unprotected.
   Expect at least one prohibited history despite a successful local check.
2. Reuse, cancellation and collection can leave access or capacity outstanding.
   Expect an explicit ownership boundary to prevent premature reuse.
3. An apparently harmless field can change meaning at a later interpreter.
   Require the authorized value to survive every step, or refuse its use.
4. Transaction completion, message delivery and business completion can
   diverge. Require the same decision after reconciliation, including
   across retries, concurrent writers and ambiguous replies.
5. An operation may need to stop while another must continue. Expect
   positive progress controls and independent arrival records to expose
   safe but unusable designs.
6. A signed conclusion can conflict with the signed observations.
   Recompute the decision and retain findings even with incomplete evidence.

For each compiler we ran 22 top-level Go tests with race detection and
two further tests against PostgreSQL 18.7. Within the first group one
test checks 30 signed evidence scenarios. Both groups ran in isolated
Docker containers. All 24 tests passed on both pins. A passing paired
test requires the intended adverse observation **and** its specified
control. These are purposive examples. Pooling the subcases into a
detection rate would assume comparable populations and independent trials.

| Study | Question | Top-level tests per pin |
|---|---|---:|
| B36 | Does the protected operation include the business decision? | 5 |
| B37 | Who still owns memory, capacity or an open handle? | 2 |
| B38 | Do successive consumers agree about the field? | 5 |
| B39 | What committed under the actual isolation level? | 2 |
| B40 | Can replay or a restarted peer change the outcome? | 6 |
| B41 | Can authorized work continue without spending twice? | 3 |
| B42 | Can an independent evaluator justify the verdict? | 1 |

## B36 · Decisions that span operations

Both orders of two buyers were forced after both read one available
seat. Separate atomic loads and stores issued two receipts against one
debit. A conditional update issued one. This model permits no restock.
A counter that can return to an earlier value needs a separate argument
about identity and intervening events.

A failed lock attempt followed by a read of a separately published but
stale snapshot allowed a revoked action. Checking the generation at
the authority prevented it. In a one-seat pool a callback waited for
a resource held by its own caller. The virtual deadline expired. The
callback completed when the caller first returned the seat.

A local error variable inside a once-only initialization path hid the
first failure from the next caller. A shared result retained it until
the owner replaced the generation. In the cancellation case the callback
had already entered. Reusing the buffer early let it see and erase the next
tenant's payload. Joining before reuse protected the next tenant. All
memory accesses were ordered. The tests establish these schedules only.

## B37 · Storage after logical release

A zero-length slice retained a pointer in its backing array to a 64 KiB
page. The associated spool file was still usable. Clearing the owned
slot and closing the handle removed those witnesses. We made no prediction
about collection time or when the operating system would reclaim memory.

A one-byte view with capacity one still held a 64 KiB allocation. Charging
only visible capacity admitted two generations totaling 128 KiB against
a 96 KiB budget. Charging the full backing allocations refused the second
generation while the first was borrowed. After release the new generation
fit even without a reuse hit. The quantities count owned payloads only.
The [paired study](memory.md) and [continuous study](continuous.md)
measure actual runtime and process behavior separately. The tighter target
in B21 reduced median container peaks on both compilers and increased
steady p99 latency in 19 of 20 pairs. This shared-host observation supplies
no universal tuning value.

## B38 · Interpreters and stored data

The 23 local inputs included nearby valid data. An adapter that authorized
one spelling and decoded again could consume a different identity.
The control rejected ambiguous multiplicity and consumed one parsed value.

| Destination | Inputs | Observation and control |
|---|---:|---|
| Query identity | 5 | Duplicate and encoded names or repeated decoding changed the decision. Preserve one authoritative representation. |
| Stored HTML | 3 | Direct interpolation changed markup or entity meaning. Contextual rendering preserved the original field in text and a quoted attribute. |
| Link | 3 | A syntactically valid URL still needed a permitted scheme and host. The approved HTTPS link retained its query. |
| Log | 3 | A physical line break could split a record. The control distinguished it from literal escape characters and ordinary text. |
| Spreadsheet export | 9 | CSV round trips retained every original field. The selected importer policy refused five possible formulas and preserved four ordinary fields. |

The CSV policy examines four leading operators after specified ASCII
whitespace. It can refuse legitimate values such as signed numbers.
Define the column type and test the actual importer's behavior before
adoption. The tests use inert markers and local encoders. They do not
exercise a browser, spreadsheet, authorization server or log pipeline.

## B39 · Transactions and rollback

We started a fresh private PostgreSQL cluster per test, disabled TCP
and used two independent sessions through local sockets. The condition
was simple. At least one of two people must remain on call. Both sessions
observed two people before either left. One committed its change first.
The second attempted a change to the other row with a count predicate.

| Effective isolation | Second decision | Final people on call |
|---|---|---:|
| Repeatable Read | The count still permitted departure. Both transactions committed. | 0 |
| Serializable | SQLSTATE 40001. A fresh transaction observed one person and updated no rows. | 1 |

The two transactions never overwrote the same row. Counting conflicting
row writes would miss the violated predicate. See the engine's
[isolation guarantees](https://www.postgresql.org/docs/18/transaction-iso.html)
and [retry guidance](https://www.postgresql.org/docs/18/mvcc-serialization-failure-handling.html).
There was no external effect inside the retried transaction.

In the rollback exercise a second session inserted a journal entry while
the first transaction was open. Rolling back the first left the second
entry intact. Running both inserts on the original transaction left no
entries. This tests real session semantics using the Go harness and
PostgreSQL client. It does not exercise a particular Go SQL driver, pool
reset, failover, power loss or a production database.

## B40 · Money, replay and inter-process communication

Across 808 combinations of 0–100 cents and one to eight recipients,
truncating every share lost money in 530. Assigning each residual cent
in stable recipient order conserved the total. Reversing the original
journal restored the starting amount.

Before and after commit, the caller saw the same missing reply. A stale
empty replica could not settle the decision. The protected design kept
the obligation pending until the authoritative journal could resolve it.
An operation key reused for a changed payee required a conflict. A
separate tenant could use that same key independently.

A fresh identity per dispatch could duplicate a payout after acceptance
but before recording the receipt. A stable provider identity survived
the modeled crash points. In six orders of three deliveries, each with
four possible interruptions, advancing to the highest observed offset
lost work in eight of 24 schedules. Checkpointing only a contiguous
completed prefix lost none. The journal, provider and stream are models.
Their contracts must be verified against the deployed services.

Two real Linux child processes returned replies using pipes. We replayed
the resulting bytes one at a time and as a combined batch. A single read
could miss the header, discard the next frame or publish a truncated
result. The bounded reader rejected every nonempty proper prefix of the
last frame. Reusing the request number accepted an old reply until we
also required the new generation. The harness controls fragmentation and
peer replacement. It does not prove peer authentication or kernel timing.

## B41 · Service under partition

Two offices shared three tickets. We enumerated all 64 assignments of
six requests to the offices. Selling independently from cached stock
oversold in 62 schedules. Rejecting every request stalled all 64.
With one right at the first office and two at the second, the control
conserved stock at every prefix and served demand within each local
allowance. Idle rights at one office cannot cover excess demand elsewhere
during the partition. This result assumes a single writer and durable
local accounting per office with no replenishment during the split.

A delayed prior owner attempted a write both before and after the new
owner's first write. A generation check serialized with the effect
rejected both stale attempts. Checking only when a worker starts left
a window after takeover.

With two pre-admission losses, the server reported 98 successes in 98
admissions. The caller observed 98 in 100 scheduled requests, below the
99-in-100 objective. The boundary control passed at 99. Removing a record
left an unknown outcome. Duplicating a record could not replace it.

## B42 · A signed observation can contradict its verdict

A predeclared test plan required a timely refusal without authority and
at least two timely acknowledgments out of three after takeover. Only
the current generation could commit. Test keys signed bounded histories.
A separate evaluator checked subject, target, plan, runner and signature
before reconstructing effects, deadlines and progress.

| Expected and observed classification per compiler | Cases |
|---|---:|
| Complete pass at the boundary | 1 |
| Evidence gap only | 14 |
| Confirmed finding only | 7 |
| Both finding and gap | 8 |

### When the clock contradicts the event order

**Hypothesis.** A timing fault can leave enough independent evidence to
rule out the objective. Use a trusted sequence of distinct terminal
refusals. Change only the ticks from 1, 2, 3 to 2, 1, 3. Each refusal
is a miss because the objective after takeover requires successful sales.
The goal is two sales in three attempts.

In the RC3 test evaluator, the ordered history yielded a finding.
The regressing clock yielded a gap alone. The fixture still blocked a
pass, but lost the known shortfall. With the same clock regression,
two confirmed refusals and one unknown also lost the finding. Even a
successful third sale cannot meet the minimum.

RC4 counts distinct terminal misses that survive the clock fault.
Subtracting those misses from scheduled work gives an upper bound on
possible successes. If even that bound is too low, report a shortfall
and keep the clock gap. This assumes the identities and outcomes remain
trustworthy. A timeout marker models a separate caller observation of
expiry. The fixture treats a marker dated before the deadline as
inconsistent and leaves the outcome unresolved. An apparently late
acknowledgment alone is inconclusive when its time is unreliable.

Both compilers passed the 22 original cases and eight additions. The
new controls include a duplicated refusal, a single refusal with two
unknowns, a late acknowledgment, a stale writer and independent expiry.
The same refusal twice cannot eliminate two possible successes.

During calibration a regressing timestamp caused the model to discard
an observed commit. We changed it to preserve the event and report the
timing gap separately. The controls now include reordered times, stale
acknowledgments, missing and duplicate duties, an altered signed record
and a runner's pass contradicted by the history.

This is a test-only evaluator with synthetic Ed25519 keys and logical
ticks. It introduces no new trust root or general claim parser in
`gdcs aggregate`. Require a domain reviewer to check the business
semantics, the independence of observations and the actual fault envelope.

## X02-M1 · Can a correct total hide the wrong recipient?

**Question.** Does explicit roster reconciliation detect an error beyond
a competent business test under GOV-09 and INP-06? The
[handbook](operations.md) describes the handoff. This companion trial
is separate from the 24 B36–B42 tests. Its label is local to this study.

In a separate race-enabled Go test on each compiler, enumerate all
27 length-three sequences over A, B and C, allowing repetition. A roster
requires one component of 100 units per beneficiary. Source, generation
and revision are fixed. An explicit list of the six permutations supplies
the oracle. The control counts occurrences, the mutant bypasses that
guard while checking size and total, and the repair restores it on a
fresh call. Neither a crash nor a blanket refusal counts as success.

Suite A independently checks the amounts released per beneficiary and
progress on valid inputs. Suite B adds a comparison of the sorted source
and expected keys. Both evaluate the same handoffs. An incorrect final
result must trip the intended checks. Five further cases cover confirmed
empty, missing expectation, a legitimately repeated component, a label
change and truncated input.

| Result per compiler | Control | Mutant | Repair |
|---|---|---|---|
| Valid permutations released | 6 of 6 | 6 of 6 | 6 of 6 |
| Wrong releases | 0 of 21 | 21 of 21 | 0 of 21 |
| Extra cases correct | 5 of 5 | 5 of 5 | 5 of 5 |

Both suites caught all 21 wrong releases, with zero additional detections
from Suite B. For AAC the mutant issued 300 units. The roster check
identified a missing B and an extra A. This diagnoses one fault. It
does not show an improvement in native checker coverage. The controls
used the same fixture author and no durable payment destination.

Next, omit an entire partition before the importer discovers it. Test
whether an independently held roster can reveal the missing work when
every received record is correct. Independent transfer, process restart
and service behavior are outside this trial.

## Reproduction and limits

Build the maintenance tool and kit as described in the README. Use
Linux amd64 with Docker. Run the following in a disposable checkout.
The release option replaces the two study records. Omit it for CI runs
that write under `build/`.

```sh
gdcsdev kit
gdcsdev resilience 1.26.12 --release
gdcsdev resilience 1.27.5 --release
gdcsdev verify-resilience
go test -race -count=1 ./internal/rc3study ./internal/resilience
go test -race -count=1 -v ./internal/closurestudy
```

The driver uses the pinned compiler images. It compiles a static
test executable for a separate digest-pinned PostgreSQL image. Neither
test environment has network access. Both use four CPU equivalents,
a 3 GiB memory limit, a read-only container root and temporary storage.
Database trust authentication is confined to the disposable local socket.
Inspect the two `evidence/resilience-*.json` transcripts, source hashes,
compiler identities, image digest and time intervals. The verifier
requires all named tests, child cases, SQL witnesses and the separate
population transcript with its recipient discrepancy and counts. A digest binds
bytes. Independent repetition and review remain necessary.

All six hypotheses held for the selected examples. Use the counterexamples
to choose failure points for adopter trials. Before making a claim, repeat
with actual stores, transports, dependencies, load and recovery procedures.
The study provides no estimate of field defect frequency, service uptime
or suitability for a particular safety class.
