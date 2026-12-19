<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Business obligations

A payroll handoff contains three instructions for 100 units each.
The approved roster names A, B and C. The handoff names A, A and C.
Every instruction parses. Both totals are 300. If the receiver executes
the file, A receives twice the amount due and B receives nothing.

Start a review with three questions. **What work was due? Which effects
were authorized? What could the recipient actually use by the deadline?**
Answer them from observations that can expose omissions in the program
under review. If both the payroll job and its monitor discover employees
from the files that arrived, neither can identify an entire missing file.

## How to use this chapter

RC4 retains all 165 directives. The examples below apply existing duties
and propose five optional trials. A trial has no level, waiver policy
or automatic gate. Do not add its label to a configuration's computed
coverage. A defect that violates an existing duty remains a finding
under that duty even if the team chooses no trials.

| Use | Topics | Where to record the result |
|---|---|---|
| Clarify an existing duty | Entry points, allocation, version changes, restored restrictions, replay windows | Evidence for the named parent |
| Apply assurance guidance | Historical corrections, due schedules, shared dependencies | The applicable integrity or availability argument |
| Try an additional check | Population closure, decision time, joint publication, group floors, manual approval | A separate review note with the evidence and limits |

Apply the examples by behavior. A serial importer can lose a whole pay
period. A library can misallocate funds without running a service.
The host that promises a delivery time owns that service objective.
These examples concern non-safety-critical applications. They do not
establish sector compliance or real-time guarantees.

## Find every writer

**GOV-05, GOV-09, DOC-08, NET-08.** Trace a critical operation across
the shipped variants. A web handler, repair command and queue consumer
can all credit the same account. Give each independently failing duty
a review reference. Trace that reference in both directions between
the effect, entry point, authority and test.

| Path | Failure to challenge | Positive control |
|---|---|---|
| Adjustment API | A request for one tenant changes another | The authorized adjustment commits once |
| Maintenance command | A restored job bypasses the revision guard | An approved repair produces a receipt |
| Scheduled worker | No listener is mistaken for no continuity promise | An independent observer sees useful work during the declared fault |
| Read-only library | A caller's delivery target is imposed on the library | The library returns the right result within its documented input bounds |

Record the scope, owner, evidence and reason for each exclusion. Reopen
the decision when a new variant, administrative route or service promise
changes the facts. Include additional duties in the signed argument
as described in [Assurance](assurance.md). A digest binds the record.
A reviewer still has to find the missing route.

## Count the right work

### Trial 1 · Establish the expected population

**INP-06, NET-05, GOV-09.** For a result described as final, try reconciling
the expected population against the dispositions recorded for it. Establish
the source, generation, business key, revision and permitted multiplicity
from a roster or range independent of arrivals. Decide which corrections,
rejections and late submissions count before closing the period.

The following check permits the opening substitution. An equal-value
duplicate can replace an omitted component.

```go focus=1
if len(received) == expectedCount && total == expectedTotal {
    return publish(received)
}
```

Here is a bounded alternative for comparable, fixed-size keys. Validate
the source, size and key encoding before constructing either slice.
Keep amount and authority checks alongside it.

```go focus=2,9-11
func matches[K comparable](known bool, due, got []K) bool {
    if !known || len(due) != len(got) {
        return false
    }
    pending := make(map[K]int, len(due))
    for _, k := range due {
        pending[k]++
    }
    for _, k := range got {
        if pending[k] == 0 {
            return false
        }
        pending[k]--
    }
    return true
}
```

Use keys with well-defined, safe equality, such as a concrete struct of
validated identifiers and integers. For very large manifests, compare
ordered streams with a bounded merge. Equal lengths and the decrement
guard ensure that every expected occurrence is consumed exactly once.
A set would accept AAB for ABB. Two B components can be legitimate.

| Independent expectation | Received | Decision under this example |
|---|---|---|
| ABC | CBA | Close once after all other checks pass |
| ABC | AAC | Withhold final status and report missing B and excess A |
| ABB | BAB | Accept both components due to B |
| Confirmed empty | Empty | Close the empty period |
| Unavailable | Empty | Withhold or explicitly mark provisional |

A successful comparison does not commit anything. Bind the final
disposition to durable progress before advancing a checkpoint. For
an open stream, define a range before claiming completeness. Keep
provisional output away from consumers that assume a final result.

In the [population experiment](resilience-study.md), a test based on
RC3 obligations checked each recipient's entitlement. It caught every
wrong handoff in this small domain. The roster check identified which
keys differed. Whether it detects additional faults with independent
source partitions remains open.

### Verify each share

**NUM-05, DAT-07.** Splitting 101 units among three recipients with
ascending ID as the tie-break gives A and B 34 each and C 33. Splitting
in arrival order CBA instead gives C a unit owed to A. Both totals
are exact. Compare the complete allocation and the reversal against
the original postings. Repeat with permitted chunking, retries and
worker counts. An explicit first-arrival contract can legitimately
change a result when the order changes.

## Keep authority through change

### Trial 2 · Identify the decision clock

**NUM-06, DOC-08.** For each time-dependent decision, identify its event,
clock, effective interval, calendar version, lateness rule and uncertainty.
For a tariff change at midnight under a half-open interval, a reading
one second before midnight earns rate 7 even if it arrives a second
after midnight. A reading at midnight earns rate 9. A receipt-time
contract would require a different test.

Price historical work under its applicable policy. Check present authority
when granting a right. If the possible current times straddle credential
expiry, obtain fresh evidence or withhold that grant. An earlier event
timestamp cannot revive an expired credential. Test a repeated civil
hour and a restart as separate cases.

### Reconstruct a decision without posting twice

**GOV-09, SEC-10, SEC-11.** Link the result to its effective input and
policy versions. Reconstructing 10 percent of 1,000 should explain the
original 100. Replaying the same command recovers its recorded outcome.
A newly authorized correction to 12 percent can add 20 once under a
separate identity linked to the prior decision. Keep only permitted
evidence and state what can no longer be reconstructed.

### Exercise an old writer

**DOC-06, INP-03, SEC-09.** A label editor can decode a newer lot record,
change the label and write an older representation that silently drops
a shipping hold. Exercise the initial writer, editor and final reader
in every supported combination, including rollback. Probe the actual
shipping decision after restart. A conditional field update can preserve
the hold. An unsupported writer can refuse before publication. Verify
that an eligible lot still ships and that a concurrent new hold wins
over an edit based on stale state.

### Trial 3 · Read one authorized generation

**RES-08, API-03, CON-05.** An index and payload may each be valid but
belong to incompatible generations. Read the manifest once, acquire its
members and validate the complete set. A storage snapshot or a bounded
validate-and-retry protocol can also establish a permitted combination.

| Event | Acceptable observation | Counterexample |
|---|---|---|
| Stage generation 2 | Generation 1 while still authorized | New index with old data |
| Publish generation 2 | One permitted pair per logical read | Resolve the current pointer separately for each file |
| Withdraw generation 1 | Stop or revalidate affected reads at the declared bound | Serve a withdrawn pair because its checksums match |
| Reclaim | Release old members when no authorized reader needs them | Remove data while a permitted reader is using it |

Independent artifacts need no joint version. Test interrupted publication
and repeated reopening under the actual persistence contract. In-process
atomic publication cannot establish power-loss durability.

### Restore restrictions before serving affected subjects

**SEC-01, SEC-09, SEC-11, RES-08, CTX-06.** A snapshot at epoch 4 grants
A access. Epoch 5 revokes A. Reconcile the later restriction against a
surviving authority before reopening the affected path. Probe the primary,
replica, index and cache from the first possible disclosure. Observe the
revocation bound, repeat the repair and check that B still has authorized
service. A later valid regrant needs its own authority. Avoid reviving
erased content to explain its deletion.

### Trial 4 · Bind approval to what commits

**SEC-01, SEC-09, SEC-10, DOC-08.** An operator approves an adjustment
of 20 against revision 7. A worker commits revision 8 before submission.
Revalidate the approved subject, exact change, authority, prior revision
and validity interval at the point of effect. Record a conflict, obtain
fresh approval where needed and preserve one durable disposition per
operation. A retry should recover that disposition.

Test a changed amount, a stale form, expiry in the queue and duplicate
delivery. Check the destination ledger independently. A revision guard
can mask a retry-key defect. Keep that result visible. Decide in advance
which risks warrant dual control and how emergency repair is authorized.

### Follow an old command to its destination

**SEC-10, NET-05, RES-08.** A local duplicate cache expires after 24 hours.
A provider remembers the same identity for 48 hours. A restored queue
can redeliver it after 72 hours. In this example a window ends exactly
at its stated age. Test 23, 24, 47, 48, 49 and 72 hours after the first
effect, including a lost reply.

Local expiry at hour 24 need not cause a second effect. At hour 48 the
provider can also have forgotten. Reconcile with authoritative receipts
or isolate the replay before retrying outside the protected interval.
Include disconnected devices, quarantine and identifier reuse after
restart. Allow genuinely new authorized operations to proceed.

## Observe service from the caller

### Start from the due schedule

**GOV-09, NET-08.** A scheduled worker can miss a run before a process
exists. Establish logical run IDs and deadlines from an independent
calendar. Probe the first correct, complete and fresh result an authorized
consumer can read. Keep the original cutoff when retrying. A timely
retry can satisfy the same obligation once. A late repair remains late.

Suppose 23 of 24 hourly results are required. Keep the numerical decision,
integrity findings and evidence completeness separate.

| Timely | Missed | Unknown | Possible successes | Numerical decision |
|---|---|---|---|---|
| 23 | 1 | 0 | 23 | Met, with one recorded miss |
| 22 | 1 | 1 | 22 to 23 | Indeterminate |
| 21 | 2 | 1 | 21 to 22 | Missed, with an evidence gap |
| 23 | 0 | 1 | 23 to 24 | Met, with an evidence gap |

A clock fault can make the timing of a receipt uncertain. It cannot
turn a confirmed terminal refusal into a successful sale if the refusal
and identity remain trustworthy. If the same fault affects those facts,
reopen them too. Missing evidence prevents a positive assurance decision.

### Trial 5 · Protect a promised group floor

**NET-08, GOV-09.** Two groups have 99,900 and 100 eligible requests.
The service promises 99.9 percent globally and 99 percent for each
group. Losing every small-group request still meets the global floor.
Moving 99 of those misses to the large group lets both groups meet
their floors. Count distinct logical IDs globally even if group
memberships overlap.

Define which groups have binding promises before measurement. Diagnostic
segments need no imposed floor. Bound group cardinality and decide how
unknown membership and empty populations affect the decision. Compare
exact ratios before rounding. For example, 9,899 successes in 9,999
attempts fall below 99 percent even though the display rounds to
99.00 percent. Prevent overflow in cross-products.

### Challenge a common dependency

**GOV-09, NET-08, CON-06.** Two healthy mirrors share one unavailable
catalog. The monitor and recovery tool may need it too. Probe a real
retrieval from outside that dependency. If a cached object is approved
only while its age is less than 60 seconds, exercise 59, 60 and 61
seconds. Observe the safe stop, other useful work, capacity available
to repair and the return to normal operation. A lost observer leaves
a gap. A successful health check alone cannot establish service.

## Record the review

For each trial, describe the operation and variant, independent source,
permitted outcomes, owner, fault and smallest falsifying history. Link
a positive case, a failure, a recovery and an incomplete observation.
Include a competing actor when effects can overlap. Preserve the findings
and gaps together. State the limits of the example and the trigger for
reassessment. Obtain independent review before relying on the evidence.

The examples above are proposed review exercises except where the
[experiment report](resilience-study.md) records an observation.
No deployment objective or domain-specific certification follows.
