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
enable `commit.gpgSign` and `tag.gpgSign`. Verify with `sh ci/history.sh`.
Keep signing material off runners. Use a short-lived branch named
`feat/topic`, `fix/topic`, `docs/topic`, `test/topic`, `build/topic`, `ci/topic`,
`chore/topic`, `release/x.y.z` or `hotfix/topic`. Start from current main.

Edit the YAML in `standard/`. Use the publishing environment described in
the README. Run `python tools/generate.py`, then review the generated diff.
Preserve existing IDs and document any migration. Add a passing control,
a rejection or review example, limitations and a changelog entry. Every
new file needs the two SPDX lines. Use REUSE.toml for binary, CSV and JSON
formats. The unmodified license text is exempt. Run `reuse lint`.

## Integration

Open a PR. Resolve threads and wait for all checks on its latest head.
Run `sh ci/integrate.sh NUMBER` with a clean main checkout. This advances
main to the exact signed head without creating or rewriting commits. Never
use a web merge button or an automated rebase. If main advances, integrate
on a fresh branch and sign the revised commits locally. The GitHub rulesets
require verified signatures, PRs, resolved threads, linear history and CI.
Run `python ci/governance.py` as the owner to reconcile these protections.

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
Use `gh release verify vX.Y.Z` and `gh release verify-asset vX.Y.Z FILE`
on fresh downloads. Deploy the versioned site via the Pages workflow.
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
Recalibrate the release inputs with `ci/record.py` and run the controlled
memory trials. Preserve the earlier measurements in the immutable edition.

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
safe deterministic behavior tests to the allowlist in `ci/illustrations.py`.
Run this script in each pinned Docker image as shown in the verification workflow.
Never run all negative examples as programs.

After `sh publishing/build.sh`, install `publishing/review-requirements.txt`
in the same environment and run `python -m playwright install --only-shell chromium`.
Use `sh publishing/review.sh` to inspect the rendered PDFs and capture Chromium
screenshots. The PR artifact contains the proofs, site, comparisons and coverage
report in `build/review/`. Font files come from checksum-pinned upstream sources.
Keep the license notices with the generated assets. Do not commit build outputs.

While the register is at 3.0.0, the redesign lives at the preview path in the
local build. The original versioned site remains in the archive. A later edition
gets its own versioned assets. Archive its full publishing inputs before
introducing another edition.
