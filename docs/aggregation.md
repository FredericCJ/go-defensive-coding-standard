<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Verify a release matrix

One Linux build says little about a second target. A release plan fixes
the expected configurations before the jobs begin. The reviewer signs
the plan, protected runners sign their results and the reviewer signs the
recomputed decision. An omitted target blocks the release when it was in
the plan. A target omitted from the plan itself calls for independent
comparison with the shipping inventory.

## Approve a plan

Use a read-only evidence directory for verification and a separate protected
policy as described in the [conformity guide](conformity.md). Keep private
keys outside the job workspace. Start with the [plan example](plan.example.json).
Its dates, identifiers and digests are illustrative. Replace all of them.
Use lowercase hexadecimal SHA-256 throughout. Hash exact file bytes unless
a different encoding is specified below.

The reviewer checks the release inventory, selected files, claims, target
execution, tools, identity assignments and the reason for each exclusion.
Use a reviewer distinct from owners and job runners. Keep credentials for
signing runner observations out of reach of the software under test.

| Plan member | Meaning |
|---|---|
| `version`, `standard` | Integer 5 and the exact installed edition, including any candidate suffix. |
| `revision`, `policy` | Full 40- or 64-digit Git revision and digest of the external trust policy. |
| `reviewer` | Approved reviewer account for both plan and decision. |
| `start`, `expires` | RFC 3339 timestamps. Include the start instant and exclude the end. |
| `variants` | One to 64 entries. Assign a unique ID and configuration to each. |

For each variant, choose an `id` starting with a lowercase ASCII letter.
Use only lowercase letters, digits and hyphens, at most 48 characters.
Choose a `role` of `library`, `command`, `worker` or `service`. Supply a
`target` in GOOS/GOARCH form and the digest of the exact `subject` to ship.

Set `environment` to the digest of the approved manifest of build, scan,
execution and provenance inputs. Include all dimensions in the
[assurance chapter](assurance.md) even if the native checker does not
observe them. Set `configuration` to the digest of the expected native
context. Use the context preparation step before approving the plan.
Decode the context object into a Go map with string keys, then hash
the compact bytes from `encoding/json.Marshal`, without a newline.
The checker repeats this operation on the final report's `context`.

List all applicable `capabilities` from the assurance table, including
`open-source` and `distribution` where applicable. A service needs
`network-service`. Use an empty `claims` array if no additional claim is
made. Select `integrity` for preserved invariants. Only services and workers
may select `readiness` or `attainment`. Attainment requires readiness.
List each value once. The `jobs` object maps each required purpose to an
approved runner account.

| Purpose | Required proof |
|---|---|
| `configuration` | The full native conformity.json report for this context. |
| `execution` | Execution evidence on the named shipping target, with the workload, results and limitations. |
| `race` or `race-review` | Exactly one. Supply the race run or an independent assessment of a companion configuration, differences, justification and residual risk. |
| `review` | The coverage record, assurance arguments and attempt ledger described below. |
| Each selected claim | A separate proof for each named claim, with supporting observations and limitations. |

Sign the exact plan bytes and deliver the approved digest to the gate
over an independent channel. Never derive that expectation from the
directory being verified.

```sh
ssh-keygen -Y sign -n gdcs-plan -f "$REVIEW_KEY" plan.json
sha256sum plan.json
```

## Record each observation

For each purpose, join the ID and purpose with a dot. For example,
`importer.execution` has three files. Place the evidence in
`importer.execution.proof`. Write the statement in
`importer.execution.json`. The detached signature goes in
`importer.execution.json.sig`.

| Statement member | Value |
|---|---|
| `job`, `plan` | The joined name and digest of the signed plan file. |
| `subject`, `target`, `environment` | Match the approved variant exactly. |
| `observed` | RFC 3339 instant within the plan interval and no later than verification. |
| `evidence` | Digest of the nonempty proof file. |
| `status`, `reason` | One of passed, failed or incomplete, with a single-line explanation of 1 to 512 bytes. |

```sh
ssh-keygen -Y sign -n gdcs-job -f "$RUNNER_KEY" importer.execution.json
```

Supply complete configuration decisions for the baseline and every profile
activated by the plan. For the review proof, use a JSON object with exactly
three fields. Set `coverage` to the unique non-Advisory IDs for those
profiles plus every additional duty activated by a capability. For example,
a stateful offline importer adds SEC-10. Set `arguments` and `attempts` to
the digests of the retained argument record and complete attempt ledger.
Document additional behavior-specific obligations in that argument record.
For example, a worker promising continued service must address NET-08
even when its computed coverage omits it. Adding an unplanned ID to
`coverage` would invalidate the proof.
Review exclusions and deviations explicitly. Preserve failed, interrupted
and superseded attempts.

Reject duplicate keys. Keep plans, statements and review proofs at or
below 1 MiB each. The general file limit is 64 MiB. For larger execution
logs use a signed observation index and retain the referenced objects.

## Verify and countersign

Run from the evidence directory with a protected value of `PLAN_SHA256`.
Use a separate signing environment for the reviewer. Stop on any failure.

```sh
set -eu
set -- --trust-policy "$POLICY" --evidence-dir "$PWD" \
    --plan-sha256 "$PLAN_SHA256"
"$GDCS_HOME/bin/gdcs" aggregate "$@" --prepare >decision.json
```

Compare the decision with the approved plan, shipping inventory, signed
observations and retained objects. Verify the job identities and independence,
check every referenced digest and evaluate the evidence for each claim.
After approval, sign the exact decision, including its final newline.
Return the signature to the gate and run the final check against a frozen
copy using the same protected arguments.

```sh
ssh-keygen -Y sign -n gdcs-release -f "$REVIEW_KEY" decision.json
"$GDCS_HOME/bin/gdcs" aggregate "$@" >verified.json
```

Preparation exit 0 means eligible for review. Final exit 0 also requires
a valid signature over the freshly recomputed decision. A demonstrated
finding yields exit 1 even when gaps remain. Gaps alone, expired plans and
untrusted inputs yield exit 2. Block on every nonzero result.

The checker verifies bindings, configuration decisions and coverage IDs.
It relies on trusted runners for observations. It cannot establish whether
the external manifest describes reality, inspect every linked argument or
ledger entry, or decide whether a fault exercise supports a claim. Those
decisions belong to the independent review. Never infer operational
attainment from a passing configuration or readiness exercise.
