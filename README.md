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

**Stable edition 3.1.0** covers 165 directives across 21 chapters. It applies engineering
principles from MISRA C, CERT C and BARR-C to idiomatic Go. Its policies are
original project requirements. They confer no external certification.

[Versioned handbook](https://fredericcj.github.io/go-defensive-coding-standard/v3.1.0/standard/) ·
[C standards crosswalk](docs/lineage.md) · [Security controls](docs/security.md) ·
[Memory experiments](docs/memory.md) · [Conformity guide](docs/conformity.md)

The [directive catalogue](https://fredericcj.github.io/go-defensive-coding-standard/v3.1.0/directives/)
and [illustrated PDF](https://github.com/FredericCJ/go-defensive-coding-standard/releases/download/v3.1.0/gdcs-3.1.0.pdf)
present 330 worked examples. Each entry pairs a problem with a correction,
explains the decision and identifies the limits of the evidence. The
requirements and checker are unchanged from
[v3.0.0](https://fredericcj.github.io/go-defensive-coding-standard/v3.0.0/standard/).

An authorized
AI-assisted check used the licensed MISRA edition privately. The public crosswalk
contains identifiers and original Go reasoning. The solo maintainer cannot supply independent
GOV-04 review of this repository. Adopters must arrange independent review.

Start with the [review checklist](docs/review.md). Define supported targets,
module versions, trust boundaries and evidence owners. Apply Mandatory
requirements without waiver, obtain independent approval for bounded
Required deviations and exercise judgment on Advisory guidance.

## Install the profile

Download the configuration, conformity and CI archives from the same release.
Verify the release and each asset from a clone or use the repository option.
For example, in an empty directory with GitHub CLI installed, run

```sh
export GH_REPO=FredericCJ/go-defensive-coding-standard
gh release verify v3.1.0
gh release download v3.1.0
sha256sum -c SHA256SUMS
for file in gdcs-3.1.0* SHA256SUMS; do
    gh release verify-asset v3.1.0 "$file" || exit 1
done
```

Extract the three archives into a separate staging directory. Merge the
EditorConfig, Git attributes and golangci-lint files into the adopter root.
Preserve unrelated rules, put narrow matches last and keep the exact
`.golangci.yml` name. Copy the Dockerfile, Docker ignore file, tools, tests
and CI scripts while reviewing any conflicts with application files.
Keep an eight-column tab display and disable automatic whitespace stripping
for Go literals. Use a disposable full Git checkout on Linux amd64 with Docker.

## Check an adopter

From the adopter root, choose one compatible compiler per job. The Docker
build pins its base images, verifies the linter download and installs the
locked Go tools. The local helper runs the paired calibration followed by
the project checks. It writes reports below `gdcs-reports/`.

```sh
GO_VERSION=1.26.12 sh ci/adopt.sh
GO_VERSION=1.27.5 sh ci/adopt.sh
```

Go 1.26.12 cannot compile a module declaring Go 1.27. Keep only the 1.27.5
job for that module. For Go 1.26 modules the two jobs share Go 1.26.12
formatting, even when compiling with 1.27.5. Go 1.27 modules use Go 1.27.5
formatting. Preserve the module language version. Goimports v0.54.0 is
built separately with both toolchains. The profile uses golangci-lint 2.16.0,
govulncheck v1.11.0 and the Go vulnerability database. The
[tool lock](tools/toolchain.json) records the pins.

For GitHub Actions copy `ci/github-go.yml` into the adopter's workflows.
For GitLab include `ci/gitlab-go.yml` on an isolated Linux shell runner with
Docker access. Adjust the matrix to the supported language versions.
The jobs run project-controlled code. Use ephemeral workers without secrets,
restrict egress and never mount the Docker socket inside a test container.
The adopter job needs access to approved module and scanner services.

## Assess a project

Use manifest version 4 for full conformity. Supply an external release
subject and a protected trust policy. Reviewers sign the packet and
controlled runners sign workload observations. Version 3 manifests can
still run ordinary checks. A complete self-report for external security
controls is labeled `reported`. See the [uninterrupted workload
study](docs/continuous.md) for the distinction between GC diagnostics
and service measurements.

Copy `docs/project.example.json` to `.gdcs.json`, select applicable profiles
and replace the example modules and workload budgets. The ordinary CI job
runs scoped checks. The [conformity guide](docs/conformity.md) describes
review packets, native release gates and the separate external gap report.
Run `python3 tools/security.py --profile service --profile open-source --profile distribution`
to list every external control and its evidence requirements.

## Interpret results

Run these commands inside the built image with the complete Git root
mounted at `/src`. Use a writable empty output directory outside the source.

```sh
python3 tools/test-profile.py
python3 tools/check-go.py --layout
python3 tools/check-go.py --module processor --tags integration --report-dir /out
GOOS=js GOARCH=wasm CGO_ENABLED=0 python3 tools/check-go.py --module viewer --cross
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
and per-module JSON and SARIF for stages reached. Diagnostic mappings are
triage suggestions. Resolve findings before rerunning. Cross builds still
need execution on a supported host.

Record exclusions and decisions in the [deviation register](docs/deviations.csv).
Retain test and review evidence with the release. A clean run alone cannot
demonstrate conformity. This project has one maintainer and does not claim
independent GOV-04 review of its own pipeline.

## Reproduce the study

The standard repository is a test harness. It creates disposable Git modules
from the [study projects](tests/projects/README.md). Run the following from
its root. Omit `release` for a short smoke test. Set `GDCS_DB` to an absolute
path to an unpacked vulnerability database to use a recorded snapshot.

```sh
sh ci/battery.sh 1.26.12 release
sh ci/battery.sh 1.27.5 release
python3 ci/memory.py 1.26.12 --release
python3 ci/memory.py 1.27.5 --release
python3 ci/continuous.py 1.26.12 --release
python3 ci/continuous.py 1.27.5 --release
python3 ci/inventory.py
python3 ci/memory.py --verify --tables
```

## Build the publication

Use a full Linux amd64 clone with Git, Python 3.13 or 3.14,
curl, tar and unzip. The setup script verifies the publishing binaries
and SPDX schema. Generated pages go to `public/` and release assets to `dist/`.

```sh
python3 -m venv .venv
. .venv/bin/activate
sh publishing/setup.sh
sh publishing/build.sh
python ci/consumer.py
```

Edit the [register](standard/directives.yaml) and regenerate with
`python tools/generate.py`. The [JSON bundle](docs/directives.json),
[JSON Schema](docs/schema.json), [CSV](docs/rules.csv) and handbook share that source.
See [maintenance](CONTRIBUTING.md), [security](SECURITY.md) and [MPL-2.0](LICENSE).

## GigaGopher artwork

[SVG master](assets/gigagopher/gigagopher.svg) · [PNG](assets/gigagopher/gigagopher.png) ·
[WebP](assets/gigagopher/gigagopher.webp) · [JPEG XL](assets/gigagopher/gigagopher.jxl)

The editable SVG traces the original mascot sketch with paths and gradients.
The shield lettering is outlined. No fonts or embedded images are needed.
Run `sh assets/gigagopher/render.sh` with Docker to regenerate all three
transparent 2048 × 2048 exports and compare the decoded RGBA bytes to the
rendered master. All artwork is distributed under MPL-2.0.
