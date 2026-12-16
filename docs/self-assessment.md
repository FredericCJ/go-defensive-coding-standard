<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Applying GDCS to its implementation

The repository manifest covers Linux amd64, both reference compilers and the
handwritten implementation including Go tests. The maintainer owns the following
invariants. Every change must include a regression test and review the
applicable manual and partial directives. Automation supplies check results.
Independent approval of our own pipeline under GOV-04 remains outstanding.

| Requirement | Scope and evidence |
|---|---|
| GDCS-CHECK | A checker result distinguishes success, findings and incomplete validation. Compare with the v3.1.0 command against the same Git tree. |
| GDCS-TRUST | Reject ambiguous input, preserve original signed bytes and recheck immutable inputs. Exercise duplicate keys, tampering and stale signatures. |
| GDCS-STUDY | Keep isolated passing samples and controlled failures. Account for every experiment, compiler, workload and input digest. |
| GDCS-PUBLISH | Keep directive identity, references, examples, evidence and navigation consistent in every publication. |
| GDCS-DELIVER | Inventory shipped dependencies, verify provenance and test the installed kit in an independent repository. |

## Transition baseline

At v3.1.0 the repository had no root module. The configured lint profile on
Go 1.27.5 reported three issues in the continuous driver and five in the
paired memory worker. Both need checked diagnostic writes and bounded cgroup
file selection. The continuous driver shadows an error. The paired worker
also has two conversions to review and lacks a package comment.

The four example modules and security fixtures passed. The native and language
experiments produced 29 findings, including deliberately invalid examples.
These findings need individual disposition. The analyzer template is outside
ordinary module analysis. During migration the existing checker gates the new
root module while the original study continues to run unchanged.

## Compatibility protocol

Use signed v3.1.0 as the reference. Run each implementation with its own
trusted policy and tools against disposable copies of the same committed
project. Match exit status, scoped modules, directive identifiers, JSON
and SARIF findings. Compare revision and tool inputs against each build,
not against the other edition's hashes. Discard timestamps and temporary path
prefixes for comparisons only. An assessment requires fresh signed evidence
for the current context. Keep raw reports unchanged.

Test a passing project, formatting defects, incompatible language versions,
missing tools, malformed policy, stale approvals, changed attachments and
workload failures. No internal tool failure may count as a detected defect.
