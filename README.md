<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Go Defensive Coding Standard

<p align="center">
  <a href="assets/gigagopher/gigagopher.svg"><img src="assets/gigagopher/gigagopher.png" width="256" height="256" alt="GigaGopher flexing beside the GDCS shield"></a>
  <br>
  <strong>GigaGopher</strong> · The GDCS mascot
</p>

[Read the handbook](https://fredericcj.github.io/go-defensive-coding-standard/) ·
[Standard](docs/standard.md) · [Experiments](docs/validation.md) ·
[Releases](https://github.com/FredericCJ/go-defensive-coding-standard/releases) ·
[Changelog](CHANGELOG.md)

**GDCS 5.0.0-rc.4 is a review candidate.** All 165 identifiers and their
levels carry forward. [56 entries change from v4](docs/changes-v5.json). The
[assurance chapter](docs/assurance.md) explains how actual project behavior
activates duties and when evidence supports an integrity or availability
claim. A signed [release matrix](docs/aggregation.md) reconciles separate
configuration, execution, race and review jobs.

**New in RC4.** A payroll run owes 100 units each to A, B and C.
It sends 300 units in three instructions, but B gets nothing.
[Business obligations](docs/operations.md) shows how to catch the
substitution, test a restored restriction and measure work that never
started. Five optional trials explore additional evidence without
changing the directive levels or checker gates. The
[failure study](docs/resilience-study.md) also corrects a clock fault
that hid a confirmed service shortfall in the B42 example.

A refund reaches the provider, but its reply never arrives.
Which actions can continue, who can retry and what would prove the outcome?
[Integrity and continuity](docs/resilience.md) applies the 27 directives revised in RC3
to that decision. The [failure experiments](docs/resilience-study.md)
include two successful receipts for one seat, a transaction rollback that
leaves a journal entry behind and a service that loses requests before
it starts counting them.

Use the [v5 migration guide](docs/migration.md) to try the new evidence
contract. The [stable edition](https://github.com/FredericCJ/go-defensive-coding-standard/releases/tag/v4.0.0)
remains available. Keep historical approvals attached to their original inputs.

**Try a debugging lab.** Can a canceled assignment leak through a worker
queue? Can retrying a lost receipt book equipment twice? Test a starter
project, predict its failure, then compare the solution.

[Common Go mistakes](https://fredericcj.github.io/go-defensive-coding-standard/v5.0.0-rc.4/mistakes/) ·
[Five classroom projects](classroom/README.md) · [Paired cases](docs/mistakes.json) ·
[Mutation and fuzz results](docs/mutation-study.md)

[C standards crosswalk](docs/lineage.md) · [Security controls](docs/security.md) ·
[Memory experiments](docs/memory.md) · [Conformity guide](docs/conformity.md) ·
[Checker comparison](docs/migration-study.md) · [Self-assessment](docs/self-assessment.md)

GDCS applies engineering principles from MISRA C, CERT C and BARR-C to
idiomatic Go. Each entry pairs a problem with a correction, explains the
decision and identifies the limits of its evidence. The requirements are
original project policy. They confer no external certification.

An authorized AI-assisted check used the licensed MISRA edition privately. The public crosswalk
contains identifiers and original Go reasoning. The solo maintainer cannot supply independent
GOV-04 review of this repository. Adopters must arrange independent review.

Start with the [review checklist](docs/review.md). Define supported targets,
module versions, trust boundaries and evidence owners. Apply Mandatory
requirements without waiver, obtain independent approval for bounded
Required deviations and exercise judgment on Advisory guidance.

## Install the profile

Use the same edition of the configuration, conformity and CI archives.
Extract them together **outside the assessed repository**. Set `GDCS_HOME`
to the absolute path of the verified installation. The kit ships the
Linux amd64 `gdcs` executable, its typed `gdcscheck` analyzer, the Docker
build context and the policy inputs. No additional Go module belongs in
the adopter checkout. Follow the [installation steps](docs/migration.md).

For candidate review, use the PR artifact and compare it with a local build
of the signed commit. The review files have no release attestation.
Run the following verification only after publication, in a fresh directory.
The commands below require the GitHub CLI and GNU coreutils.

```sh
set -eu
export GH_REPO=FredericCJ/go-defensive-coding-standard
export GDCS_TAG=v5.0.0-rc.4
gh release verify "$GDCS_TAG"
gh release download "$GDCS_TAG"
gh release verify-asset "$GDCS_TAG" SHA256SUMS
sha256sum -c SHA256SUMS
for file in gdcs* SHA256SUMS; do
    gh release verify-asset "$GDCS_TAG" "$file"
    gh attestation verify "$file" --repo "$GH_REPO"
done
```

Merge the EditorConfig, Git attributes and golangci-lint files into the
project root. Preserve unrelated rules, put narrow matches last and keep
the exact `.golangci.yml` name. Keep an eight-column tab display and
disable automatic whitespace stripping for Go literals. Use a disposable
full Git checkout on Linux amd64 with Docker.


## Check an adopter

From the adopter root, choose one compatible compiler per job. The Docker
build pins its base images, verifies the linter download and installs the
locked Go tools. The local helper runs the paired calibration followed by
the project checks. It writes reports below `gdcs-reports/`.

```sh
GO_VERSION=1.26.12 "$GDCS_HOME/bin/gdcs" adopt
GO_VERSION=1.27.5 "$GDCS_HOME/bin/gdcs" adopt
```

Go 1.26.12 cannot compile a module declaring Go 1.27. Keep only the 1.27.5
job for that module. For Go 1.26 modules the two jobs share Go 1.26.12
formatting, except where a file explicitly requires Go 1.27. Those files
and Go 1.27 modules use Go 1.27.5 formatting. Preserve the module language version. Goimports v0.54.0 is
built separately with both toolchains. The profile uses golangci-lint 2.16.0,
govulncheck v1.11.0 and the Go vulnerability database. The
[tool lock](tools/toolchain.json) records the pins.

Provision a one-use Linux amd64 runner in the `gdcs` runner group. Set
`GDCS_HOME` on each runner. For GitHub Actions copy `ci/github-go.yml` into the adopter's workflows.
For GitLab include `ci/gitlab-go.yml` on an isolated Linux shell runner with
Docker access. Adjust the matrix to the supported language versions.
The jobs run project-controlled code. Use ephemeral workers without secrets,
restrict egress and never mount the Docker socket inside a test container.
The adopter job needs access to approved module and scanner services.

## Assess a project

Use manifest and packet version 5 for a configuration assessment. Supply an external release
subject and a protected trust policy. Reviewers sign the packet and
controlled runners sign workload observations. Version 3 and 4 manifests can
still run ordinary checks. A complete self-report for external security
controls is labeled `reported`. See the [uninterrupted workload
study](docs/continuous.md) for the distinction between GC diagnostics
and service measurements.

Copy `docs/project.example.json` to `.gdcs.json`, select applicable profiles
and replace the example modules and workload budgets. The ordinary CI job
runs scoped checks. The [conformity guide](docs/conformity.md) describes
review packets, native gates and the separate external gap report.
Use `gdcs aggregate` to verify release evidence against an approved plan.
The reviewer remains responsible for validating the plan and the underlying
observations. Integrity, readiness and operational attainment have different
proof requirements.
Run `"$GDCS_HOME/bin/gdcs" security --profile service --profile open-source --profile distribution`
to list every external control and its evidence requirements.

## Interpret results

Run these commands inside the built image with the complete Git root
mounted at `/src`. Use a writable empty output directory outside the source.

```sh
gdcs test-profile
gdcs check --layout
gdcs check --module processor --tags integration --report-dir /out
GOOS=js GOARCH=wasm CGO_ENABLED=0 gdcs check --module viewer --cross
```

The checker inventories present Git-tracked and non-ignored untracked files.
Review missing, ignored, vendor, testdata and submodule content separately.
The layout pass covers generated Go. Lint and import analysis exclude
recognized generated files. Build tags and targets limit analysis.
Each selected module is checked with `GOWORK=off`, `GOTOOLCHAIN=local` and
cleared `GOFLAGS`. Add a separate integrated workspace job where applicable.

Exit 0 means the requested automated checks passed. Exit 1 denotes recognized
findings. Exit 2 denotes incomplete validation or invalid use. All nonzero
codes block. The runner stops at the first failing stage. Inspect the summary
and per-module JSON and SARIF for stages reached. Distinguish rejected
builds, failed tests, skipped tests, packages without tests and incomplete
execution. Full checks block explicit skips. A trusted failure retains
exit 1 when coverage is also incomplete. Diagnostic mappings are
triage suggestions. Resolve findings before rerunning. Cross builds still
need execution on a supported host.

Record exclusions and decisions in the [deviation register](docs/deviations.csv).
Retain test and review evidence with the release. A clean run alone cannot
demonstrate conformity. This project has one maintainer and does not claim
independent GOV-04 review of its own pipeline.

## Build the tools

Use a full Linux amd64 clone, Go 1.27.5, Git, Docker with cgroup v2, tar,
xz and a working module cache or proxy. The two reference images test
the implementation and fixtures on both supported compiler versions.
Build maintenance and kit executables from the standard repository root.

```sh
export GOTOOLCHAIN=local GOWORK=off
go mod download
go mod verify
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o build/bin/gdcsdev ./cmd/gdcsdev
export PATH="$PWD/build/bin:$PATH"
gdcsdev kit
gdcsdev self 1.26.12
gdcsdev self 1.27.5
```

## Reproduce the study

The driver creates disposable Git modules from the [study projects](tests/projects/README.md).
Omit `--release` for short smoke runs that write under `build/`. A release
run replaces the matching research records. Use a disposable checkout.
Set `GDCS_DB_ZIP` to the absolute path of a trusted database archive to
replay the recorded input. Run controlled memory jobs one at a time.

```sh
gdcsdev battery 1.26.12 --release
gdcsdev battery 1.27.5 --release
gdcsdev memory 1.26.12 --release
gdcsdev memory 1.27.5 --release
gdcsdev continuous 1.26.12 --release
gdcsdev continuous 1.27.5 --release
gdcsdev verify-study
gdcsdev verify-memory
gdcsdev verify-mistakes
gdcsdev verify-fuzz
gdcsdev resilience 1.26.12 --release
gdcsdev resilience 1.27.5 --release
gdcsdev verify-resilience
gdcsdev tables
```

See [B34 and B35](docs/mutation-study.md) for the two candidate kits,
fuzz budgets and how to reproduce the measurements. B36–B42 use a separate
pinned PostgreSQL image for temporary database instances. No host database,
external credentials or exposed database port are needed.

## Build the publication

Use the committed evidence in a clean full clone. Install REUSE 6.3.0,
qpdf, Poppler utilities and Chrome or Chromium for the review. Setup
checks the Hugo and Typst executables, fonts, schema and comparison PDF
against pinned digests. The website is in `public/`, distribution files
in `dist/` and review materials in `build/review/`.

```sh
reuse lint
gdcsdev private
gdcsdev history
gdcsdev generate --check
gdcsdev lineage --check
gdcsdev verify-study
gdcsdev verify-memory
gdcsdev verify-mistakes
gdcsdev verify-fuzz
gdcsdev verify-resilience
gdcsdev tables --check
gdcsdev setup --review
gdcsdev site
gdcsdev pdf
gdcsdev bundle
gdcsdev proof
gdcsdev consumer
```


Edit the [register](standard/directives.yaml) and regenerate with
`gdcsdev generate`. The [JSON bundle](docs/directives.json),
[JSON Schema](docs/schema.json), [CSV](docs/rules.csv) and handbook share that source.
See [maintenance](CONTRIBUTING.md), [security](SECURITY.md) and [MPL-2.0](LICENSE).

## GigaGopher artwork

[SVG master](assets/gigagopher/gigagopher.svg) · [PNG](assets/gigagopher/gigagopher.png) ·
[WebP](assets/gigagopher/gigagopher.webp) · [JPEG XL](assets/gigagopher/gigagopher.jxl)

The editable SVG traces the original mascot sketch with paths and gradients.
The shield lettering is outlined. No fonts or embedded images are needed.
Run `gdcsdev artwork` with Docker to regenerate all three
transparent 2048 × 2048 exports and compare the decoded RGBA bytes to the
rendered master. All artwork is distributed under MPL-2.0.
