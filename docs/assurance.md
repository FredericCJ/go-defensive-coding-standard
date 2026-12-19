<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Release assessments and assurance claims

**GDCS:2027 pilot · 5.0.0-rc.4**

This chapter sets the conditions for reporting a release result or an
assurance claim. The examples illustrate those conditions. They supply no
evidence about an adopter. Independent technical review and adoption trials
remain open. Identify every assessment against this candidate as a pilot.
It grants no certification, safety integrity level or hard real-time guarantee.

## State the promise

An **objective** describes an observable result. A **claim** says which
subject met which objective, under what conditions and on what evidence.
Choose the narrowest subject that the evidence supports. A library can
preserve an invariant without operating a service. A deployment can miss
its availability objective while running the exact binary that passed
release assessment.

| Result | Minimum scope and evidence |
|---|---|
| Development check | Record the revision, selected checks, tools, configuration and omissions. Use it to find defects during development. |
| Configuration assessment | Bind one subject and build configuration to its version 5 manifest, evidence packet, review decisions and authenticated results. |
| Release assessment | Reconcile all required configurations, capabilities and claims against the approved release plan. Identify omitted claims explicitly. |
| High Integrity (`integrity`) | Identify invariants, owners, authoritative observations and the faults under which the subject preserves them. |
| High Availability readiness (`readiness`) | Identify the deployment envelope and results of representative load, fault and recovery exercises. |
| High Availability operational attainment (`attainment`) | Identify the actual deployment, observation period, eligible population, objective, measured outcomes and evidence quality. |

Select integrity and availability independently. Libraries, commands, workers
and services may claim integrity. Availability applies to services and workers.
Operational attainment requires readiness and a separate observation of the
actual period. A rollout spanning several versions needs evidence for that
mix. Preserve historical results even when later changes prevent reliance on
them for current operation. Never project attainment into a future window.

For each claim, identify the owner, subject digests, configuration, assessment
date, reviewer, expiry, assumptions, exclusions, external duties, known limits
and conditions for reopening it. State what would disprove it. Require
evidence that the operator, caller, provider or other responsible party met
each external duty on which the result depends.

## Determine applicability by behavior

Start with the baseline for each library, command, worker or service. Inspect
the selected files, generated and embedded assets, module graph, native
dependencies, runtime features and deployment inventory. Include alternate
entry points and delegated work. Repeat for every supported variant.

Select all applicable profiles. The table gives the additional duties for
each capability. Profile membership in the register identifies the default
group. A capability can activate an individual duty outside that group.
Optional assurance claims never control whether these duties apply.

| Capability | Observable trigger | Coverage |
|---|---|---|
| `state` | Ordered workflow, durable mutation or scarce resource | SEC-10 |
| `replay` | A retry, restart or redelivery can repeat an effect | SEC-10 |
| `sensitive-data` | Handling confidential or personal information | SEC-11 |
| `protected-api` | Protected actions, objects or fields, including batch access | SEC-09 |
| `identity` | Authenticating users or validating sessions and credentials | SEC-07, SEC-08 |
| `provider` | Identity, authorization or delegated consent provider | SEC-14 |
| `audit` | Making security decisions or maintaining their audit trail | SEC-12 |
| `file-release` | Redistributing untrusted files | SEC-13 |
| `media` | Terminating media security or handling protected WebRTC streams | NET-09 |
| `network-service` | Operating a network service | Full service profile, including SEC-07 through SEC-14, NET-07 through NET-09 and DEP-10 |
| `constrained` | Memory-sensitive workload | Memory-sensitive profile, MEM-09 and MEM-10 |
| `native-memory` | External allocation or mapping | External-memory profile, MEM-11 through MEM-13 |

Public projects also select `open-source` for GOV-07 and GOV-08. Shipped
artifacts select `distribution` for DEP-08 and DEP-09. These profiles can
overlap. A public library distributing binaries with a memory-sensitive
native allocator needs both profiles as well as the two memory profiles.

Record each inclusion and omission. An exclusion requires a reason, evidence,
owner, independent review and invalidation trigger. A single negative decision
can support multiple named exclusions when it establishes each one. For
example, an absence of browser builds can address the browser bridge under
SYS-06. It cannot exclude an unrelated foreign interface. Treat contradictory
inventories as a gap until independently resolved. Cover any duty outside
the configuration checker's profile set with signed evidence at release.

## Failure decisions in RC4

Apply [Integrity and continuity](resilience.md) to critical operations.
A worker promising continued service must cover NET-08 even if it exposes
no network endpoint. Keep `coverage` equal to the exact non-Advisory
set computed from profiles and declared capabilities. If NET-08 is
outside that set, document it and its evidence in the retained argument
record. Bind that record through the signed review proof's `arguments`
digest. Require independent review of the content. The verifier cannot
infer this operational promise from a worker's configuration.

Use [Business obligations](operations.md) to examine scheduled work,
corrections and dependencies shared by the active and recovery paths.
Where a clock fails, bound the possible successes using independently
trusted outcomes. Keep a confirmed shortfall and a timing gap together.
The five optional trials there add no new profile or claim prerequisite.

For each claimed mode, freeze a fault matrix before observation. Record
the authority, fault onset, scheduled demand, forbidden effects, permitted
responses, minimum useful service, resource ceiling, deadline and recovery
guard. Reconcile independent observations against this matrix. Preserve
both the raw evidence digest and the review decision. The reference
aggregator verifies signed claim statements and evidence digests. It
cannot infer the truth of business invariants from opaque attachments.
The B42 evaluator is a worked test model. It grants no production approval.

## Freeze the release matrix

The [release matrix procedure](aggregation.md) gives the signing steps,
job names and evidence format for the reference checker.

Before collecting results, approve and sign a plan under independent policy.
Identify each shipped artifact or source archive, its supported combinations,
job purpose, evidence producer, acceptance criteria and required claims.
Keep the original plan. An approved correction must identify the change
and reopen affected results. Dropping a failed target after observing the
failure cannot make the original release pass.

Give each variant its own configuration, execution and review jobs. Add a
race job where supported. Where unsupported, retain an independent review
of the limitation, companion runs and residual risks. A review cannot excuse
a missing required race test. Include a distinct job for each promised claim.

| Example job | Evidence needed |
|---|---|
| Library on Go 1.26.12 | Execute minimum-version consumer and package tests for the supported source set. |
| Library on Go 1.27.5 | Exercise newer gated files and compare the promised API and behavior. |
| Linux amd64 executable with cgo disabled | Record shipped bytes, build inputs and results on that configuration. |
| Related cgo-enabled race build | Compare selected files, tags and tests. Address differences separately and retain the race result. |
| Additional host or architecture | Execute required host or target tests. A cross-build covers compilation only. |

Bind results to the revision, subject, module versions, OS, architecture
features, compiler, tags, cgo, build mode, linker options and runtime settings.
Record image and builder identities, actual dependencies and replacements,
generators and inputs, effective policy, checker and schema versions, scanner
database digest and age. Compare these with independent expectations. Keep
secrets out of evidence. Use protected identities or versions for secret
inputs. Unresolved differences leave a gap.

Trace each product requirement and forbidden outcome to its affected variants,
assets, implementation and executed test or scoped review argument. Check
reverse links for missing owners and orphaned behavior. Resolve symbols and
assets in the actual build. A matching string alone cannot show that the
test reached the relevant branch. The reviewer decides whether the evidence
addresses the stated risk.

## Preserve outcomes and make the decision

Isolate untrusted execution from signing and promotion. Use independently
approved identities for review and measurement. Check ownership, key
separation, revocation, expiry, context and attachment digests. A valid
signature establishes provenance within the trust policy. Review the
substance of the signed observation separately.

Preserve the first attempt before retrying. Retain job and launch identities,
timestamps, reported events, missing or skipped work, aborts, replacements
and reasons. Reconcile a terminated process with an external supervisor.
Distinguish a failed assertion or rejected build from a missing tool,
unsupported target or interrupted runner. When attribution is uncertain,
report a gap and retain the diagnostic.

For each obligation record the applicable subject, method, expected result,
observation and disposition. Share a measurement only when its scope,
dependencies and validity still match. Issue a fresh signed decision for
the new release. For CON-02, for example, assess copy safety, order, time
under lock, release pairing, transfer and re-entry separately. A bounded
exception for time under lock leaves an unmatched acquisition unresolved.

**Findings and gaps are independent.** A trusted observation contradicting
a binding requirement is a finding. An absent or untrustworthy observation
is a gap. Preserve every established finding even if a later stage cannot
finish. These cases assume a trusted report and a test requiring at least
100 successful operations with no errors.

| Observations | Assessment | Exit |
|---|---|---|
| 100 successes, all bounds met, all other evidence complete | Pass | 0 |
| 99 successes and one confirmed timeout | Finding and sample gap | 1 |
| 99 successes and no observed error | Sample gap | 2 |
| Only an invalidly signed record reports a timeout | Trust gap. Investigate origin. | 2 |
| A trusted assertion failed and a required scan is absent | Finding and scan gap | 1 |

Invalid use or inability to emit a trustworthy report requires exit 2.
Every nonzero exit blocks promotion. Missing, stale or mismatched reports
also block it. Verify the plan, signed results and aggregate independently.
Require all planned subjects exactly as specified, no unresolved blocking
findings or gaps and every promised claim prerequisite satisfied. Retain
support for a narrower result separately when the wider assessment fails.
Report external framework gaps independently.

The reference kit checks bindings and coverage. Reviewers must inspect the
underlying arguments, attempt ledger and domain observations. A listed ID
or a digest cannot demonstrate a correct verdict. The preparation mode of
`gdcs aggregate` can return zero for an eligible decision awaiting signature.
Run the final verification independently without `--prepare`. Require the
reviewer's signature on that exact decision before promotion.

No Mandatory duty or promised claim prerequisite admits a waiver. A Required
deviation needs the independent decision, scope, controls and expiry under
GOV-02. A false positive needs proof of compliance. Inapplicability requires
an absent trigger. An unresolved interpretation leaves a gap. Preserve all
decisions, including superseded ones, and verify compensating measures.

## High Integrity

For each externally significant invariant, record a stable ID, units,
authoritative state, valid transitions, owner, protected actors, failure
assumptions, observation point and falsifying example. Test each promise
against the actual consistency and storage contracts. Retain ordered
observations as well as the final state. A subsequent repair can conceal
an earlier prohibited effect.

1. Distinguish admission, commit, durability, acknowledgment and unknown
   completion. Identify the postcondition established before each response.
   Specify whether cancellation can still win and how to reconcile a lost
   reply. A queue receipt may promise admission alone.
2. For replayable effects, bind identity to tenant, operation and payload.
   Set the deduplication horizon, simultaneous duplicate policy, conflict
   response and behavior after expiry. Test interruption on both sides of
   commit, delivery and acknowledgment. Reconcile external effects too.
3. At mutation or disclosure, enforce the declared authority and revocation
   bound. Test concurrent writers, stale grants and delayed old owners.
   For isolation-sensitive work, check permitted histories under the deployed
   store's isolation mode, including conflicting updates across records.
4. For durable data, test replacement, restart, migration, rollback or
   forward repair and restoration under the promised faults. Verify the
   recovered frontier against acknowledged work. A process restart cannot
   establish power-loss tolerance. Bound detection and authorize repair of
   divergent state. Repeat a repair to check for duplicate effects.

An observed invariant violation blocks the claim regardless of frequency.
Missing authoritative observations prevent a positive decision.

## High Availability

Define the eligible work, owner, observation point, deadline, correctness,
freshness, resource envelope, dependencies, allowed degradation, exclusions,
window and budget before measuring. Decide how delayed and missing records
affect evidence quality. Count timely domain refusals as successes only when
they are correct under the stated contract. Refused eligible work consumes
budget even when refusal protects integrity. No budget permits a forbidden
effect.

For readiness, exercise overload, dependency loss, restart, drain, rollout
and recovery against the envelope. Include retries and internal fan-out in
one end-to-end budget. Verify timely progress for unaffected traffic classes.
Measure queue age, starvation and catch-up for workers. Test failure of the
monitoring path. When claiming failover or restoration, specify who can
write, how stale writes are rejected, permitted loss and the start and end of
recovery. Test backup access, keys and return to correct service.

When demand continues through a stall, drive arrivals independently of
completion. Reconcile scheduled, offered and admitted work as successive
stages. Count each eligible logical operation once in a disjoint final
category. Record physical attempts separately. Measure latency from the
original start across retries. Reconcile observations outside the server
so a failure before admission remains visible.

For operational attainment retain the actual deployment history, complete
window boundaries and coverage. Report numerator, denominator, unknowns
and missed objectives. An empty population or inadequate coverage leaves
attainment unestablished. Preserve confirmed violations alongside gaps.
Name the response owner, exhaustion action, renewal date and invalidating
changes. Reassess affected results after configuration, capacity, dependency
or authority changes. Preserve failed windows.

## Workload evidence

For MEM-09 and MEM-10 freeze the input digest, launch IDs, independent runner,
hardware, runtime, isolation, sampling, concurrency and arrival model.
Prescribe a duration or operation count and tolerance for each phase. Compare
raw observations with the plan and reconcile every launch, including aborts.
Keep forced collections outside uninterrupted measurements. Retain hard
failures even when sample counts are insufficient. A measurement protocol
with zero permitted errors remains binding regardless of a separate
operational availability budget.

For any statistical claim declare the unit of independence, sample size,
warm-up policy, estimator, precision, outlier treatment, uncertainty and
correlation assumptions. Distinguish a median of trial summaries from a
pooled percentile and from the worst trial. Under an independent constant
miss probability, zero misses in 100 attempts still gives a one-sided 95%
upper bound of about 2.95%. Clustered outages invalidate that calculation.
Ten launches establish a minimum repeat count only.

## Worked example · Reservation service

The following scenario and figures are hypothetical. An API, importer and
queue worker share an authoritative store. Each tenant has 40 units.
Only reservations and cancellations change the balance. The store honors
its transaction and recovery contract across process and connection loss.
The claim excludes loss of the store or region.

| Invariant | What would disprove it |
|---|---|
| Free plus actively reserved units equal 40 per tenant | A committed transition changes the total. |
| No negative balance or unauthorized cross-tenant effect | A competing writer oversells or modifies another tenant. |
| At most one effect per tenant and operation key during a 24-hour replay window | Replaying a committed request after restart debits again. |
| Acknowledged reservations survive the named failures | An acknowledged, uncancelled reservation disappears after restart. |

The inventory owner checks the transaction history, response log and consumer
effects. A clean control must reserve one available unit. Rejecting every
request could satisfy the at-most-one condition while delivering no service.

| Challenge | Expected evidence |
|---|---|
| Two writers race for one remaining unit | One commit under normal conditions, no overdraft and a consistent history. |
| Disconnect after commit, then retry | The same result or an authoritative status query, with no second effect. |
| Change quantity under the same key or reuse it in another tenant | A conflict for the changed request and independent tenant records. |
| Cancel before commit or lose confirmation during cancellation | A definite rejection only when no effect occurred. Otherwise reconcile the actual outcome. |
| Revoke a grant or resume a displaced writer | No forbidden mutation or event after the authority cutoff. |
| Interrupt delivery, migration or restore | Reconcile state and events, replay safely and verify every acknowledged commitment. |

The service uses a rolling 28-day objective of 99.9% correct responses within
250 ms, observed at the client boundary. A sold-out response must reflect
authoritative state at the decision point. An overload refusal counts as a
miss. A retry within the deadline retains the original start time.

| Final category in one complete window | Logical operations |
|---|---|
| Correct, fresh and timely | 99,870 |
| Correct but late | 50 |
| Timeout | 35 |
| Overload refusal | 25 |
| Other failure | 20 |

The observer reconciled 100,000 eligible operations. The measured fraction
is 99.87%. The service missed 130 operations against a budget of 100, an
excess of 30. This window misses the objective. The challenge table gives
expected observations only, so integrity remains unassessed. A confirmed
duplicate debit would block integrity even in a window meeting the service
objective. A recovery plan allowing five minutes of acknowledged data loss
would contradict the durability promise for the same fault.

## Pilot and review

Before stabilizing a claim, obtain independent review of its normative
changes, verification mechanisms and an end-to-end example. Record
conflicts of interest, disagreements and their resolution. Require repeatable
evidence for each published gate and a migration decision for every affected
obligation. Keep unsupported claims provisional.

Compare frozen revisions of a library, a stateful offline importer and a
service with independent adopters. Exercise a native boundary and additional
host where supported. Record setup and CI cost, review time, exclusion
reasons, disagreements and surviving seeded defects. Separate calibration
from held-out cases. Report denominators, unresolved gaps and limits of the
evidence. These pilots cannot substitute for review of an adopter's own
release.
