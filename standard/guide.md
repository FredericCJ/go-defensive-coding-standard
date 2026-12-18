<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Go Defensive Coding Standard

**Version {version} · MPL-2.0**

## How to use this standard

**GDCS:2027 pilot.** This candidate covers defensive programming in
non-safety-critical Go software. It offers no functional safety rating,
certification or hard real-time guarantee. Independent adoption and
technical review remain open. Treat assurance results as pilot findings.

Apply the directives to first-party Go code, tests, tooling and module metadata.
For each release, identify the revision, modules, supported targets and features.
Record which directives apply and why any others are inapplicable. A finding
belongs to a specific revision, build configuration and scope.

The Go specification defines language semantics. The selected formatter governs
layout. The requirements below set project policy. Reasons and examples explain
the requirements. The paired scenarios illustrate one property at a time.
Code excerpts assume the surrounding declarations, imports and error contracts.

**Mandatory** directives admit no waiver. A disputed result needs independent
evidence of compliance. **Required** directives allow bounded, independently
approved deviations under GOV-02. **Advisory** directives guide judgment and
carry no independent blocking decision.

**Direct** checks verify the named property on the inputs they examine.
**Partial** checks recognize selected patterns and require review of the
remaining cases. **Test** directives need execution evidence from the relevant
environment. **Review** directives require a human decision about design,
contracts or evidence. These categories describe verification methods, separate
from the obligation to comply.

All enabled diagnostics block until resolved or formally handled. An approved
decision must identify its exact scope, the controls that remain and when to
revisit it. Keep unresolved findings and unexecuted checks visible. Require a
clean rerun after narrow, justified suppressions. A successful automated run
supplies only part of a conformity argument.

## Engineering basis

The [MISRA compliance approach]({misra}) informs the separation of directive
levels, evidence and deviations in GOV. The [SEI CERT C standard]({cert})
informs the focus on causes, consequences and safer alternatives in NUM, INP
and SEC. [BARR-C]({barr}) informs the focus on readability, maintainability
and portability in SRC, NAM and SYS. Go conventions such as gofmt, explicit
errors, small interfaces and cancellation determine the concrete choices.
These are original Go policies. This document makes no claim of certification
or conformance to a C standard.

## Reference checks

1. Select Go {older} or {newer} for a compatible module. Preserve the declared
   language version. Use gofmt and standalone goimports {imports} built with
   Go {older} for modules declaring Go 1.26 or earlier and Go {newer} for
   modules declaring Go 1.27. An explicit build constraint requiring Go 1.27
   selects the {newer} formatters for that file even in an older module.
   Record unsupported versions as gaps. Outside a module, start with the
   active runner's gofmt. A Go 1.26 compiler cannot validate Go 1.27 code.
2. Provision golangci-lint {lint} and govulncheck {vuln}. Verify tool provenance
   and checksums. Run `gdcs test-profile` after installation and
   whenever a pin or check changes.
3. Run `gdcs check --layout` from a complete Git checkout.
   The inventory covers present tracked and non-ignored untracked inputs.
   The checker skips vendor and testdata directories. Review excluded paths,
   ignored sources and submodules separately. Check generated Go layout and
   reproduce the output. The profile excludes marked generated code from lint
   and import checks.
4. Run `gdcs check` in a disposable, isolated environment
   with an approved vulnerability database. The native path checks each module
   with workspace and toolchain switching disabled, verifies metadata and
   dependencies, checks imports, lints, builds, runs ordinary and race tests
   and scans for vulnerabilities. Supply a supported race target and cgo
   toolchain. Record scan time and database provenance.
5. Repeat with the required targets and build tags. A cross-build omits
   test execution. Add native or host execution, integrated workspace tests,
   fuzzing, peer validation, ABI probes and domain checks where relevant.
   Reconcile evidence with the review checklist and deviation register before
   claiming conformity. Never supply release credentials to project-controlled
   builds or tests.

## Applying the fifth edition

This edition preserves the 165 identifiers and levels of v4.0.0. Reassess
scope and each revised obligation. A prior approval covers only its recorded
edition and subject. Begin with **baseline**. Add **service** for network
services, **open-source** for public projects, **distribution** for shipped
software, **memory-sensitive** for
constrained workloads and **external-memory** for native allocation or mapping.
Apply the union for each variant. Add duties triggered by actual behavior,
including optional targets, build tags and delegated services. An offline
importer updating account balances must address SEC-10 even without a listener.
Review any exclusion against independent evidence.

The register, this guide and
[Release assessments and assurance claims](https://fredericcj.github.io/go-defensive-coding-standard/v{version}/assurance/)
set the obligations. Read imperatives and SHALL as binding at the stated
level. SHOULD expresses guidance and MAY grants permission. A claim
prerequisite cannot be waived while retaining the claim. Identify each
independently failing duty within a compound entry in the review record.
An exception for one duty leaves the others in force.

A **rule** addresses a property of an implementation. A **directive** requires a
broader engineering decision or process. Analysis can be decidable for a stated
input, partial for recognized patterns, empirical for measured behaviour or a
matter of judgment. Scope identifies the smallest useful review context.
Risk ratings are editorial estimates of consequence, likelihood and cost of
repair. Reassess them for the deployment. They confer no waiver or additional
obligation.

The source comparison distinguishes direct transfers, adaptations, boundary
cases, inapplicable C mechanisms and unresolved gaps. For example, the Go
formatter fixes brace placement, validated conversions protect numeric ranges
and explicit ownership replaces blanket restrictions on allocation. The
separate cross-reference register records every disposition and its rationale.
The MISRA C:2025 identifiers and topics were checked privately against the
publisher edition. The Go interpretations are project decisions. Source
exceptions and categories do not define GDCS obligations or grant waivers.
Security mappings describe supporting practices.
Review each external control against its own evidence.

Use version 5 of the project manifest and evidence packet for a configuration
assessment. Protect approvals independently of the assessed code. Bound
external adapters even without a workload profile. Test hard limits per trial
and predeclare statistical targets. Preserve the first attempt and all retries.

For a release assessment, freeze the supported matrix and evidence plan
before execution. Use `gdcs aggregate` to reconcile signed variant results.
Resolve every blocking finding and evidence gap. Verify the subject, scope
and remaining human obligations independently before promotion. A deployment
claim also needs observations from the stated environment and period.
