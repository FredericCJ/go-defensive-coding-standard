<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Applying GDCS to its implementation

**v4.0.0-rc.1 · Linux amd64 · automated checks and maintainer review**

The project makes no claim of full conformity. The maintainer can run the
checks and review their coverage. Independent approval of enforcement changes
under GOV-04 remains open. The synthetic signatures used to test the checker
cannot establish that approval.

## Scope

The project manifest `.gdcs.json` covers the root module and
`tests/memory/continuous`. Both declare Go 1.26.0. Both use the 1.26.12
formatter, including when tested by Go 1.27.5. There are no declared
directive exclusions, tuning packages or external allocation adapters.

| Profile | Decision and review boundary |
|---|---|
| `baseline` | Include the tools, tests and workload drivers. Check isolated fixtures separately. |
| `open-source` | Include the public source, issue reporting and contribution process. |
| `distribution` | Include the Linux amd64 tools, archives, pipelines and publication process. |
| `service` | Omit for local commands. Service simulations run inside controlled tests. |
| `memory-sensitive` | Omit for the CLI. B17–B22 and B33 measure specific workloads and establish no deployment budget for these commands. |
| `external-memory` | Omit for the distributed CLI. Native ownership and mapping tests run in isolated fixtures. |

Revisit these decisions when the product, targets or delivery channels change.
The three selected profiles cover 148 directives. Of these, 18 are Mandatory,
119 Required and 11 Advisory. A full packet needs a decision for each of the
137 non-advisory entries, including those verified directly by a tool.

| Verification method | Non-advisory entries | What a reviewer must reconcile |
|---|---:|---|
| Direct | 8 | Tool identity, configuration, exact source scope and successful execution |
| Partial | 58 | Diagnostic coverage and the remaining behavior in each applicable package |
| Review | 46 | Recorded decision, owner, evidence and independent approval |
| Test | 25 | Expected result, observed behavior, platform, coverage and untested paths |

The external register selects 24 OSPS and seven SLSA entries. All 31 start
as missing without supplied decisions. The larger [security experiment](security.md)
also activates the service profile to test the reporter.

## Requirement trace

The maintainer owns this implementation trace. Use it to locate checks and
review the reverse mapping under GOV-09. For promotion, record the exact
revision, symbol, owner, method and evidence decision in the signed packet.

| Requirement | Implementation | Verification and retained evidence |
|---|---|---|
| GDCS-CHECK | Root · `check.Run` and `assessment.Boundary` | Compare exits, affected directives and JSON/SARIF on clean and defective projects. Inspect the profile, project and analyzer results. |
| GDCS-TRUST | Root · `contract.Decode`, `assessment.Snapshot` and `assessment.Evaluate` | Run unit tests and the conformity group. Check duplicate keys, stale approvals, changed attachments, checkout scope and output isolation. |
| GDCS-STUDY | Root · `study.Run`, `study.Verify` and `trials.Run` | Reconcile both compiler records, group counts, source digests, failed controls and database identity. |
| GDCS-STUDY | `tests/memory/continuous` · `service.exercise` | Inspect `TestBoundAndDrain`, the [B33 protocol](continuous.md) and raw measurements. Review saturation, cancellation and release. |
| GDCS-PUBLISH | Root · `register.GenerateWithDeviations`, `publish.Run` and `proof.Run` | Check regenerated registers, illustration results, rendered books and site. Retain the visual review and link checks. |
| GDCS-DELIVER | Root · `bundle.Run` and `consumer.Run` | Review the inventory, checksums and SBOM. Install the kit outside a clean project and test both GitLab matrix jobs locally. Verify hosted provenance separately. |

## Repeat the checks

Use the reviewed standard checkout, Docker and Go 1.27.5 on Linux amd64.
Build the maintenance command from the same revision. Keep its directory
on the path only while working in that trusted checkout.

```sh
CGO_ENABLED=0 go build -mod=readonly -trimpath \
  -o build/bin/gdcsdev ./cmd/gdcsdev
export PATH="$PWD/build/bin:$PATH"
gdcsdev kit
gdcsdev self 1.26.12
gdcsdev self 1.27.5
gdcsdev verify-study
```

Require each command to succeed. The two self checks exercise both modules
in the reference images with the repository configuration. Keep the CI logs
and exit codes. Module downloads may need network access. To retain a
structured report, run `gdcs check --report-dir /out` with a fresh directory in
the same controlled environment. These are preliminary checks.
[Full assessment](conformity.md) adds native release inputs and signed evidence.

The final command validates the retained study records against their source
inputs. To repeat the measurements in a disposable checkout, follow the
[release battery procedure](security.md). Keep the compiler records,
vulnerability database digest and scan time together. Review each failed,
skipped or absent check before accepting a result.

## Fixtures and compatibility

The original v3.1.0 lint run found three issues in the continuous driver,
five in the paired memory worker and 29 in the language and native fixtures.
The drivers now require clean lint results. The fixture gate keeps five
expected lint findings and checks typed analyzer observations separately.
The review in `docs/fixture-review.md` gives each location and purpose.
The ordinary module walk skips `testdata` and `vendor`. Review the fixture
inventory, actual diagnostics and any source movement on each change.

For comparisons, use the signed v3.1.0 reference and the candidate with
their own trusted installations against disposable copies of the same
committed sample. Compare success, findings and incomplete execution,
scoped modules, directive IDs and JSON/SARIF locations. Normalize only
timestamps and disposable paths for comparison. Preserve raw reports.
Tool hashes and edition inputs must identify the actual build. Reusing
an old approval across editions would break the context binding.

## Open review obligations

Apply the checklist in `docs/review.md` to each change and link every
manual or partial result to its reviewed revision. Inspect privilege separation
in CI, input and allocation limits, cancellation, cleanup and release provenance.
Record unresolved decisions, missing matrix coverage and reviewer independence.
A local execution of the GitLab jobs supplies no hosted GitLab evidence.
The preview remains untagged pending review. Release attestations must be
verified against the eventual artifacts and their protected build.
