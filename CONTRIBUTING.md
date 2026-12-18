<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Maintaining the standard

Use issues for proposed changes and evidence. Report vulnerabilities privately.
This is a solo-maintained project. The maintainer authors accepted changes and
credits contributors in the change record. Do not submit patches under another
person's identity. The history gate checks both author and committer, the exact
SSH key and a Conventional Commits 1.0 title. No bot commits.

## Local setup

Use a full clone. Set `git config core.hooksPath .githooks` and point
`gpg.ssh.allowedSignersFile` to the absolute path of `.github/allowed_signers`.
Set `gpg.format` to `ssh`, `user.signingKey` to the local signing key and
enable `commit.gpgSign` and `tag.gpgSign`. Verify with `gdcsdev history`.
Keep signing material off runners. Use a short-lived branch named
`feat/topic`, `fix/topic`, `docs/topic`, `test/topic`, `build/topic`, `ci/topic`,
`chore/topic`, `release/x.y.z` or `hotfix/topic`. Start from current main.

Edit the YAML in `standard/`. Use the publishing environment described in
the README. Run `gdcsdev generate`, then review the generated diff.
Preserve existing IDs and document any migration. Add a passing control,
a rejection or review example, limitations and a changelog entry. Every
new file needs the two SPDX lines. Use REUSE.toml for binary, CSV and JSON
formats. The unmodified license text is exempt. Run `reuse lint`.

## Integration

Open a PR. Resolve threads and wait for all checks on its latest head.
Run `gdcsdev integrate NUMBER` with a clean main checkout. This advances
main to the exact signed head without creating or rewriting commits. Never
use a web merge button or an automated rebase. If main advances, integrate
on a fresh branch and sign the revised commits locally. The GitHub rulesets
require verified signatures, PRs, resolved threads, linear history and CI.
Run `gdcsdev governance --apply` as the owner to reconcile these protections.

The project does not claim independent approval of its own configuration.
Zero external approvals are required here. An adopter claiming GOV-04
conformity must still arrange independent review. Neither this repository's
CI nor its release attestation supplies that evidence.

## Versions and release

Follow SemVer 2.0.0. Increment major for a new blocking policy or incompatible
interface, minor for compatible additions and patch for compatible corrections.
Update the register, change log, tool locks and experiments on a release
branch. Run all release tests and build the distribution from a clean tree.
After integration and successful main checks, sign an annotated vX.Y.Z tag
at that commit with `git tag -s vX.Y.Z -m 'Release vX.Y.Z'`. Verify the tag
with `git verify-tag` and push only that tag. The release workflow builds
and attests the assets, then creates a draft. Download it and verify checksums,
provenance, contents and the enabled immutability setting before publishing.
When publishing a stable release, select it as the latest release. After
publication, use `gh release verify vX.Y.Z` and
`gh release verify-asset vX.Y.Z FILE` on fresh downloads. Confirm that
the Pages workflow deployed the versioned site and preserved earlier editions.
Never move a tag. If a tagged build needs source changes, issue a new version.

For a candidate use a suffix such as `-rc.1` consistently in the register,
changelog, publication and signed tag. Keep it a GitHub prerelease.
Release candidates retain the stable homepage. Preserve the published
candidate path when adding a later edition to the archive list.
Before stable publication, reconcile every source gap and record the scope,
method, reviewer, limitations and date of the authorized source check.
Automated comparison and AI-assisted analysis are acceptable for the
engineering crosswalk. Keep the underlying edition and detailed audit private.
Renew the review when links, objectives or applicability change. An edition
bump alone leaves the reviewed content digest unchanged. The independent
review required by GOV-04 for adopter claims remains separate.
Recalibrate the release inputs with `gdcsdev battery VERSION --release`
for each supported compiler and run the controlled memory trials. Preserve
earlier measurements in their immutable edition. Identify the measured
edition whenever a report cites historical results.

Keep private sources under the ignored `.references/` tree only where local
copying is permitted. Never stage reference documents or include them in
publication inputs. Work from a clean clone for distribution checks.

## Editing the illustrated handbook

Keep obligations in the directive register. For each ID, edit the corresponding
chapter in `standard/illustrations/`. The schema in `publishing/illustration.yaml`
defines the two excerpts, their captions and the explanation. Use one scenario
for both excerpts. Identify the failure and explain why the correction works.
Clearly describe any assumptions and the part of the requirement demonstrated.

Each `focus` value selects one or more logical source lines, starting at 1.
For example, `2,4-6` marks line 2 and lines 4 through 6. A Markdown fence
can carry the same instruction after its language, as in `go focus=2,4-6`.
Numbering includes blank lines and excludes visual wraps. Preserve tabs.
Write a short review record when a decision depends on operational evidence.

The isolated Go probes prepend the example's `context` to the displayed source.
A side-specific context overrides the shared one. Use `bad.reject` only for
an intentional compilation failure and match the relevant diagnostic. Add
safe deterministic behavior tests to the allowlist in `internal/trials/examples.go`.
Run the battery in each pinned Docker image as shown in the verification workflow.
Never run all negative examples as programs.

Run the review sequence in the README. The PR artifact includes both
the distribution under `dist/` and the proofs, site, comparisons and coverage
report in `build/review/`. Font files come from checksum-pinned upstream sources.
Keep the license notices with the generated assets. Do not commit build outputs.

The v3.0.0 site and its shared assets remain frozen. Each illustrated edition
uses its own versioned assets. Archive its full publishing inputs before
introducing the next edition.

## Changing the teaching material

Edit the reviewed recipes in `internal/novice/testdata` and run
`gdcsdev catalogue`. Preserve challenge sets by edition. Keep a newly
authored challenge separate from cases used to adjust a detector and
disclose any corrections made during calibration. Never count a review
prompt or a failed tool invocation as a successful behavioral test.
Run `go test ./classroom`, then follow [B34 and B35](docs/mutation-study.md).
Review every saved input before adding it to a corpus. Keep source-bound
results from each compiler and explain incomplete attempts.

## Maintaining failure experiments

Keep synthetic faults in the study tests. Require a passing control,
the specific adverse observation and the evidence boundary for each.
For a fresh reference kit run `gdcsdev resilience VERSION` on both Go
pins. Regenerate measurements only with reviewed changes in a disposable
checkout using `--release`. Reconcile the new results with
`gdcsdev verify-resilience` and the [study report](docs/resilience-study.md).
Update the reviewed inventory when adding a test or a child scenario.
A successful process without the required observations is insufficient.

## Maintenance commands

Build `build/bin/gdcsdev` as shown in the README **before** enabling the
hooks. Only build and run locally reviewed code. Rebuild the executable
after approved maintenance changes and add `build/bin` to `PATH`. A missing
executable blocks a commit or push. Neither hook compiles checkout code.

| Purpose | Command and review step |
|---|---|
| Register | `gdcsdev generate`, then `gdcsdev lineage`. Inspect both diffs and repeat with `--check`. For the original baseline, pass `--baseline FILE`. |
| Private review | `gdcsdev lineage --review-digest` displays the covered hash. Review changed links privately before replacing the receipt. |
| Commit and push | `gdcsdev private` inspects index and files. `message FILE` checks the title and `history [REVISION]` checks every reachable commit. |
| Branch and remote | `gdcsdev branch NAME` validates syntax. `governance` prints the intended policy. Only `governance --apply` updates settings. |
| Tooling | `gdcsdev kit` builds the external installation. `self VERSION` runs native checks across implementation modules. |
| Evidence | `gdcsdev battery VERSION`, `memory VERSION` and `continuous VERSION` support `--release`. Check stored data with `verify-study`, `verify-memory` and `tables --check`. |
| Historical comparison | Run `gdcsdev benchmark` from the signed v4.0.0 tree only. The v5 contract differs. See the [comparison study](docs/migration-study.md) for prerequisites. |
| Review | `gdcsdev setup --review`, `site`, `pdf`, `bundle`, `proof` and `consumer` build and exercise the review. Use a clean full clone and build the kit first. |
| Artwork | `gdcsdev artwork` rebuilds the three raster exports in Docker. |

## Implementation boundaries

The commands share first-party Go packages. Keep all ordinary checks and
publication independent of historical interpreters. The private-file gate
rejects unexpected executable paths, scripts, interpreter invocations in
workflows and altered hooks. Review semantics as well as the file inventory.

| Exception | Scope |
|---|---|
| Git hooks | Two single-command POSIX launchers under `.githooks` |
| Browser JavaScript | `site/static/filter.js` for the interactive handbook |
| Declarative inputs | CI jobs, container recipes, Hugo and Typst templates, language examples and data files |
| External tools | Pinned Go tools, Hugo, Typst, REUSE and image tooling. Record the runner versions of Chrome, qpdf and Poppler with each review. |
| Historical comparison | Only the opt-in benchmark executes the verified v3.1.0 checker in its isolated image. Normal CI validates the stored results offline. |

Use the standard library by default. For a specialized dependency, review its
purpose, license, maintenance and risk, pin the module, run `go mod tidy` and
`go mod verify` and review transitive changes. Update `publishing/modules.json`
with the reviewed versions, hashes and notices. Distribution checks reconcile
the module graph, executable build information and license files with this
inventory. Use Go 1.27.5 for distribution. Go 1.26 and 1.27 can produce
different compressed bytes for the same uncompressed archive.
