<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Migrating from GDCS 4 to GDCS 5

**GDCS:2027 pilot · 5.0.0-rc.4**

Keep the v4.0.0 installation, reports and approvals together. Use the
candidate in a separate environment for evaluation. The checker entry points
remain in Go. The assessment contract changes. An old approval cannot
authorize a different edition, subject or configuration.

Coming from Python or shell scripts? Follow the archived
[v3 to v4 instructions](https://fredericcj.github.io/go-defensive-coding-standard/v4.0.0/migration/)
first. The [original comparison](migration-study.md) measured the transition
to Go. Its timings and command-line observations do not evaluate v5.

## Moving from the earlier v5 candidates

Moving from RC3 to RC4 leaves all 165 directive records, computed coverage,
report formats and checker behavior unchanged. Bind evidence to the new
edition and register digest. Review the five optional trials in
[Business obligations](operations.md) where relevant. Keep any trial
notes in the supplementary argument. Do not add pilot labels to the
profile list or treat a trial as a new blocking requirement.

For implementations based on the B42 teaching example, repeat the
timing-fault cases. A clock regression must not conceal a shortfall
that follows independently from terminal outcomes.

RC3 revised 27 directives from RC2, 14 of them newly revised since v4.
The 165 IDs, levels, profile memberships and v5 report formats carry
forward. B34–B35 came from RC2. B36–B42 came from RC3.
Reassess the new edition and regenerate affected evidence. The same
checker executable cannot transfer an earlier review to a new policy.

| Revisit | IDs | Evidence to renew |
|---|---|---|
| Failure modes and scope | DOC-08, GOV-09, ERR-03, CTX-06 | Operation promises, stop and continue decisions, authority and recovery |
| Concurrent decisions | API-03, CON-01, CON-02, CON-05, CON-06, CTX-05, TST-04 | Forced interleavings, lock dependencies, cutoff and join witnesses |
| Storage and GC | RES-01, MEM-08, MEM-10, MEM-14 | Admission arithmetic, overlap, timely release, pressure and recovery |
| Trust boundaries | INP-01, INP-04, SEC-01, SEC-04, SEC-05, NET-02 | Authorized identity, sink policy, actual output consumers and IPC authority |
| Durable effects | NUM-05, RES-05, RES-08, SEC-10, NET-05, NET-08 | Conservation, deployed isolation, acknowledgments, replay and progress |

Use [Integrity and continuity](resilience.md) to select applicable
obligations. Compare [the experiments](resilience-study.md) with the
actual transport, provider, workload and failure model. Exercise both
directions of a rolling upgrade where old and new writers may overlap.

The [teaching catalogue](mistakes.json) is supplementary. A matching
exercise or a completed lab carries no assessment credit.

## Review the changes

All 165 IDs, levels and profile memberships carry forward. Use the
[per-directive change record](changes-v5.json) to find revised requirements,
applicability, limits and evidence. Review the [assurance chapter](assurance.md)
even for unchanged entries. Actual behavior can activate duties beyond a
profile. An offline importer can need SEC-10 to address a replayed update.

| Starting point in v4 | Migration action |
|---|---|
| Approved suppression or exception | Reconcile each affected duty, scope, evidence, owner, expiry and compensating control. Reissue the decision where warranted. |
| Formatters selected by module | Check explicit Go build constraints per file. A Go 1.27-only file in a Go 1.26 module uses the newer pinned formatters. |
| Project manifest and evidence packet | Use format 5 for both. Recreate context and signatures. Review each profile reason, target, requirement and exclusion. |
| Workload described by a label and limits | Add unique planned launch IDs, input digest, environment and a target with tolerance per phase. Account for failed and missing launches. |
| One native assessment per configuration | Retain each result. Add a signed release plan and independent evidence of coverage across variants. |
| One reported status | Keep both confirmed findings and evidence gaps. Preserve every attempt before retrying. |

## Install the kit separately

Use a disposable Linux amd64 runner with Docker. Verify the distribution
against the signed revision and independent expectations. For a published
release, verify the immutable release and each asset's provenance before
extraction. For a review build, compare the bytes with a trusted rebuild.
Review artifacts have no release attestation.

In the verified distribution directory, install the matching archives
together in a new directory outside the assessed checkout.

```sh
set -eu
version=5.0.0-rc.4
sha256sum -c SHA256SUMS
export GDCS_HOME="$HOME/gdcs-$version"
mkdir -m 700 "$GDCS_HOME"
tar -C "$GDCS_HOME" -xzf "gdcs-$version-conformity.tar.gz"
tar -C "$GDCS_HOME" -xzf "gdcs-$version-config.tar.gz"
tar -C "$GDCS_HOME" -xzf "gdcs-$version-ci.tar.gz"
"$GDCS_HOME/bin/gdcs" version
```

Install the kit read-only for project jobs. Reconcile the reference lint
profile, Git attributes and EditorConfig with local policy. Review the
Dockerfile and CI templates before enabling them. Restrict runner access,
discard the worker after use and keep release credentials out of project
tests. Use approved module and scanner services.

## Exercise both versions

Use separate complete checkouts at a frozen revision. Begin with a passing
case, a known violation and an intentionally missing required input. For
each version set `GDCS_HOME` to its verified installation. The preliminary
checker accepts manifest versions 3 and 4 for transition work. Full
configuration assessment requires version 5.

For a project whose modules all target Go 1.26, run each line as a separate
job from the adopter checkout. A module requiring Go 1.27 must use a
compatible compiler.

```sh
GO_VERSION=1.26.12 "$GDCS_HOME/bin/gdcs" adopt
GO_VERSION=1.27.5 "$GDCS_HOME/bin/gdcs" adopt
```

Archive `gdcs-reports/VERSION/`, exit codes and CI logs outside the
checkout before repeating a job. A rerun can replace that directory.
Compare selected files and modules, target, rule IDs, JSON and SARIF
locations, findings, unexecuted stages and external control gaps. Explain
every changed verdict against the edition or tool change before proceeding.

## Convert the evidence

1. Create a reviewed v5 project manifest from the [example](project.example.json)
   and [schema](project.schema.json). Replace the illustrative inputs, runner
   names and digests. Preserve module language versions. Reconcile capabilities
   with the release inventory for each variant.
2. For each memory-sensitive workload, set `launches` and `schedule`.
   Declare the arrival model and concurrency. Set phase duration in
   nanoseconds or an operation count with a justified tolerance. Record new
   observations. An old free-text label cannot reconstruct a missing schedule.
3. Follow the [conformity guide](conformity.md) to generate fresh context,
   signed observations and a new evidence packet. Resolve every trace link.
   Supply deviation detail only with a deviation. Use distinct review and
   execution identities under protected trust policy.
4. Follow the [release matrix procedure](aggregation.md). Approve the plan
   before collecting job results. Include the actual shipping configuration,
   target execution, race evidence or justified companion review, and
   capability decisions. Sign and verify the final aggregate separately.
   An eligible draft in preparation mode cannot authorize distribution.
5. Check the release against independent artifact provenance and the
   announced scope. Check external framework obligations separately.
   Retain failed attempts, unresolved limitations and the reviewer’s decision.

A trusted blocking finding yields exit 1 even when gaps remain. Incomplete
evidence alone, invalid invocation or inability to produce a trustworthy
report yields exit 2. Block on either result. An exit of zero applies only
to the requested operation. The pilot supplies no independent approval.

## Roll back safely

Keep v4 decisions bound to their original environment. Restore the earlier
kit, pipeline, manifest and reports together if the pilot is interrupted.
Preserve disagreements and affected evidence for investigation. Returning
to an older checker cannot erase a demonstrated defect.
